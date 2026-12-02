package i18n

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
	"sync/atomic"

	"go.yaml.in/yaml/v3"
)

// Both catalogs are embedded so a release binary carries its languages and
// never reads a catalog file at run time.
//
//go:embed catalog/ko.yaml catalog/en.yaml
var catalogFS embed.FS

const (
	catalogKOName = "ko.yaml"
	catalogENName = "en.yaml"

	// catalogVersion is the only supported file format.
	catalogVersion = 1
)

// localeOrder is the index order behind the atomic active locale.
var localeOrder = []Locale{LocaleKO, LocaleEN}

// Catalog holds the validated messages of both languages and the active locale.
// It is safe for concurrent use: the TUI swaps the locale while render
// goroutines read it, so messages are immutable after load and only the active
// locale is atomic.
type Catalog struct {
	messages map[Locale]map[MsgID]message
	active   atomic.Int32
}

// message is one validated entry. Exactly one of single and the plural pair is
// set, matching the shape in ko.yaml.
type message struct {
	single string
	one    string
	other  string
	args   []argSpec
}

// argSpec is one declared argument such as count:int.
type argSpec struct {
	name    string
	argType string
}

// New loads the embedded catalogs. A structural problem is an error, not a
// warning: a partial catalog must never reach a screen.
func New() (*Catalog, error) {
	sub, err := fs.Sub(catalogFS, "catalog")
	if err != nil {
		return nil, fmt.Errorf("i18n: open embedded catalog: %w", err)
	}
	return NewFromFS(sub)
}

// MustNew is New for a caller that cannot report the error: a test fixture that
// needs a Korean catalog, or an object built directly in a test. A structural
// catalog error is a build defect, so the panic is the loud, correct outcome.
func MustNew() *Catalog {
	cat, err := New()
	if err != nil {
		panic(err)
	}
	return cat
}

// NewIn loads a fresh embedded catalog and activates locale, ignoring a value
// that names no loaded catalog. It is the fallback for a renderer built outside
// a run: the result records the language it was produced in, so a document can
// still resolve in that language without a captured catalog.
func NewIn(locale Locale) *Catalog {
	cat := MustNew()
	cat.SetLocale(locale)
	return cat
}

// korean is the shared fallback catalog. Rendering a nil-catalog object must not
// reload the YAML on every call, and the fallback is only read, never switched.
var korean = sync.OnceValue(func() *Catalog { return NewIn(LocaleKO) })

// OrKorean returns c, or the shared Korean catalog when c is nil. A nil catalog
// means the object was built outside a run: a directly constructed feature in a
// test, or a document built from a result without a captured catalog. Korean is
// the migration default, so that output stays byte-identical while English is
// not shipping; production code always injects the resolved catalog. Treat the
// returned fallback as read-only: it is shared by every fallback caller.
func OrKorean(c *Catalog) *Catalog {
	if c != nil {
		return c
	}
	return korean()
}

// Resolve renders one message in c's active language, falling back to Korean
// when c is nil (see OrKorean). It is the one-liner a package's text helper
// wraps so every lookup follows the same fallback rule.
func Resolve(c *Catalog, id MsgID, args ...any) string {
	return Msg(id, args...).String(OrKorean(c))
}

// NewFromFS loads ko.yaml and en.yaml from the root of fsys. It is also the
// fixture seam the catalog tests use.
func NewFromFS(fsys fs.FS) (*Catalog, error) {
	ko, err := loadFile(fsys, catalogKOName, LocaleKO)
	if err != nil {
		return nil, err
	}
	en, err := loadFile(fsys, catalogENName, LocaleEN)
	if err != nil {
		return nil, err
	}
	if err := validatePair(ko, en); err != nil {
		return nil, err
	}
	cat := &Catalog{messages: map[Locale]map[MsgID]message{
		LocaleKO: ko,
		LocaleEN: en,
	}}
	cat.active.Store(0)
	return cat, nil
}

// Active returns the language the catalog currently resolves in.
func (c *Catalog) Active() Locale {
	if c == nil {
		return LocaleKO
	}
	return localeOrder[c.active.Load()]
}

// SetLocale switches the active language immediately; no restart is needed. A
// value that does not name a loaded catalog (auto, or an unknown language) is
// ignored: auto is a request resolved before it reaches the catalog.
func (c *Catalog) SetLocale(l Locale) {
	if c == nil {
		return
	}
	for i, candidate := range localeOrder {
		if candidate == l {
			c.active.Store(int32(i))
			return
		}
	}
}

// For returns a catalog that resolves in locale while sharing this catalog's
// messages. It never changes the active language of the receiver, so a screen
// can resolve a finished result in the language it recorded without disturbing
// the language the rest of the frame draws in. A locale that names no loaded
// catalog returns the receiver unchanged.
func (c *Catalog) For(locale Locale) *Catalog {
	if c == nil || locale == c.Active() {
		return c
	}
	for i, candidate := range localeOrder {
		if candidate != locale {
			continue
		}
		view := &Catalog{messages: c.messages}
		view.active.Store(int32(i))
		return view
	}
	return c
}

// Text resolves one message in the active language. The loader guarantees the
// key exists, so an unknown ID can only come from a caller typo and is returned
// as the ID itself rather than another language's text.
func (c *Catalog) Text(id MsgID, args ...any) string {
	if c == nil {
		return string(id)
	}
	msg, ok := c.messages[c.Active()][id]
	if !ok {
		return string(id)
	}
	return msg.render(args)
}

// Template returns the active language's text without applying arguments. A
// caller that stores a format string and formats it per draw (a hint whose
// counts change every frame) needs the template, not a rendering with no
// arguments, which would leave %!d(MISSING) in the text.
//
// It always returns the single/one form, so it must not be used for a count
// that can be 1; use Text, which selects the plural form.
func (c *Catalog) Template(id MsgID) string {
	if c == nil {
		return string(id)
	}
	msg, ok := c.messages[c.Active()][id]
	if !ok {
		return string(id)
	}
	if msg.single != "" {
		return msg.single
	}
	return msg.one
}

// render formats the message, choosing the English plural form from the first
// int argument. A plural key declares that argument at load time.
func (m message) render(args []any) string {
	text := m.single
	if m.one != "" {
		text = m.one
		if m.other != "" {
			if count, ok := pluralCount(args); ok && count != 1 {
				text = m.other
			}
		}
	}
	return fmt.Sprintf(text, args...)
}

// pluralCount returns the first int argument, which decides singular or plural.
func pluralCount(args []any) (int, bool) {
	for _, arg := range args {
		switch value := arg.(type) {
		case int:
			return value, true
		case int64:
			return int(value), true
		}
	}
	return 0, false
}

// koFile and enFile are distinct types: a field that belongs to the other
// language is then an unknown YAML key instead of a silent no-op.
type koFile struct {
	Version  int         `yaml:"version"`
	Messages []koMessage `yaml:"messages"`
}

type koMessage struct {
	ID   string   `yaml:"id"`
	Args []string `yaml:"args"`
	KO   string   `yaml:"ko"`
	One  string   `yaml:"one"`
}

type enFile struct {
	Version  int         `yaml:"version"`
	Messages []enMessage `yaml:"messages"`
}

type enMessage struct {
	ID    string `yaml:"id"`
	EN    string `yaml:"en"`
	One   string `yaml:"one"`
	Other string `yaml:"other"`
}

// loadFile decodes one language file and validates the shapes that do not need
// the other language: version, duplicate IDs, empty text, argument types and
// verb agreement with the declared arguments.
func loadFile(fsys fs.FS, name string, locale Locale) (map[MsgID]message, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("i18n: read %s: %w", name, err)
	}
	out := make(map[MsgID]message)
	switch locale {
	case LocaleKO:
		var file koFile
		if err := decodeStrict(name, data, &file); err != nil {
			return nil, err
		}
		if file.Version != catalogVersion {
			return nil, fmt.Errorf("i18n: %s: unsupported version %d, want %d", name, file.Version, catalogVersion)
		}
		for _, entry := range file.Messages {
			if strings.TrimSpace(entry.ID) == "" {
				return nil, fmt.Errorf("i18n: %s: message without an id", name)
			}
			id := MsgID(entry.ID)
			if _, exists := out[id]; exists {
				return nil, fmt.Errorf("i18n: %s: duplicate id %q", name, id)
			}
			args, err := parseArgs(name, id, entry.Args)
			if err != nil {
				return nil, err
			}
			msg := message{single: entry.KO, one: entry.One, args: args}
			if err := validateMessage(name, id, msg); err != nil {
				return nil, err
			}
			if err := validateArgs(name, id, msg); err != nil {
				return nil, err
			}
			out[id] = msg
		}
	case LocaleEN:
		var file enFile
		if err := decodeStrict(name, data, &file); err != nil {
			return nil, err
		}
		if file.Version != catalogVersion {
			return nil, fmt.Errorf("i18n: %s: unsupported version %d, want %d", name, file.Version, catalogVersion)
		}
		for _, entry := range file.Messages {
			if strings.TrimSpace(entry.ID) == "" {
				return nil, fmt.Errorf("i18n: %s: message without an id", name)
			}
			id := MsgID(entry.ID)
			if _, exists := out[id]; exists {
				return nil, fmt.Errorf("i18n: %s: duplicate id %q", name, id)
			}
			switch {
			case entry.One != "" && entry.Other == "":
				return nil, fmt.Errorf("i18n: %s: message %q declares one without other; English always distinguishes plural", name, id)
			case entry.Other != "" && entry.One == "":
				return nil, fmt.Errorf("i18n: %s: message %q declares other without one", name, id)
			case entry.EN != "" && entry.One != "":
				return nil, fmt.Errorf("i18n: %s: message %q declares both en and one", name, id)
			}
			msg := message{single: entry.EN, one: entry.One, other: entry.Other}
			if err := validateMessage(name, id, msg); err != nil {
				return nil, err
			}
			out[id] = msg
		}
	default:
		return nil, fmt.Errorf("i18n: no catalog for locale %q", locale)
	}
	return out, nil
}

// decodeStrict parses exactly one YAML document and rejects any key the file
// structs do not declare.
func decodeStrict(name string, data []byte, target any) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("i18n: %s: %w", name, err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("i18n: %s: more than one YAML document", name)
	}
	return nil
}

// parseArgs reads the ko.yaml argument contract: name:type with type int or
// string. An unknown type is a load failure, because nothing can check it at
// render time.
func parseArgs(name string, id MsgID, raw []string) ([]argSpec, error) {
	args := make([]argSpec, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, item := range raw {
		parts := strings.SplitN(item, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("i18n: %s: message %q: argument %q is not name:type", name, id, item)
		}
		arg := argSpec{name: strings.TrimSpace(parts[0]), argType: strings.TrimSpace(parts[1])}
		if arg.name == "" {
			return nil, fmt.Errorf("i18n: %s: message %q: argument without a name", name, id)
		}
		if seen[arg.name] {
			return nil, fmt.Errorf("i18n: %s: message %q: duplicate argument %q", name, id, arg.name)
		}
		seen[arg.name] = true
		switch arg.argType {
		case "int", "string":
		default:
			return nil, fmt.Errorf("i18n: %s: message %q: argument %q has unknown type %q", name, id, arg.name, arg.argType)
		}
		args = append(args, arg)
	}
	return args, nil
}

// validateMessage checks the shapes that hold in both languages: exactly one
// text shape, non-empty text, and a plural pair that declares its selector.
func validateMessage(name string, id MsgID, msg message) error {
	if msg.single != "" && msg.one != "" {
		return fmt.Errorf("i18n: %s: message %q declares both the single form and one", name, id)
	}
	if msg.single == "" && msg.one == "" {
		return fmt.Errorf("i18n: %s: message %q has no text", name, id)
	}
	for _, form := range textForms(msg) {
		if strings.TrimSpace(form) == "" {
			return fmt.Errorf("i18n: %s: message %q has empty text", name, id)
		}
		if _, err := parseVerbs(form); err != nil {
			return fmt.Errorf("i18n: %s: message %q: %w", name, id, err)
		}
	}
	return nil
}

// validateArgs checks every % verb against the declared ko.yaml contract, in
// count, order and type. English declares no arguments; its verbs are compared
// to the Korean contract by validatePair.
func validateArgs(name string, id MsgID, msg message) error {
	if msg.one != "" && !hasIntArg(msg.args) {
		return fmt.Errorf("i18n: %s: message %q declares a plural form without an int argument", name, id)
	}
	for _, form := range textForms(msg) {
		verbs, err := parseVerbs(form)
		if err != nil {
			return fmt.Errorf("i18n: %s: message %q: %w", name, id, err)
		}
		if len(verbs) != len(msg.args) {
			return fmt.Errorf("i18n: %s: message %q has %d verbs but %d declared arguments", name, id, len(verbs), len(msg.args))
		}
		for i, verb := range verbs {
			if err := checkVerbType(name, id, msg.args[i], verb); err != nil {
				return err
			}
		}
	}
	return nil
}

// hasIntArg reports whether the plural selector is declared.
func hasIntArg(args []argSpec) bool {
	for _, arg := range args {
		if arg.argType == "int" {
			return true
		}
	}
	return false
}

// checkVerbType keeps a declared int out of %s and a declared string out of %d.
// %v is type-agnostic and accepts either.
func checkVerbType(name string, id MsgID, arg argSpec, verb string) error {
	switch verb {
	case "v":
		return nil
	case "s", "q":
		if arg.argType == "string" {
			return nil
		}
	case "d", "b", "o", "O", "x", "X", "c", "U":
		if arg.argType == "int" {
			return nil
		}
	}
	return fmt.Errorf("i18n: %s: message %q: argument %q (%s) used with %%%s", name, id, arg.name, arg.argType, verb)
}

// parseVerbs returns the verb letters in order. %% is a literal percent and
// consumes no argument; a trailing % has no verb and is rejected.
func parseVerbs(text string) ([]string, error) {
	var verbs []string
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			continue
		}
		i++
		if i >= len(text) {
			return nil, fmt.Errorf("trailing %% in %q", text)
		}
		if text[i] == '%' {
			continue
		}
		for i < len(text) && strings.ContainsRune("-+# 0", rune(text[i])) {
			i++
		}
		for i < len(text) && text[i] >= '0' && text[i] <= '9' {
			i++
		}
		if i < len(text) && text[i] == '.' {
			i++
			for i < len(text) && text[i] >= '0' && text[i] <= '9' {
				i++
			}
		}
		if i >= len(text) {
			return nil, fmt.Errorf("trailing %% in %q", text)
		}
		verbs = append(verbs, string(text[i]))
	}
	return verbs, nil
}

// textForms returns every declared text of one entry, single form first.
func textForms(msg message) []string {
	var forms []string
	if msg.single != "" {
		forms = append(forms, msg.single)
	}
	if msg.one != "" {
		forms = append(forms, msg.one)
	}
	if msg.other != "" {
		forms = append(forms, msg.other)
	}
	return forms
}

// validatePair enforces the cross-language rules: the same keys, the same
// order and type of % verbs in every form, and a plural pair that matches the
// Korean shape. Korean may declare one form only; English declares both, so
// the form counts are allowed to differ by the extra English `other` form.
func validatePair(ko, en map[MsgID]message) error {
	for id := range ko {
		if _, ok := en[id]; !ok {
			return fmt.Errorf("i18n: %s: missing key %q declared in %s", catalogENName, id, catalogKOName)
		}
	}
	for id := range en {
		if _, ok := ko[id]; !ok {
			return fmt.Errorf("i18n: %s: missing key %q declared in %s", catalogKOName, id, catalogENName)
		}
	}
	for id, koMsg := range ko {
		enMsg := en[id]
		if err := validatePairShape(id, koMsg, enMsg); err != nil {
			return err
		}
		want, err := formVerbs(koMsg)
		if err != nil {
			return fmt.Errorf("i18n: %s: message %q: %w", catalogKOName, id, err)
		}
		for i := 1; i < len(want); i++ {
			if !equalStrings(want[0], want[i]) {
				return fmt.Errorf("i18n: message %q: Korean plural forms use different %% verbs", id)
			}
		}
		got, err := formVerbs(enMsg)
		if err != nil {
			return fmt.Errorf("i18n: %s: message %q: %w", catalogENName, id, err)
		}
		for _, verbs := range got {
			if !equalStrings(want[0], verbs) {
				return fmt.Errorf("i18n: message %q: English %% verbs do not match ko.yaml", id)
			}
		}
	}
	return nil
}

// validatePairShape rejects a plural pair in one language without the matching
// pair in the other. Korean may stay single-form only when English does too; a
// key that pluralises in either language must pluralise in English. The English
// file loader has already required one and other together.
func validatePairShape(id MsgID, ko, en message) error {
	if (ko.one != "") != (en.one != "") {
		return fmt.Errorf("i18n: message %q: plural pair exists in one language only", id)
	}
	return nil
}

// formVerbs parses each text form and returns the verb list per form.
func formVerbs(msg message) ([][]string, error) {
	forms := textForms(msg)
	out := make([][]string, 0, len(forms))
	for _, form := range forms {
		verbs, err := parseVerbs(form)
		if err != nil {
			return nil, err
		}
		out = append(out, verbs)
	}
	return out, nil
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
