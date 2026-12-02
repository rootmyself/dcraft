// Package environments registers the flat `dcraft environments` command. It
// creates, lists and removes named environment aliases (Compose file list,
// explicit env files, profiles) in the project's .dcraft.yaml. Selection rules
// live in internal/target and are unchanged: this feature never selects an
// alias and never touches Compose files or Docker.
package environments

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	envconfig "github.com/rootmyself/dcraft/internal/environments"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Feature is the registered environments command.
type Feature struct {
	// projectDir is captured by the wizard "steps" run so the pure
	// WizardPreview can resolve relative paths. The wizard interface only
	// receives answers.
	projectDir string
	// catalog is the language the run started in; the wizard preview resolves
	// its copy in it, because the preview interface receives only answers.
	catalog *i18n.Catalog
}

// New builds the registered command.
func New() *Feature { return &Feature{} }

// Payload is the machine-readable result, published as data.environments. It
// contains alias configuration only: no env-file path contents, values or
// resolved Compose configuration.
type Payload struct {
	Environments Report `json:"environments"`
}

// Report is the list of registered aliases after the requested action.
type Report struct {
	Action     string      `json:"action"`
	ConfigFile string      `json:"config_file"`
	Aliases    []AliasView `json:"aliases"`
}

// AliasView is one alias exactly as configured (paths resolved against the
// project folder for stable machine comparison).
type AliasView struct {
	Name     string   `json:"name"`
	Files    []string `json:"files"`
	EnvFiles []string `json:"env_files"`
	Profiles []string `json:"profiles"`
}

// Descriptor implements core.Feature.
func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:    "environments",
		Title:   msgTitle,
		Summary: msgSummary,
		Usage:   msgUsage,
		Section: core.SectionConfig,
		// Alias editing is local project-config work. It needs no engine or
		// Compose, so it declares the smallest published preflight set.
		Requires:       core.Requirements{core.RequirementDockerCLI},
		TargetOptional: true,
		Wizard:         true,
		// One feature offers two entry points: creating (and removing) an
		// alias, and switching the active target to one. They sit under one
		// heading so the section reads as groups instead of a flat list.
		Menu: []core.MenuEntry{
			{Kind: core.MenuGroup, Feature: "environments", Label: msgMenuGroup, Summary: msgMenuGroupSummary, Order: 1},
			{Kind: core.MenuRun, Feature: "environments", Label: msgMenuCreate, Summary: msgMenuCreateSummary, Parent: "environments"},
			{Kind: core.MenuSwitchEnvironment, Feature: "environments", Label: msgMenuSwitch, Summary: msgMenuSwitchSummary, Parent: "environments", Order: 1},
		},
		Flags: []core.Flag{
			{Name: "add", Kind: core.FlagBool, Usage: msgFlagAdd},
			{Name: "list", Kind: core.FlagBool, Usage: msgFlagList},
			{Name: "remove", Kind: core.FlagBool, Usage: msgFlagRemove},
			{Name: "name", Kind: core.FlagString, Usage: msgFlagName},
		},
	}
}

// Run implements core.Feature. Options["wizard"]="steps" returns the guided
// flow; "apply" saves the collected answers. Otherwise explicit flags choose
// add/list/remove. Nothing is inferred or selected implicitly.
func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.catalog = in.Catalog
	f.projectDir = in.Target.ProjectDir
	f.catalog = in.Catalog
	switch in.Option("wizard") {
	case "steps":
		return f.wizardSteps(in), nil
	case "apply":
		return f.applyWizard(in)
	}
	return f.runFlags(in)
}

func (f *Feature) runFlags(in core.Invocation) (any, error) {
	add := in.BoolOption("add")
	list := in.BoolOption("list")
	remove := in.BoolOption("remove")
	switch {
	case countTrue(add, list, remove) == 0:
		return nil, inputError(text(f.catalog, msgActionRequired), "", f.catalog)
	case countTrue(add, list, remove) > 1:
		return nil, inputError(text(f.catalog, msgActionConflict), "", f.catalog)
	case add:
		name, err := requiredName(in)
		if err != nil {
			return nil, err
		}
		return f.change(in, "add", core.Environment{
			Name:     name,
			Files:    append([]string{}, in.Target.Files...),
			EnvFiles: append([]string{}, in.Target.EnvFiles...),
			Profiles: append([]string{}, in.Target.Profiles...),
		})
	case remove:
		name, err := requiredName(in)
		if err != nil {
			return nil, err
		}
		return f.change(in, "remove", core.Environment{Name: name})
	default:
		return f.list(in)
	}
}

func requiredName(in core.Invocation) (string, error) {
	name := strings.TrimSpace(in.Option("name"))
	if name == "" {
		return "", inputError(text(in.Catalog, msgMissingName), "", in.Catalog)
	}
	return name, nil
}

func (f *Feature) change(in core.Invocation, action string, env core.Environment) (Payload, error) {
	stage := text(f.catalog, msgStageSave)
	if action == "remove" {
		stage = text(f.catalog, msgStageRemove)
	}
	cat, err := core.RunStageValue(in.Reporter, action, stage, func() (envconfig.Catalog, error) {
		switch action {
		case "add":
			return envconfig.Add(in.Target.ProjectDir, env, in.Catalog)
		case "remove":
			return envconfig.Remove(in.Target.ProjectDir, env.Name, in.Catalog)
		default:
			return envconfig.Catalog{}, inputError(text(f.catalog, msgActionConflict), action, f.catalog)
		}
	})
	if err != nil {
		return Payload{}, mapError(err, f.catalog)
	}
	return payloadFrom(cat, action), nil
}

func (f *Feature) list(in core.Invocation) (Payload, error) {
	cat, err := core.RunStageValue(in.Reporter, "list", text(f.catalog, msgStageList), func() (envconfig.Catalog, error) {
		return envconfig.Load(in.Target.ProjectDir, in.Catalog)
	})
	if err != nil {
		return Payload{}, mapError(err, f.catalog)
	}
	return payloadFrom(cat, "list"), nil
}

func payloadFrom(cat envconfig.Catalog, action string) Payload {
	report := Report{
		Action:     action,
		ConfigFile: cat.Path,
		Aliases:    make([]AliasView, 0, len(cat.Environments)),
	}
	for _, env := range cat.Environments {
		report.Aliases = append(report.Aliases, AliasView{
			Name:     env.Name,
			Files:    nonNil(env.Files),
			EnvFiles: nonNil(env.EnvFiles),
			Profiles: nonNil(env.Profiles),
		})
	}
	return Payload{Environments: report}
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return append([]string{}, values...)
}

func (f *Feature) wizardSteps(in core.Invocation) core.WizardSpec {
	return core.WizardSpec{
		Title: msgWizardTitle,
		// A successful apply issues the alias named by this step, so the TUI
		// selects it without branching on the feature.
		EnvironmentAnswer: "name",
		Steps: []core.WizardStep{
			{
				Name: "name", Title: msgWizardNameTitle, Prompt: msgWizardNamePrompt,
				AllowCustom: true, CustomHint: msgWizardNameHint,
			},
			{
				Name: "files", Title: msgWizardFilesTitle, Prompt: msgWizardFilesPrompt,
				AllowCustom: true, List: true, CustomHint: msgWizardFilesHint,
				Default: strings.Join(in.Target.Files, "\n"),
			},
			{
				Name: "env_files", Title: msgWizardEnvFilesTitle, Prompt: msgWizardEnvFilesPrompt,
				AllowCustom: true, List: true, CustomHint: msgWizardEnvFilesHint, Optional: true,
			},
			{
				Name: "profiles", Title: msgWizardProfilesTitle, Prompt: msgWizardProfilesPrompt,
				AllowCustom: true, List: true, CustomHint: msgWizardProfilesHint, Optional: true,
			},
		},
	}
}

// WizardPreview implements core.Wizard. It validates the collected answers and
// renders the exact .dcraft.yaml section; nothing is written. It never reads
// env-file values.
func (f *Feature) WizardPreview(answers map[string]string) (string, error) {
	env, err := environmentFromAnswers(answers, f.catalog)
	if err != nil {
		return "", err
	}
	section, err := envconfig.RenderAdd(f.projectDir, env, f.catalog)
	if err != nil {
		return "", mapError(err, f.catalog)
	}
	var b strings.Builder
	b.WriteString(text(f.catalog, msgWizardPreviewTitle))
	b.WriteString("\n\n")
	b.WriteString(section)
	b.WriteString("\n")
	fmt.Fprintf(&b, "%s%s\n", text(f.catalog, msgWizardConfigPrefix), filepath.Join(f.projectDir, envconfig.FileName))
	b.WriteString(text(f.catalog, msgWizardPreviewConfirm))
	b.WriteString("\n")
	b.WriteString(text(f.catalog, msgDisclosure))
	return strings.TrimRight(b.String(), "\n"), nil
}

func (f *Feature) applyWizard(in core.Invocation) (Payload, error) {
	env, err := environmentFromAnswers(in.Options, in.Catalog)
	if err != nil {
		return Payload{}, err
	}
	return f.change(in, "add", env)
}

func environmentFromAnswers(answers map[string]string, cat *i18n.Catalog) (core.Environment, error) {
	name := strings.TrimSpace(answers["name"])
	if name == "" {
		return core.Environment{}, inputError(text(cat, msgMissingName), "", cat)
	}
	return core.Environment{
		Name:     name,
		Files:    splitAnswers(answers["files"]),
		EnvFiles: splitAnswers(answers["env_files"]),
		Profiles: splitAnswers(answers["profiles"]),
	}, nil
}

// splitAnswers decodes ordered wizard list items without treating commas as separators.
func splitAnswers(value string) []string {
	fields := strings.Split(value, "\n")
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if trimmed := strings.TrimSpace(field); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func mapError(err error, cat *i18n.Catalog) error {
	var ie *envconfig.InputError
	if errors.As(err, &ie) {
		return inputError(ie.Message, ie.Detail, cat)
	}
	return err
}

func inputError(message, detail string, cat *i18n.Catalog) *core.Error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryInvalidOption,
		Severity:    core.SeverityError,
		Message:     message,
		Detail:      detail,
		NextActions: []string{text(cat, msgInputActionOne), text(cat, msgInputActionTwo)},
	})
}

func countTrue(values ...bool) int {
	n := 0
	for _, value := range values {
		if value {
			n++
		}
	}
	return n
}
