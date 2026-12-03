// Package restore registers the flat `dcraft restore` command. Behavior,
// Korean guidance and the safe replacement contract are owned by
// internal/restore so CLI and TUI share the same safety rules.
package restore

import (
	"context"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	restoreimpl "github.com/rootmyself/dcraft/internal/restore"
)

// Feature is the registered restore command.
type Feature struct {
	control *restoreimpl.Controller
	// catalog is the language the run started in; the wizard preview and the
	// cancelled diagnostic resolve their text in it.
	catalog *i18n.Catalog
}

func New(control *restoreimpl.Controller) *Feature { return &Feature{control: control} }

func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:           "restore",
		Title:          restoreimpl.MsgTitle,
		Summary:        restoreimpl.MsgSummary,
		Usage:          restoreimpl.MsgUsage,
		Section:        core.SectionData,
		Destructive:    true,
		Approval:       core.ApprovalDataRestore,
		RecordsHistory: true,
		Wizard:         true,
		Flags: []core.Flag{
			{
				Name:     "backup",
				Kind:     core.FlagString,
				Required: true,
				Usage:    i18n.Msg("feature.restore.flag.backup.usage"),
			},
			{
				Name:  "volume",
				Kind:  core.FlagString,
				Usage: i18n.Msg("feature.restore.flag.volume.usage"),
			},
			{
				Name:  "bind",
				Kind:  core.FlagString,
				Usage: i18n.Msg("feature.restore.flag.bind.usage"),
			},
			{
				Name:  "safety-output",
				Kind:  core.FlagString,
				Usage: i18n.Msg("feature.restore.flag.safety_output.usage"),
			},
			{
				Name:  "allow-path-mismatch",
				Kind:  core.FlagBool,
				Usage: i18n.Msg("feature.restore.flag.allow_path_mismatch.usage"),
			},
			{
				Name:  "replace-image",
				Kind:  core.FlagBool,
				Usage: i18n.Msg("feature.restore.flag.replace_image.usage"),
			},
		},
	}
}

func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.catalog = in.Catalog
	if f.control == nil {
		return nil, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     i18n.Resolve(f.catalog, restoreimpl.MsgNoBackend),
			NextActions: []string{i18n.Resolve(f.catalog, restoreimpl.MsgNoBackendAction)},
		})
	}
	switch in.Option("wizard") {
	case "steps":
		return f.control.WizardSteps(ctx, in)
	case "apply":
		in = normalizeWizardInvocation(in)
	}
	return f.control.Run(ctx, in)
}

// normalizeWizardInvocation maps the TUI's single target answer onto the same
// option names the CLI uses. The command still validates and resolves
// everything through the shared controller.
func normalizeWizardInvocation(in core.Invocation) core.Invocation {
	if in.OptionLists == nil {
		in.OptionLists = map[string][]string{}
	}
	if in.Options == nil {
		in.Options = map[string]string{}
	}
	// The target and safety answers belong to the volume/bind flow. A reader
	// can go back and switch the artifact to an image after answering them, so
	// the image path must not inherit a volume or bind selection. The kind is
	// authoritative; an unreadable artifact keeps the existing behaviour and
	// fails in the controller with its own diagnostic.
	if restoreimpl.IsImageArtifact(in.Option("backup")) {
		delete(in.OptionLists, "volume")
		delete(in.OptionLists, "bind")
		delete(in.Options, "volume")
		delete(in.Options, "bind")
		delete(in.Options, "allow-path-mismatch")
		return in
	}
	volumes, binds := restoreimpl.ParseWizardTarget(in.Option("target"))
	if len(in.OptionLists["volume"]) == 0 {
		if len(volumes) > 0 {
			in.OptionLists["volume"] = volumes
		} else if volume := strings.TrimSpace(in.Option("volume")); volume != "" {
			in.OptionLists["volume"] = []string{volume}
		}
	}
	if len(in.OptionLists["bind"]) == 0 && len(binds) > 0 {
		in.OptionLists["bind"] = binds
	}
	if strings.TrimSpace(in.Option("volume")) == "" && len(volumes) > 0 {
		in.Options["volume"] = volumes[0]
	}
	if strings.TrimSpace(in.Option("bind")) == "" && len(binds) > 0 {
		in.Options["bind"] = binds[0]
	}
	if strings.TrimSpace(in.Option("safety-output")) == "" {
		if safety := strings.TrimSpace(in.Option("safety")); safety != "" {
			in.Options["safety-output"] = safety
		}
	}
	return in
}

// Plan shows the verified target, overwrite impact, interruption and safety
// backup location before the generic data_restore approval is collected.
func (f *Feature) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	if f.control == nil {
		return core.Plan{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     i18n.Resolve(f.catalog, restoreimpl.MsgNoBackend),
			NextActions: []string{i18n.Resolve(f.catalog, restoreimpl.MsgNoBackendAction)},
		})
	}
	if in.Option("wizard") == "apply" {
		// The generic plan runs before approval and must see the same selected
		// target the later apply run will use.
		in = normalizeWizardInvocation(in)
	}
	return f.control.Plan(ctx, in)
}

func (f *Feature) WizardSteps(ctx context.Context, in core.Invocation) (core.WizardSpec, error) {
	if f.control == nil {
		return core.WizardSpec{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     i18n.Resolve(f.catalog, restoreimpl.MsgNoBackend),
			NextActions: []string{i18n.Resolve(f.catalog, restoreimpl.MsgNoBackendAction)},
		})
	}
	return f.control.WizardSteps(ctx, in)
}

func (f *Feature) WizardPreview(answers map[string]string) (string, error) {
	if f.control == nil {
		return "", core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     i18n.Resolve(f.catalog, restoreimpl.MsgNoBackend),
			NextActions: []string{i18n.Resolve(f.catalog, restoreimpl.MsgNoBackendAction)},
		})
	}
	return f.control.WizardPreview(answers)
}

func (f *Feature) Present(res core.Result, width int) string {
	return restoreimpl.Present(res, width)
}

// Document implements core.ViewPresenter. The interactive screen keeps the
// replaced data and the statements that change a later decision; the CLI keeps
// its full notice list.
func (f *Feature) Document(res core.Result) core.Document {
	return restoreimpl.Document(res)
}

func (f *Feature) CanceledDiagnostic() core.Diagnostic {
	if f.control == nil {
		return core.Diagnostic{Message: i18n.Resolve(f.catalog, restoreimpl.MsgNoBackend), NextActions: []string{i18n.Resolve(f.catalog, restoreimpl.MsgNoBackendAction)}}
	}
	return f.control.CanceledDiagnostic()
}
