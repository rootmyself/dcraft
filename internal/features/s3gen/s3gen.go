// Package s3gen registers the flat `dcraft generate-s3-hook` command. It owns
// the guided S3 inputs, the preview and the save step. It never contacts S3,
// never runs the AWS CLI, never registers a hook and never grants script trust:
// registration and execution remain the explicit hooks/script_trust decisions.
package s3gen

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/generators"
	s3gen "github.com/rootmyself/dcraft/internal/generators/s3"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Feature is the registered generator command.
type Feature struct {
	// projectDir is captured by the wizard "steps" run so WizardPreview can
	// resolve relative paths; the wizard interface only receives answers.
	projectDir string
	// catalog is the language the run started in; the wizard preview and the
	// generated script resolve their text in it.
	catalog *i18n.Catalog
}

func New() *Feature { return &Feature{} }

// Payload is the machine-readable result, published as data.generator. It
// contains no credentials and no script body.
type Payload struct {
	Generator Report `json:"generator"`
}

// Report describes what was written. Registered is always false: registration
// is a separate explicit `dcraft hooks --add` decision.
type Report struct {
	Action              string   `json:"action"`
	Script              string   `json:"script"`
	ScriptPath          string   `json:"script_path"`
	Destination         string   `json:"destination"`
	DestinationRelative string   `json:"destination_relative,omitempty"`
	Source              string   `json:"source"`
	Mode                string   `json:"mode"`
	Profile             string   `json:"aws_profile,omitempty"`
	SHA256              string   `json:"sha256"`
	Created             bool     `json:"created"`
	Replaced            bool     `json:"replaced"`
	Registered          bool     `json:"registered"`
	TrustRequired       bool     `json:"trust_required"`
	NextCommands        []string `json:"next_commands"`
	Notices             []string `json:"notices"`
}

// Descriptor implements core.Feature. Saving a generated script uses the
// independent file_overwrite approval for both a new file and a replacement:
// non-interactive callers must pass it explicitly, and the TUI preview screen
// is the confirmation that supplies it. It is never reused as script_trust.
func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:    "generate-s3-hook",
		Title:   msgTitle,
		Summary: msgSummary,
		Usage:   msgUsage,
		Section: core.SectionConfig,
		// Saving a project file is a local-config edit. Only the Docker CLI
		// presence is required by the published preflight contract; the
		// generated script needs aws, but generation does not.
		Requires:       core.Requirements{core.RequirementDockerCLI},
		TargetOptional: true,
		Approval:       core.ApprovalFileOverwrite,
		Wizard:         true,
		// Generated host scripts live under the host-script heading with the
		// script this project already has.
		Menu: []core.MenuEntry{
			{Kind: core.MenuRun, Feature: "generate-s3-hook", Label: msgMenuLabel, Summary: msgMenuSummary, Parent: "hooks", Order: 1},
		},
		Flags: []core.Flag{
			{Name: "source", Kind: core.FlagString, Required: true, Usage: msgFlagSource},
			{Name: "mode", Kind: core.FlagString, Required: true, Usage: msgFlagMode},
			{Name: "dest", Kind: core.FlagString, Required: true, Usage: msgFlagDest},
			{Name: "output", Kind: core.FlagString, Required: true, Usage: msgFlagOut},
			{Name: "aws-profile", Kind: core.FlagString, Usage: msgFlagAwsProfile},
		},
	}
}

// Run implements core.Feature. Options["wizard"]="steps" returns the guided
// flow; "apply" saves the collected answers through the same path as CLI flags.
func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.catalog = in.Catalog
	f.projectDir = in.Target.ProjectDir
	f.catalog = in.Catalog
	switch in.Option("wizard") {
	case "steps":
		return f.wizardSteps(), nil
	case "apply":
		return f.generate(ctx, in)
	}
	return f.generate(ctx, in)
}

func (f *Feature) build(in core.Invocation) (s3gen.Generated, error) {
	layout, err := generators.ResolveLayout(in.Target.ProjectDir, in.Option("dest"), in.Option("output"), in.Catalog)
	if err != nil {
		return s3gen.Generated{}, inputError(err, f.catalog)
	}
	gen, err := s3gen.Build(s3gen.Input{
		Layout:  layout,
		Source:  in.Option("source"),
		Mode:    s3gen.Mode(in.Option("mode")),
		Profile: in.Option("aws-profile"),
		Catalog: in.Catalog,
	})
	if err != nil {
		return s3gen.Generated{}, inputError(err, f.catalog)
	}
	return gen, nil
}

func (f *Feature) generate(ctx context.Context, in core.Invocation) (any, error) {
	gen, err := core.RunStageValue(in.Reporter, "validate", text(f.catalog, msgStageValidate), func() (s3gen.Generated, error) {
		return f.build(in)
	})
	if err != nil {
		return nil, err
	}
	created, err := core.RunStageValue(in.Reporter, "write", text(f.catalog, msgStageWrite), func() (bool, error) {
		return generators.WriteScript(gen.Layout.ScriptPath, gen.Content)
	})
	if err != nil {
		return nil, core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryGeneratorFailed,
			Severity:    core.SeverityError,
			Message:     text(f.catalog, msgSaveFailed),
			Detail:      err.Error(),
			NextActions: []string{text(f.catalog, msgWriteActionOne), text(f.catalog, msgWriteActionTwo)},
		})
	}
	return f.payload(gen, created), nil
}

func (f *Feature) payload(gen s3gen.Generated, created bool) Payload {
	script := displayScript(gen.Layout)
	report := Report{
		Action:              "generate-s3-hook",
		Script:              script,
		ScriptPath:          gen.Layout.ScriptPath,
		Destination:         gen.Layout.Destination,
		DestinationRelative: gen.Layout.DestinationRel,
		Source:              gen.Source,
		Mode:                string(gen.Mode),
		Profile:             gen.Profile,
		SHA256:              gen.SHA256,
		Created:             created,
		Replaced:            !created,
		Registered:          false,
		TrustRequired:       true,
		NextCommands: []string{
			"dcraft hooks --add --stage pre --script " + shellQuote(script),
			"dcraft up --approve script_trust",
		},
		Notices: []string{
			text(f.catalog, msgDoneNotRun),
			text(f.catalog, msgDoneTrust),
			text(f.catalog, msgDoneGeneration),
			text(f.catalog, msgDoneAWS),
		},
	}
	if gen.Mode == s3gen.ModeTar {
		report.Notices = append(report.Notices, text(f.catalog, msgDoneTarSafe))
	} else {
		report.Notices = append(report.Notices, text(f.catalog, msgDoneNoDelete))
	}
	if !created {
		report.Notices = append([]string{text(f.catalog, msgPlanReplaceFile)}, report.Notices...)
	}
	if !gen.Layout.ScriptInsideProject {
		report.Notices = append(report.Notices, text(f.catalog, msgDoneOutside))
	}
	return Payload{Generator: report}
}

// Plan implements core.Planner so the CLI shows the exact effects before the
// save. It writes nothing and contacts no remote.
func (f *Feature) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	f.catalog = in.Catalog
	gen, err := f.build(in)
	if err != nil {
		return core.Plan{}, err
	}
	return core.Plan{Text: i18n.Raw(previewText(gen, f.catalog))}, nil
}

func (f *Feature) wizardSteps() core.WizardSpec {
	return core.WizardSpec{
		Title: msgWizardTitle,
		Steps: []core.WizardStep{
			{Name: "source", Title: msgWizardSourceTitle, Prompt: msgWizardSourcePrompt, AllowCustom: true, CustomHint: msgWizardSourceHint},
			{
				Name: "mode", Title: msgWizardModeTitle, Prompt: msgWizardModePrompt, Default: "sync",
				Options: []core.WizardOption{
					{Value: "sync", Label: msgWizardSyncLabel},
					{Value: "tar", Label: msgWizardTarLabel},
				},
			},
			{Name: "dest", Title: msgWizardDestTitle, Prompt: msgWizardDestPrompt, AllowCustom: true, Default: "deploy", CustomHint: msgWizardDestHint},
			{Name: "output", Title: msgWizardOutTitle, Prompt: msgWizardOutPrompt, AllowCustom: true, Default: "scripts/s3-sync.sh", CustomHint: msgWizardOutHint},
		},
	}
}

// WizardPreview implements core.Wizard. It is the confirmation screen before
// the same engine Run path saves the file.
func (f *Feature) WizardPreview(answers map[string]string) (string, error) {
	project := f.projectDir
	if project == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", inputError(err, f.catalog)
		}
		project = cwd
	}
	layout, err := generators.ResolveLayout(project, answers["dest"], answers["output"], f.catalog)
	if err != nil {
		return "", inputError(err, f.catalog)
	}
	gen, err := s3gen.Build(s3gen.Input{
		Layout:  layout,
		Source:  answers["source"],
		Mode:    s3gen.Mode(answers["mode"]),
		Profile: answers["aws-profile"],
	})
	if err != nil {
		return "", inputError(err, f.catalog)
	}
	return previewText(gen, f.catalog), nil
}

func previewText(gen s3gen.Generated, cat *i18n.Catalog) string {
	layout := gen.Layout
	save := text(cat, msgPlanNewFile)
	if gen.Existed {
		save = text(cat, msgPlanReplaceFile)
	}
	script := displayScript(layout)
	var b strings.Builder
	b.WriteString(text(cat, msgPlanHeader))
	b.WriteString("\n\n")
	b.WriteString(text(cat, msgPlanNoNetwork))
	b.WriteString("\n")
	b.WriteString(text(cat, msgPlanNoRegister))
	b.WriteString("\n\n")

	fmt.Fprintf(&b, "%s\n", text(cat, msgPlanNext))
	fmt.Fprintf(&b, "  dcraft hooks --add --stage pre --script %s\n", shellQuote(script))
	fmt.Fprintf(&b, "  dcraft up --approve script_trust\n")
	b.WriteString(text(cat, msgPreviewApprovalNote))

	fmt.Fprintf(&b, "%s\n", text(cat, msgPlanApproval))
	b.WriteString(text(cat, msgPreviewOverwriteNote))
	b.WriteString(text(cat, msgPreviewApprovalSeparate))

	fmt.Fprintf(&b, "%s\n", text(cat, msgPlanInputs))
	fmt.Fprintf(&b, "%s", text(cat, msgPreviewSource, gen.Source))
	fmt.Fprintf(&b, "%s", text(cat, msgPreviewMode, modeLabel(gen.Mode, cat)))
	fmt.Fprintf(&b, "%s", text(cat, msgPreviewDest, layout.Destination))
	if layout.DestinationRel != layout.Destination {
		fmt.Fprintf(&b, "%s", text(cat, msgPreviewProjectRel, layout.DestinationRel))
	}
	fmt.Fprintf(&b, "%s", text(cat, msgPreviewScript, layout.ScriptPath))
	if layout.ScriptRel != layout.ScriptPath {
		fmt.Fprintf(&b, "%s", text(cat, msgPreviewProjectRel, layout.ScriptRel))
	}
	fmt.Fprintf(&b, "%s", text(cat, msgPreviewProjectFolder, layout.ProjectDir))
	if gen.Profile != "" {
		fmt.Fprintf(&b, "%s", text(cat, msgPreviewProfile, gen.Profile))
	}
	b.WriteString("\n")

	fmt.Fprintf(&b, "%s\n", text(cat, msgPlanExecution))
	b.WriteString(text(cat, msgPreviewRuns))
	fmt.Fprintf(&b, "  %s\n", save)
	b.WriteString(text(cat, msgPreviewModeLine))
	b.WriteString("\n")

	fmt.Fprintf(&b, "%s\n", text(cat, msgPlanEffects))
	b.WriteString(commandPreview(gen, cat))
	b.WriteString("\n")

	fmt.Fprintf(&b, "%s\n", text(cat, msgPlanPrereq))
	b.WriteString(text(cat, msgPlanPrereqBody))
	b.WriteString("\n\n")

	fmt.Fprintf(&b, "%s\n", text(cat, msgPlanFailure))
	b.WriteString(text(cat, msgPlanFailureBody))
	b.WriteString("\n\n")

	fmt.Fprintf(&b, "%s\n", text(cat, msgPlanEdit))
	b.WriteString(text(cat, msgPlanEditBody))
	return strings.TrimRight(b.String(), "\n")
}

func commandPreview(gen s3gen.Generated, cat *i18n.Catalog) string {
	profile := ""
	if gen.Profile != "" {
		profile = " --profile " + shellQuote(gen.Profile)
	}
	source := shellQuote(gen.Source)
	dest := shellQuote(gen.Layout.Destination)
	var b strings.Builder
	if gen.Mode == s3gen.ModeTar {
		b.WriteString(text(cat, msgTarStepIntro))
		fmt.Fprintf(&b, "%s", text(cat, msgTarStepDownload, source, profile))
		b.WriteString(text(cat, msgTarStepGzip))
		b.WriteString(text(cat, msgTarStepList))
		b.WriteString(text(cat, msgTarStepListVerbose))
		b.WriteString(text(cat, msgTarStepExtract))
		fmt.Fprintf(&b, "%s", text(cat, msgTarStepCopy, dest))
		b.WriteString(text(cat, msgTarStepReject))
		b.WriteString(text(cat, msgTarStepStage))
		b.WriteString(text(cat, msgTarStepKeep))
		b.WriteString(text(cat, msgTarStepCleanup))
		return b.String()
	}
	b.WriteString(text(cat, msgSyncStepIntro))
	fmt.Fprintf(&b, "%s", text(cat, msgSyncStepRun, source, dest, profile))
	b.WriteString(text(cat, msgSyncStepNoDelete))
	b.WriteString(text(cat, msgSyncStepKeep))
	return b.String()
}

func modeLabel(mode s3gen.Mode, cat *i18n.Catalog) string {
	if mode == s3gen.ModeTar {
		return text(cat, msgModeLabelTar)
	}
	return text(cat, msgModeLabelSync)
}

func displayScript(layout generators.Layout) string {
	if layout.ScriptInsideProject && layout.ScriptRel != "" {
		return layout.ScriptRel
	}
	return layout.ScriptPath
}

func shellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func inputError(err error, cat *i18n.Catalog) *core.Error {
	var input *generators.InputError
	if errors.As(err, &input) {
		detail := input.Field
		if input.Detail != "" {
			detail = input.Field + "=" + input.Detail
		}
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryGeneratorInputInvalid,
			Severity:    core.SeverityError,
			Message:     input.Message,
			Detail:      detail,
			NextActions: []string{text(cat, msgInputActionOne), text(cat, msgInputActionTwo)},
		})
	}
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryGeneratorInputInvalid,
		Severity:    core.SeverityError,
		Message:     text(cat, msgInputInvalid),
		Detail:      err.Error(),
		NextActions: []string{text(cat, msgInputActionOne), text(cat, msgInputActionTwo)},
	})
}

// Present renders the saved script, its identity and the explicit next commands.
func (f *Feature) Present(res core.Result, width int) string {
	return core.ValueLinesText(f.presentLines(res))
}

// Document implements core.ViewPresenter: the S3 source is a URL, the script
// and destination are paths, and the next commands are commands; the CLI text
// is unchanged.
func (f *Feature) Document(res core.Result) core.Document {
	return core.Document{Blocks: []core.Block{{Kind: core.BlockValueLines, Lines: f.documentLines(res)}}}
}

// documentLines is the saved-script screen in the interactive surface's terms.
// Creating a script is not registering or running it, and the next decision is a
// screen of its own; the success report stops at the saved file.
func (f *Feature) documentLines(res core.Result) []core.ValueLine {
	lines := f.presentLines(res)
	for i, line := range lines {
		if len(line) != 1 || line[0].Text != text(f.catalog, msgNextCommandsHeading) {
			continue
		}
		return lines[:i]
	}
	return lines
}

func (f *Feature) presentLines(res core.Result) []core.ValueLine {
	payload, ok := res.Data.(Payload)
	if !ok {
		if ptr, ptrOK := res.Data.(*Payload); ptrOK && ptr != nil {
			payload = *ptr
		} else {
			return []core.ValueLine{{{Text: text(f.catalog, msgNoPayload)}}}
		}
	}
	report := payload.Generator
	lines := []core.ValueLine{
		{{Text: text(f.catalog, msgDoneHeader)}},
		nil,
		{{Text: text(f.catalog, msgDoneScript) + ": "}, {Text: report.Script, Kind: core.ValuePath}},
		{{Text: text(f.catalog, msgDoneSource) + ": "}, {Text: report.Source, Kind: core.ValueURL}},
		{{Text: text(f.catalog, msgDoneDest) + ": "}, {Text: report.Destination, Kind: core.ValuePath}},
		{{Text: text(f.catalog, msgDoneMode) + ": " + report.Mode}},
	}
	if report.Replaced {
		lines = append(lines, core.ValueLine{{Text: text(f.catalog, msgDoneSave) + text(f.catalog, msgSaveReplaced)}})
	} else {
		lines = append(lines, core.ValueLine{{Text: text(f.catalog, msgDoneSave) + text(f.catalog, msgSaveCreated)}})
	}
	lines = append(lines, core.ValueLine{{Text: text(f.catalog, msgDoneSHA) + ": sha256:" + report.SHA256}}, nil)
	for _, notice := range report.Notices {
		lines = append(lines, core.ValueLine{{Text: "- " + notice}})
	}
	lines = append(lines, nil, core.ValueLine{{Text: text(f.catalog, msgNextCommandsHeading)}})
	for _, command := range report.NextCommands {
		lines = append(lines, core.ValueLine{{Text: "  "}, {Text: command, Kind: core.ValueCommand}})
	}
	return lines
}
