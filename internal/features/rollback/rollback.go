// Package rollback registers the flat `dcraft rollback` command. It is a thin
// registration unit: the record, prechecks, apply and readiness verification
// are owned by internal/rollback so CLI and TUI share the same safety rules.
package rollback

import (
	"context"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	behavior "github.com/rootmyself/dcraft/internal/rollback"
)

// Feature is the registered rollback command.
type Feature struct {
	// catalog is the language the run started in (decision D2).
	// Present, Document and the wizard preview resolve their text in it.
	catalog *i18n.Catalog
	control *behavior.Controller
}

func New(control *behavior.Controller) *Feature { return &Feature{control: control} }

func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:           "rollback",
		Title:          msgTitle,
		Summary:        msgSummary,
		Usage:          msgUsage,
		Section:        core.SectionData,
		Destructive:    true,
		Approval:       core.ApprovalPreviousGood,
		RecordsHistory: true,
		Flags: []core.Flag{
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

// Plan is the read-only preview shown before the previous_version approval is
// collected. It changes nothing and never claims an exact future-state diff.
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

// Document implements core.ViewPresenter so the TUI renders the structured
// rollback report instead of the CLI string. The CLI keeps its own text.
func (f *Feature) Document(res core.Result) core.Document {
	return behavior.Document(res)
}
