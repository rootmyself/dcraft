// Package update registers the flat `dcraft update` command. It is a thin
// registration unit: preview, build/pull/apply, readiness verification and the
// previous-good record are owned by internal/update so CLI and TUI share the
// same safety rules.
package update

import (
	"context"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	behavior "github.com/rootmyself/dcraft/internal/update"
)

// Feature is the registered update command.
type Feature struct {
	// catalog is the language the run started in (decision D2).
	// Present, Document and the wizard preview resolve their text in it.
	catalog *i18n.Catalog
	control *behavior.Controller
}

func New(control *behavior.Controller) *Feature { return &Feature{control: control} }

func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:             "update",
		Title:            msgTitle,
		Summary:          msgSummary,
		Usage:            msgUsage,
		Section:          core.SectionOperate,
		RecordsHistory:   true,
		SupportsServices: true,
		Hooks:            core.HookUpUpdate,
		Menu: []core.MenuEntry{
			{Kind: core.MenuRun, Feature: "update", Label: msgMenuLabel, Summary: msgMenuSummary, Order: 3},
		},
		Flags: []core.Flag{
			{Name: "no-cache", Kind: core.FlagBool, Usage: msgFlagNoCache},
			{Name: "build-pull", Kind: core.FlagBool, Usage: msgFlagBuildPull},
			{Name: "no-pull", Kind: core.FlagBool, Usage: msgFlagNoPull},
			{Name: "force-recreate", Kind: core.FlagBool, Usage: msgFlagForceRecreate},
			{Name: "timeout", Kind: core.FlagString, Default: "60", Usage: msgFlagTimeout},
		},
	}
}

func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.catalog = in.Catalog
	if f.control == nil {
		return nil, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(f.catalog, msgNoController),
			NextActions: []string{text(f.catalog, msgNoControllerNext)},
		})
	}
	opts, err := behavior.ParseOptions(in)
	if err != nil {
		return nil, err
	}
	return f.control.Run(ctx, in, opts)
}

// Plan is the read-only preview shown before an ordinary update. It changes
// nothing (no name allocation, no lock, no build/pull) and never claims an
// exact future-state diff.
func (f *Feature) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	f.catalog = in.Catalog
	if f.control == nil {
		return core.Plan{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(f.catalog, msgNoController),
			NextActions: []string{text(f.catalog, msgNoControllerNext)},
		})
	}
	plan, err := f.control.Preview(ctx, in)
	if err != nil {
		return core.Plan{}, err
	}
	return core.Plan{Text: i18n.Raw(plan.Text)}, nil
}

func (f *Feature) Present(res core.Result, width int) string {
	return behavior.Present(res, width)
}

// Document implements core.ViewPresenter. The TUI renders the structured
// version; the CLI keeps Present above, unchanged.
func (f *Feature) Document(res core.Result) core.Document {
	return behavior.Document(res)
}
