// Package userconfig owns <state root>/config.yaml, the per-user preferences
// that are not project properties. Today it holds one key, the interface
// language; a future theme: uses the same file and the same writer.
//
// The reader never creates anything: following the system locale is the
// default and leaves no trace. The writer creates the directory 0700 and the
// file 0600 only when the user changes something, edits the YAML nodes so
// unknown keys and comments survive, and replaces the file atomically while
// holding config.lock.
package userconfig

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/state"
)

const (
	// FileName is the per-user preference file inside the state root.
	FileName = "config.yaml"
	// LockFileName serialises writers of FileName. It is never removed:
	// unlinking a flock file lets a new writer lock a different inode while an
	// older writer still holds the previous one.
	LockFileName = "config.lock"

	// languageKey is the one key this version owns.
	languageKey = "language"
)

// Warning keys are collected here so the reader can report a problem without
// the caller mapping an error kind to copy. They are resolved in the language
// that won, so they must stay unresolved until then.
const (
	msgUnreadable i18n.MsgID = "locale.warning.config_unreadable"
	msgMalformed  i18n.MsgID = "locale.warning.config_malformed"
	msgUnknownKey i18n.MsgID = "locale.warning.config_unknown_key"
)

// Config is the parsed preference file. An absent key is the empty string,
// which the resolver reads as "never stored".
type Config struct {
	Language string
}

// Problem is one non-blocking read failure: the file could not be used, so the
// resolver continues with the next source. Key is a catalog message and Args
// are its arguments.
type Problem struct {
	Key  i18n.MsgID
	Args []any
}

// Kind classifies a write failure so a caller can keep its own diagnostic
// wording.
type Kind string

const (
	KindRoot            Kind = "root"
	KindMalformed       Kind = "malformed"
	KindWrite           Kind = "write"
	KindLockBusy        Kind = "lock_busy"
	KindLockUnsupported Kind = "lock_unsupported"
	KindLockFailed      Kind = "lock_failed"
	KindInvalidArgument Kind = "invalid_argument"
)

// Error is a preference write failure. Detail is safe to show: it names a path
// or an OS error, never a secret.
type Error struct {
	Kind   Kind
	Detail string
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return string(e.Kind)
	}
	return string(e.Kind) + ": " + e.Detail
}

// Store reads and writes the preference file under one state root.
type Store struct {
	root string
}

// New builds a store. It creates nothing; the first write does.
func New(root string) *Store { return &Store{root: root} }

// LanguageConfigPath is where the preference lives, whether or not the file
// exists yet, so a first --set can tell the reader which file it created.
func (s *Store) LanguageConfigPath() string { return s.Path() }

// Path is the preference file path.
func (s *Store) Path() string { return filepath.Join(s.root, FileName) }

// Root is the directory the file and its lock live in.
func (s *Store) Root() string { return s.root }

// Load reads the file. A missing file is an empty config, not a problem. Any
// other failure is reported once and never returned as an error: a settings
// file must not block an unrelated command (docs/i18n.md §7).
func (s *Store) Load() (Config, *Problem) {
	if err := state.VerifyPrivateDirIfExists(s.root); err != nil {
		return Config{}, &Problem{Key: msgUnreadable, Args: []any{s.Path()}}
	}
	data, err := state.ReadPrivateFile(s.Path())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, nil
		}
		return Config{}, &Problem{Key: msgUnreadable, Args: []any{s.Path()}}
	}
	doc, err := decode(data)
	if err != nil {
		return Config{}, &Problem{Key: msgMalformed, Args: []any{s.Path()}}
	}
	if doc == nil {
		return Config{}, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return Config{}, &Problem{Key: msgMalformed, Args: []any{s.Path()}}
	}
	cfg := Config{}
	var unknown string
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, value := root.Content[i], root.Content[i+1]
		if key.Kind != yaml.ScalarNode {
			return Config{}, &Problem{Key: msgMalformed, Args: []any{s.Path()}}
		}
		if key.Value != languageKey {
			if unknown == "" {
				unknown = key.Value
			}
			continue
		}
		if value.Kind != yaml.ScalarNode || value.Tag == "!!null" {
			return Config{}, &Problem{Key: msgMalformed, Args: []any{s.Path()}}
		}
		cfg.Language = strings.TrimSpace(value.Value)
	}
	if unknown != "" {
		return cfg, &Problem{Key: msgUnknownKey, Args: []any{unknown}}
	}
	return cfg, nil
}

// StoredLanguage returns the persisted request value, or "" when nothing has
// been stored. The startup read has already printed the one warning line, so an
// unknown key does not hide a language the file does declare. A file this
// version cannot parse carries no language and returns the empty value.
func (s *Store) StoredLanguage() (string, error) {
	cfg, problem := s.Load()
	if problem != nil && cfg.Language == "" {
		return "", fmt.Errorf("user config: %s", problem.Key)
	}
	return cfg.Language, nil
}

// StoreLanguage persists one validated request value through a locked
// read-modify-write. Validation is the engine's job; this function refuses only
// an empty value, because writing one would express "unset" ambiguously.
func (s *Store) StoreLanguage(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return &Error{Kind: KindInvalidArgument, Detail: "empty language"}
	}
	if err := state.EnsurePrivateDir(s.root); err != nil {
		return &Error{Kind: KindRoot, Detail: err.Error()}
	}
	release, err := acquireLock(s.root)
	if err != nil {
		return err
	}
	defer release()

	doc, err := s.loadForWrite()
	if err != nil {
		return err
	}
	root := doc.Content[0]
	if err := setLanguage(root, value); err != nil {
		return err
	}
	data, err := encode(doc)
	if err != nil {
		return err
	}
	return replaceFile(s.Path(), data)
}

// loadForWrite reads the document the writer will edit. A missing file starts
// from an empty mapping; a corrupt one is an error, because silently replacing
// a file this version cannot read would destroy whatever it did contain.
func (s *Store) loadForWrite() (*yaml.Node, error) {
	data, err := state.ReadPrivateFile(s.Path())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return emptyDocument(), nil
		}
		return nil, &Error{Kind: KindRoot, Detail: err.Error()}
	}
	doc, err := decode(data)
	if err != nil {
		return nil, &Error{Kind: KindMalformed, Detail: err.Error()}
	}
	if doc == nil {
		return emptyDocument(), nil
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return nil, &Error{Kind: KindMalformed, Detail: s.Path() + ": root is not a mapping"}
	}
	return doc, nil
}

// setLanguage edits the language value in place so every other node, its
// comments and its order stay exactly as the reader wrote them.
func setLanguage(root *yaml.Node, value string) error {
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != languageKey || root.Content[i].Kind != yaml.ScalarNode {
			continue
		}
		node := root.Content[i+1]
		if node.Kind != yaml.ScalarNode {
			return &Error{Kind: KindMalformed, Detail: "language is not a scalar"}
		}
		node.Tag = "!!str"
		node.Value = value
		node.Style = 0
		return nil
	}
	root.Content = append(root.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: languageKey},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value},
	)
	return nil
}

func emptyDocument() *yaml.Node {
	return &yaml.Node{
		Kind:    yaml.DocumentNode,
		Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}},
	}
}

// decode parses one YAML document. An empty file returns nil, which the caller
// treats as an empty mapping.
func decode(data []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 {
		return nil, nil
	}
	if doc.Content[0].Tag == "!!null" {
		return nil, nil
	}
	return &doc, nil
}

func encode(doc *yaml.Node) ([]byte, error) {
	var buf strings.Builder
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, &Error{Kind: KindWrite, Detail: err.Error()}
	}
	if err := enc.Close(); err != nil {
		return nil, &Error{Kind: KindWrite, Detail: err.Error()}
	}
	return []byte(buf.String()), nil
}

// replaceFile writes a private temporary file in the destination directory,
// fsyncs it and renames it over the old file. A failure before the rename
// leaves the previous file byte-identical.
func replaceFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return &Error{Kind: KindWrite, Detail: err.Error()}
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return &Error{Kind: KindWrite, Detail: err.Error()}
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return &Error{Kind: KindWrite, Detail: err.Error()}
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return &Error{Kind: KindWrite, Detail: err.Error()}
	}
	if err := tmp.Close(); err != nil {
		return &Error{Kind: KindWrite, Detail: err.Error()}
	}
	if err := os.Rename(name, path); err != nil {
		return &Error{Kind: KindWrite, Detail: err.Error()}
	}
	// Best effort: make the rename durable without turning a finished write
	// into a reported failure.
	if handle, err := os.Open(dir); err == nil {
		_ = handle.Sync()
		_ = handle.Close()
	}
	return nil
}
