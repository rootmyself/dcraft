// Package language implements the flat `dcraft language` command: it reports
// the interface language in effect and, with --set, stores a new one.
//
// The feature is the first Targetless command. It runs in any folder with no
// Compose configuration and no Docker, because the language is a user
// preference, not a project property. It never writes config.yaml itself: the
// engine validates, stores and swaps the catalog through one path
// (docs/i18n.md §6.4).
package language

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/deps"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Feature is the registered language command.
type Feature struct {
	service deps.LanguageService
	// catalog is the language this run started in. Present resolves its text in
	// it, so a report keeps the language it was produced in (decision D2).
	catalog *i18n.Catalog
}

// New builds the registered command over the narrow language seam.
func New(service deps.LanguageService) *Feature { return &Feature{service: service} }

// Payload is the machine-readable result, published as data.language.
type Payload struct {
	Language core.Language `json:"language"`
}

// Input keys the interactive form collects. The current value and its source
// are notes, not answers: the reader chooses only the value to store.
const (
	inputEffective = "effective"
	inputSource    = "source"
	inputLanguage  = "language"
)

// Descriptor implements core.Feature.
func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:       "language",
		Title:      msgTitle,
		Summary:    msgSummary,
		Usage:      msgUsage,
		Section:    core.SectionConfig,
		Targetless: true,
		// Not read-only: --set writes a user preference. It needs no approval,
		// no history record, no service, no hook and no wizard.
		Flags: []core.Flag{
			{Name: "set", Kind: core.FlagString, Usage: msgFlagSet},
		},
	}
}

// Inputs implements core.InputProvider. The screen states the effective value
// and its source, then offers the values this build can actually store. English
// is absent until the service says it is ready, so the reader is never offered
// a language that would resolve back to Korean (docs/i18n.md §5.2, §6.2).
func (f *Feature) Inputs(ctx context.Context, in core.Invocation) ([]core.InputField, error) {
	f.catalog = in.Catalog
	if f.service == nil {
		return nil, f.unavailable()
	}
	report := f.service.Report()
	options := []core.InputOption{
		{Value: "auto", Label: msgOptionAuto},
		{Value: "ko", Label: msgOptionKO},
	}
	if f.service.EnglishAvailable() {
		options = append(options, core.InputOption{Value: "en", Label: msgOptionEN})
	}
	return []core.InputField{
		{Key: inputEffective, Label: msgInputEffective, Kind: core.InputNote, Value: report.Effective},
		{Key: inputSource, Label: msgInputSource, Kind: core.InputNote, Value: report.Source},
		{
			Key:      inputLanguage,
			Label:    msgInputLanguage,
			Help:     msgInputLanguageHelp,
			Kind:     core.InputChoice,
			Options:  options,
			Required: true,
			Default:  defaultChoice(report.Stored, options),
		},
	}, nil
}

// WithInputs maps the chosen row onto the same --set option the CLI uses, so
// both interfaces go through Engine.SetLanguage and nothing else writes the
// preference.
func (f *Feature) WithInputs(req core.Request, values map[string]string) (core.Request, error) {
	value := strings.TrimSpace(values[inputLanguage])
	if value == "" {
		return req, core.Fail(core.Diagnostic{
			Category:    core.CategoryInvalidOption,
			Severity:    core.SeverityError,
			Message:     msgMissingChoice.String(f.catalog),
			NextActions: []string{msgReportAction.String(f.catalog)},
		})
	}
	if req.Options == nil {
		req.Options = map[string]string{}
	}
	req.Options["set"] = value
	return req, nil
}

// defaultChoice is the stored request when it is still offered, otherwise
// auto: following the system locale is what "nothing stored" already means.
func defaultChoice(stored string, options []core.InputOption) string {
	for _, option := range options {
		if option.Value == stored {
			return stored
		}
	}
	return "auto"
}

// unavailable is the one diagnostic for a missing wiring seam.
func (f *Feature) unavailable() error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryInternal,
		Severity:    core.SeverityError,
		Message:     msgUnavailable.String(f.catalog),
		NextActions: []string{msgReportAction.String(f.catalog)},
	})
}

// Run implements core.Feature. No --set reads; --set stores the value through
// the engine and reports the same shape.
func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.catalog = in.Catalog
	if f.service == nil {
		return nil, f.unavailable()
	}
	if value := strings.TrimSpace(in.Option("set")); value != "" {
		report, err := f.service.SetLanguage(value)
		if err != nil {
			return nil, setFailure(err, value, f.catalog)
		}
		return Payload{Language: report}, nil
	}
	return Payload{Language: f.service.Report()}, nil
}

// Present implements core.Presenter. The report is a short labelled list, so the
// reader sees the language, why it won, the stored value and the file at once.
func (f *Feature) Present(res core.Result, width int) string {
	cat := f.reportCatalog(res)
	payload, ok := payloadFromResult(res.Data)
	if !ok {
		return msgPresentTitle.String(cat)
	}
	report := payload.Language
	stored := report.Stored
	if stored == "" {
		stored = msgPresentNotStored.String(cat)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", msgPresentTitle.String(cat))
	fmt.Fprintf(&b, "  %s: %s (%s)\n", msgPresentEffective.String(cat), report.Effective, report.Source)
	fmt.Fprintf(&b, "  %s: %s\n", msgPresentStored.String(cat), stored)
	fmt.Fprintf(&b, "  %s: %s\n", msgPresentConfig.String(cat), report.ConfigPath)
	_ = width
	return strings.TrimRight(b.String(), "\n")
}

// reportCatalog is the catalog the result recorded, not the one active now. A
// language save swaps the shared catalog before the report is drawn, so
// resolving through the invocation catalog alone would retranslate a finished
// run (docs/i18n.md §6.2).
func (f *Feature) reportCatalog(res core.Result) *i18n.Catalog {
	if res.Locale == "" {
		return f.catalog
	}
	if f.catalog == nil {
		return i18n.NewIn(i18n.Locale(res.Locale))
	}
	return f.catalog.For(i18n.Locale(res.Locale))
}

// setFailure turns the engine's typed rejection into a diagnostic. An invalid
// value or an English request before English ships is the caller's decision to
// change, so it is invalid_option (exit 2); a failed write is an environment
// failure (exit 1).
func setFailure(err error, value string, cat *i18n.Catalog) error {
	diagnostic := core.Diagnostic{
		Severity:    core.SeverityError,
		NextActions: []string{msgReportAction.String(cat)},
	}
	switch {
	case errors.Is(err, core.ErrLanguageInvalid):
		diagnostic.Category = core.CategoryInvalidOption
		diagnostic.Message = msgInvalidValue(value).String(cat)
	case errors.Is(err, core.ErrLanguageNotReady):
		diagnostic.Category = core.CategoryInvalidOption
		diagnostic.Message = msgNotReady.String(cat)
	case errors.Is(err, core.ErrLanguageUnavailable):
		diagnostic.Category = core.CategoryInternal
		diagnostic.Message = msgUnavailable.String(cat)
	default:
		diagnostic.Category = core.CategoryStateFailed
		diagnostic.Message = msgFailed.String(cat)
		diagnostic.Detail = err.Error()
	}
	return core.Fail(diagnostic)
}

func payloadFromResult(data any) (Payload, bool) {
	switch value := data.(type) {
	case Payload:
		return value, true
	case *Payload:
		if value != nil {
			return *value, true
		}
	}
	return Payload{}, false
}
