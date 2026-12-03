// Package up implements the flat `dcraft up` command. It is a thin
// registration unit: all behavior is owned by internal/lifecycle so CLI and TUI
// share the same safety rules.
package up

import (
	"context"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/lifecycle"
)

// Feature is the registered up command.
type Feature struct {
	// catalog is the language the run started in; Document resolves the
	// structured TUI view in it (decision D2).
	catalog *i18n.Catalog
	control *lifecycle.Controller
}

func New(control *lifecycle.Controller) *Feature { return &Feature{control: control} }

func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:             "up",
		Title:            msgTitle,
		Summary:          msgSummary,
		Usage:            msgUsage,
		Section:          core.SectionOperate,
		RecordsHistory:   true,
		SupportsServices: true,
		StreamsProgress:  true,
		Hooks:            core.HookUpUpdate,
		Menu: []core.MenuEntry{
			{Kind: core.MenuRun, Feature: "up", Label: msgMenuLabel, Summary: msgMenuSummary, Order: 0},
		},
	}
}

func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.catalog = in.Catalog
	cat := i18n.OrKorean(in.Catalog)
	if f.control == nil {
		return nil, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     i18n.Msg(msgNoController).String(cat),
			NextActions: []string{i18n.Msg(msgNoControllerNext).String(cat)},
		})
	}
	return f.control.Run(ctx, in, lifecycle.ActionUp)
}

func (f *Feature) Present(res core.Result, width int) string {
	return lifecycle.Present(res, width, f.catalog)
}

// Document implements core.ViewPresenter. The TUI renders the structured
// version; the CLI keeps Present above, unchanged.
func (f *Feature) Document(res core.Result) core.Document {
	return lifecycle.Document(res, f.catalog)
}
