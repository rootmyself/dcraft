// Package backup registers the flat `dcraft backup` command. Behavior,
// Korean guidance and the archive contract are owned by internal/backup so the
// CLI and TUI share the same safety rules.
package backup

import (
	"context"
	"strings"

	backupimpl "github.com/rootmyself/dcraft/internal/backup"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Feature is the registered backup command.
type Feature struct {
	control *backupimpl.Controller
	// catalog is the language the run started in; the wizard preview resolves
	// its text in it.
	catalog *i18n.Catalog
}

func New(control *backupimpl.Controller) *Feature { return &Feature{control: control} }

func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:           "backup",
		Title:          backupimpl.MsgTitle,
		Summary:        backupimpl.MsgSummary,
		Usage:          backupimpl.MsgUsage,
		Section:        core.SectionData,
		RecordsHistory: true,
		Wizard:         true,
		Flags: []core.Flag{
			{
				Name:      "output",
				Shorthand: "o",
				Kind:      core.FlagString,
				Required:  true,
				Usage:     i18n.Msg("feature.backup.flag.output.usage"),
			},
			{
				Name:     "volume",
				Kind:     core.FlagList,
				Required: false,
				Usage:    i18n.Msg("feature.backup.flag.volume.usage"),
			},
			{
				Name:     "bind",
				Kind:     core.FlagList,
				Required: false,
				Usage:    i18n.Msg("feature.backup.flag.bind.usage"),
			},
			{
				Name:     "image",
				Kind:     core.FlagList,
				Required: false,
				Usage:    i18n.Msg("feature.backup.flag.image.usage"),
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
			Message:     i18n.Resolve(f.catalog, backupimpl.MsgNoBackend),
			NextActions: []string{i18n.Resolve(f.catalog, backupimpl.MsgNoBackendAction)},
		})
	}
	switch in.Option("wizard") {
	case "steps":
		return f.control.WizardSteps(ctx, in)
	case "apply":
		// The TUI wizard answers use the same names as the CLI flags. The
		// mixed "sources" answer carries volume:<key>, bind:<path> and
		// image:<service> lines; they become the three repeatable option lists
		// on the same Run path.
		if in.OptionLists == nil {
			in.OptionLists = map[string][]string{}
		}
		volumes, binds, images := backupimpl.ParseWizardSelection(in.Option("sources"))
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
		if len(in.OptionLists["image"]) == 0 && len(images) > 0 {
			in.OptionLists["image"] = images
		}
	}
	return f.control.Run(ctx, in)
}

// Plan lets the interactive confirmation show the selected volumes, affected
// services, prior state and destination before anything is stopped.
func (f *Feature) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	f.catalog = in.Catalog
	if f.control == nil {
		return core.Plan{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     i18n.Resolve(f.catalog, backupimpl.MsgNoBackend),
			NextActions: []string{i18n.Resolve(f.catalog, backupimpl.MsgNoBackendAction)},
		})
	}
	return f.control.Plan(ctx, in)
}

// WizardPreview implements core.Wizard. It describes the effect of the
// answers collected by the TUI. The real consumer check and prior-state read
// happen again inside Run before any service is stopped.
func (f *Feature) WizardPreview(answers map[string]string) (string, error) {
	if f.control == nil {
		return "", core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     i18n.Resolve(f.catalog, backupimpl.MsgNoBackend),
			NextActions: []string{i18n.Resolve(f.catalog, backupimpl.MsgNoBackendAction)},
		})
	}
	return f.control.WizardPreview(answers), nil
}

func (f *Feature) Present(res core.Result, width int) string {
	return backupimpl.Present(res, width)
}

// Document implements core.ViewPresenter. The interactive screen reports the
// saved archive and keeps only the statements that change a later decision:
// sensitive contents, ownership limits when a host folder was archived, and the
// fact that dcraft never deletes old backups. The CLI keeps its full notice
// list.
func (f *Feature) Document(res core.Result) core.Document {
	return backupimpl.Document(res)
}
