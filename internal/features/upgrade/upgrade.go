// Package upgrade registers the flat `dcraft upgrade` command. It is a thin
// registration unit: release resolution, checksum verification, the atomic
// replacement and the post-replace run check are owned by internal/upgrade so
// CLI and TUI share the same safety rules.
package upgrade

import (
	"context"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	behavior "github.com/rootmyself/dcraft/internal/upgrade"
)

// Feature is the registered upgrade command.
type Feature struct {
	// catalog is the language the run started in (decision D2). Present and
	// Document resolve their text in it.
	catalog  *i18n.Catalog
	behavior *behavior.Feature
}

func New(feature *behavior.Feature) *Feature { return &Feature{behavior: feature} }

func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:       "upgrade",
		Title:      msgTitle,
		Summary:    msgSummary,
		Usage:      core.Usage{Segments: []core.UsageSegment{{Literal: "dcraft upgrade [--check] [--to <tag>]"}}},
		Section:    core.SectionConfig,
		Targetless: true,
		// The static descriptor declares no approval: --check must run without
		// one, while every other invocation is gated conditionally.
		Flags: []core.Flag{
			{Name: "check", Kind: core.FlagBool, Usage: msgFlagCheck},
			{Name: "to", Kind: core.FlagString, Usage: msgFlagTo},
		},
		Menu: []core.MenuEntry{
			{Kind: core.MenuRun, Feature: "upgrade", Label: msgMenuLabel, Summary: msgMenuSummary, Order: 5},
		},
	}
}

// RequiredApproval implements core.ConditionalApproval. --check inspects only
// the published checksum list and changes nothing, so it needs no approval; a
// real replacement of the running executable always needs tool_upgrade. The
// feature is targetless, so the decision uses Options only.
func (f *Feature) RequiredApproval(ctx context.Context, in core.Invocation) (core.ApprovalKind, error) {
	if in.BoolOption("check") {
		return core.ApprovalNone, nil
	}
	return core.ApprovalToolUpgrade, nil
}

func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.catalog = in.Catalog
	if f.behavior == nil {
		return nil, f.notWired()
	}
	return f.behavior.Run(ctx, in)
}

// Plan is the read-only preview shown before the tool_upgrade approval. It
// resolves the target release but never downloads the binary or writes.
func (f *Feature) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	f.catalog = in.Catalog
	if f.behavior == nil {
		return core.Plan{}, f.notWired()
	}
	return f.behavior.Plan(ctx, in)
}

func (f *Feature) notWired() error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryInternal,
		Severity:    core.SeverityError,
		Message:     i18n.Resolve(f.catalog, msgNotWired),
		NextActions: []string{i18n.Resolve(f.catalog, msgNotWiredNext)},
	})
}

// Present implements core.Presenter for a successful upgrade decision or
// replacement. It reports the same facts the JSON payload carries.
func (f *Feature) Present(res core.Result, width int) string {
	return core.ValueLinesText(presentLines(f.reportCatalog(res), res))
}

// Document implements core.ViewPresenter. The CLI keeps Present, so this adds
// no wording change there; the TUI renders the same lines as a structured body.
func (f *Feature) Document(res core.Result) core.Document {
	return core.Document{Blocks: []core.Block{{Kind: core.BlockValueLines, Lines: presentLines(f.reportCatalog(res), res)}}}
}

// reportCatalog is the catalog the result recorded, not the one active now, so
// a finished run keeps the language it was produced in.
func (f *Feature) reportCatalog(res core.Result) *i18n.Catalog {
	if res.Locale == "" {
		return i18n.OrKorean(f.catalog)
	}
	if f.catalog == nil {
		return i18n.NewIn(i18n.Locale(res.Locale))
	}
	return f.catalog.For(i18n.Locale(res.Locale))
}

func presentLines(cat *i18n.Catalog, res core.Result) []core.ValueLine {
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return []core.ValueLine{{{Text: i18n.Resolve(cat, behavior.MsgPlanHeader)}}}
	}
	info := payload.Upgrade
	lines := []core.ValueLine{{{Text: headerText(cat, info)}}}
	lines = append(lines,
		core.ValueLine{{Text: i18n.Resolve(cat, behavior.MsgPlanCurrent, info.CurrentVersion)}},
		core.ValueLine{{Text: i18n.Resolve(cat, behavior.MsgPlanTarget, info.TargetVersion)}},
		core.ValueLine{{Text: "- " + i18n.Resolve(cat, behavior.MsgPlanDestination, info.Destination)}},
	)
	if info.ChecksumVerified {
		lines = append(lines, core.ValueLine{{Text: "- " + i18n.Resolve(cat, msgPresentChecksum)}})
	}
	if info.VersionOutput != "" {
		lines = append(lines, core.ValueLine{{Text: "- " + i18n.Resolve(cat, msgPresentVersion, info.VersionOutput)}})
	}
	if info.Check {
		lines = append(lines, core.ValueLine{{Text: i18n.Resolve(cat, behavior.MsgPlanCheckNote)}})
	}
	lines = append(lines, core.ValueLine{{Text: i18n.Resolve(cat, msgPresentNext)}})
	return lines
}

func headerText(cat *i18n.Catalog, info behavior.Info) string {
	switch {
	case info.Check && info.Changed:
		return i18n.Resolve(cat, msgPresentCheckNew, info.CurrentVersion, info.TargetVersion)
	case info.Check:
		return i18n.Resolve(cat, msgPresentCheckSame, info.TargetVersion)
	case info.Changed:
		return i18n.Resolve(cat, msgPresentChanged, info.CurrentVersion, info.TargetVersion)
	default:
		return i18n.Resolve(cat, msgPresentLatest, info.TargetVersion)
	}
}

func payloadFrom(data any) (behavior.Payload, bool) {
	switch value := data.(type) {
	case behavior.Payload:
		return value, true
	case *behavior.Payload:
		if value != nil {
			return *value, true
		}
	}
	return behavior.Payload{}, false
}
