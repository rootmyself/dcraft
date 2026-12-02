// Package initconfig registers the flat `dcraft init` command. The generator,
// validator and atomic save live in internal/initconfig so the CLI and the TUI
// wizard use exactly the same rules.
package initconfig

import (
	"context"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	initimpl "github.com/rootmyself/dcraft/internal/initconfig"
)

// Feature is the registered first-run configuration command.
type Feature struct {
	control *initimpl.Controller
	// catalog is the language the run started in; the wizard preview and the
	// cancelled diagnostic resolve their text in it.
	catalog *i18n.Catalog
}

func New(control *initimpl.Controller) *Feature { return &Feature{control: control} }

func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:    "init",
		Title:   initimpl.Title(),
		Summary: initimpl.Summary(),
		Usage:   initimpl.Usage(),
		Section: core.SectionConfig,
		// Generation and `docker compose config` validation do not need a
		// reachable engine; the narrow requirement keeps init usable while the
		// engine is stopped. A missing Compose is reported by the validation
		// stage with its own diagnostic.
		Requires:       core.Requirements{core.RequirementDockerCLI},
		TargetOptional: true,
		Wizard:         true,
		// Initial configuration opens the configuration section: it is the
		// first thing a new project needs.
		Menu: []core.MenuEntry{
			{Kind: core.MenuRun, Feature: "init", Label: initimpl.Title(), Summary: initimpl.Summary(), Order: 0},
		},
		Flags: []core.Flag{
			{
				Name: "from", Kind: core.FlagString, Required: true,
				Usage: i18n.Msg("feature.init.flag.from.usage"),
			},
			{
				Name: "service-name", Kind: core.FlagString, Required: true,
				Usage: i18n.Msg("feature.init.flag.service_name.usage"),
			},
			{
				Name: "context", Kind: core.FlagString,
				Usage: i18n.Msg("feature.init.flag.context.usage"),
			},
			{
				Name: "dockerfile", Kind: core.FlagString,
				Usage: i18n.Msg("feature.init.flag.dockerfile.usage"),
			},
			{
				Name: "image", Kind: core.FlagString,
				Usage: i18n.Msg("feature.init.flag.image.usage"),
			},
			{
				Name: "output", Shorthand: "o", Kind: core.FlagString,
				Usage: i18n.Msg("feature.init.flag.output.usage"),
			},
			{
				Name: "port", Kind: core.FlagList,
				Usage: i18n.Msg("feature.init.flag.port.usage"),
			},
			{
				Name: "volume", Kind: core.FlagList,
				Usage: i18n.Msg("feature.init.flag.volume.usage"),
			},
			{
				Name: "env-var", Kind: core.FlagList,
				Usage: i18n.Msg("feature.init.flag.env_var.usage"),
			},
			{
				Name: "command", Kind: core.FlagList,
				Usage: i18n.Msg("feature.init.flag.command.usage"),
			},
			{
				Name: "restart", Kind: core.FlagString,
				Usage: i18n.Msg("feature.init.flag.restart.usage"),
			},
		},
	}
}

// Run implements core.Feature. The wizard "steps" run only builds questions;
// "apply" and the ordinary CLI path share the same generator and saver.
func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.catalog = in.Catalog
	initimpl.SetCatalog(in.Catalog)
	if f.control == nil {
		return nil, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     i18n.Resolve(f.catalog, msgNoControl),
			NextActions: []string{i18n.Resolve(f.catalog, msgNoControlNext)},
		})
	}
	if in.Option("wizard") == "steps" {
		return f.control.WizardSteps(ctx, in)
	}
	return f.control.Run(ctx, in)
}

// Plan is the CLI's read-only preview before the ordinary (no-approval) save.
// It shows the exact file and effects and writes nothing.
func (f *Feature) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	f.catalog = in.Catalog
	initimpl.SetCatalog(in.Catalog)
	if f.control == nil {
		return core.Plan{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     i18n.Resolve(f.catalog, msgNoControl),
			NextActions: []string{i18n.Resolve(f.catalog, msgNoControlNext)},
		})
	}
	return f.control.Plan(ctx, in)
}

// RequiredApproval implements core.ConditionalApproval: file_overwrite is
// needed only when the chosen destination already exists.
func (f *Feature) RequiredApproval(ctx context.Context, in core.Invocation) (core.ApprovalKind, error) {
	f.catalog = in.Catalog
	initimpl.SetCatalog(in.Catalog)
	if f.control == nil {
		return core.ApprovalNone, nil
	}
	return f.control.RequiredApproval(ctx, in)
}

// WizardPreview implements core.Wizard. It describes the generated content and
// effects without saving.
func (f *Feature) WizardPreview(answers map[string]string) (string, error) {
	if f.control == nil {
		return "", core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     i18n.Resolve(f.catalog, msgNoControl),
			NextActions: []string{i18n.Resolve(f.catalog, msgNoControlNext)},
		})
	}
	return f.control.WizardPreview(answers)
}

func (f *Feature) Present(res core.Result, width int) string {
	return initimpl.Present(res, width)
}

// Document implements core.ViewPresenter: the saved path and the next command
// carry declared value kinds in the TUI while the CLI text is unchanged.
func (f *Feature) Document(res core.Result) core.Document {
	return initimpl.Document(res)
}

// CanceledDiagnostic describes the atomic save window honestly.
func (f *Feature) CanceledDiagnostic() core.Diagnostic {
	return initimpl.CanceledDiagnostic()
}

// The feature owns the "not wired" diagnostic: it is the only place a nil
// controller can appear.
const (
	msgNoControl     = i18n.MsgID("feature.init.diagnostic.not_wired")
	msgNoControlNext = i18n.MsgID("feature.init.diagnostic.not_wired_next")
)
