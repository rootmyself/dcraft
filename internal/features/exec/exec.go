// Package exec implements the flat `exec` command: run the user's exact argv
// inside one running container instance. It never assumes a shell, never picks
// the first instance of a scaled service, and always returns the terminal to
// the management screen after an attached command.
package exec

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/selector"
	"github.com/rootmyself/dcraft/internal/stack"
)

// Stable stage names published for both interfaces and machine consumers.
const (
	stageSelect = "select_instance"
	stageAttach = "attach"
)

// Feature is the registered exec command.
type Feature struct {
	// catalog is the language the run started in (decision D2).
	// Present, Document and the wizard preview resolve their text in it.
	catalog  *i18n.Catalog
	backend  stack.Backend
	streamer stack.Streamer
}

func New(backend stack.Backend, streamer stack.Streamer) *Feature {
	return &Feature{backend: backend, streamer: streamer}
}

// Report is the machine-readable data of a successful exec result. Stdout and
// Stderr are populated only in JSON mode, where the command is captured
// instead of attached to the terminal.
type Report struct {
	Service  string   `json:"service"`
	Instance string   `json:"instance"`
	Index    int      `json:"index"`
	Command  []string `json:"command"`
	TTY      bool     `json:"tty"`
	ExitCode int      `json:"exit_code"`
	// Substituted reports that bash was missing and /bin/sh ran instead.
	Substituted bool `json:"substituted,omitempty"`
	// Notices are the one-time guidance this run produced, such as the ignore
	// rule for a newly created command store.
	Notices []string `json:"notices,omitempty"`
	Stdout  string   `json:"stdout,omitempty"`
	Stderr  string   `json:"stderr,omitempty"`
}

// Payload is the feature result payload. JSON consumers read data.exec.
type Payload struct {
	Exec Report `json:"exec"`
}

func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:             "exec",
		Title:            msgTitle,
		Summary:          msgSummary,
		Usage:            msgUsage,
		Section:          core.SectionInspect,
		ReadOnly:         true,
		SupportsServices: true,
		AcceptsArgs:      true,
		Menu: []core.MenuEntry{
			{Kind: core.MenuRun, Feature: "exec", Label: msgTitle, Summary: msgSummary, Order: 1},
		},
		Flags: []core.Flag{
			{Name: "index", Shorthand: "i", Kind: core.FlagString, Usage: msgFlagIndex},
			{Name: "no-tty", Shorthand: "T", Kind: core.FlagBool, Usage: msgFlagNoTTY},
			{Name: "forget", Kind: core.FlagString, Usage: msgFlagForget},
		},
	}
}

// LiveMode implements core.LiveFeature: the command's output and input are
// user data, not a result document.
func (f *Feature) LiveMode() core.LiveMode { return core.LiveAttach }

// CanceledDiagnostic implements core.CanceledReporter. Leaving an attached
// command restores the terminal and never stops the service.
func (f *Feature) CanceledDiagnostic() core.Diagnostic {
	return core.Diagnostic{
		Category:    core.CategoryCanceled,
		Severity:    core.SeverityWarning,
		Message:     text(f.catalog, msgCanceled),
		NextActions: []string{text(f.catalog, msgCanceledActionOne), text(f.catalog, msgCanceledActionTwo)},
	}
}

// Run implements core.Feature.
func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.catalog = in.Catalog
	// Forgetting a remembered command is a local store edit: it never inspects
	// the stack and never attaches, so it works with the engine stopped.
	if forget := strings.TrimSpace(in.Option("forget")); forget != "" {
		return forgetCommand(in.Target.ProjectDir, forget, in.Catalog)
	}
	if f.backend == nil || f.streamer == nil {
		return nil, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(f.catalog, msgNoBackend),
			NextActions: []string{text(f.catalog, msgNoBackendAction)},
		})
	}
	command, err := commandArgv(in.Args, in.Catalog)
	if err != nil {
		return nil, err
	}
	index, err := parseIndex(in.Option("index"), in.Catalog)
	if err != nil {
		return nil, err
	}

	selection, err := core.RunStageValue(in.Reporter, stageSelect, text(f.catalog, msgStageSelect), func() (selector.Selection, error) {
		snap, inspectErr := f.backend.Inspect(ctx, in.Target)
		if inspectErr != nil {
			return selector.Selection{}, inspectErr
		}
		return selector.OneRunning(snap, in.Services, index, in.Catalog)
	})
	if err != nil {
		return nil, err
	}

	streams := in.IO.WithDefaults()
	attach := streams.TTY && !in.BoolOption("no-tty")
	var capturedOut, capturedErr bytes.Buffer
	if in.JSON {
		// A machine-readable result cannot stream user output. Capture it into
		// the payload and never attach an interactive terminal.
		attach = false
		streams.Stdout = &capturedOut
		streams.Stderr = &capturedErr
	}
	streams.TTY = attach

	req := stack.ExecRequest{
		Service: selection.Service.Name,
		Index:   composeIndex(selection),
		Command: command,
		TTY:     attach,
	}
	report := Report{
		Service:  req.Service,
		Instance: selection.Chosen.Name,
		Index:    selection.Chosen.Index,
		Command:  append([]string{}, command...),
		TTY:      attach,
	}

	in.Reporter.Begin(stageAttach, text(f.catalog, msgStageAttach))
	// An interactive attach that starts with bash asks the target first, so the
	// OCI "no such file" error never reaches the screen. The probe is one
	// non-interactive exec with discarded streams: it is not a stage and prints
	// nothing. Only exit 0 (bash present) and exit 1 (bash absent) decide; an
	// inconclusive probe attaches the requested argv unchanged.
	if attach && isBashCommand(req.Command) {
		probe, probeErr := f.probeBash(ctx, in.Target, req)
		if probeErr != nil {
			in.Reporter.End(stageAttach, core.StageCanceled, text(f.catalog, msgTerminalRestored))
			return nil, probeErr
		}
		if probe == probeBashAbsent {
			req.Command = append([]string{shellSh}, req.Command[1:]...)
			report.Command = append([]string{}, req.Command...)
			report.Substituted = true
			report.Notices = append(report.Notices, text(f.catalog, msgBashAbsent))
		}
	}
	result, streamErr := f.streamer.Exec(ctx, in.Target, req, streams)
	// An image without bash still gets a shell: one retry with /bin/sh, and the
	// substitution is stated. Any other failure is reported unchanged.
	if substituted, ok := substitutionRetry(req.Command, result.Output); ok && streamErr == nil && result.ExitCode != 0 {
		req.Command = substituted
		report.Command = append([]string{}, substituted...)
		in.Reporter.Begin(stageAttach, text(f.catalog, msgStageAttach))
		result, streamErr = f.streamer.Exec(ctx, in.Target, req, streams)
		report.Substituted = true
	}
	switch {
	case errors.Is(streamErr, context.Canceled), errors.Is(streamErr, context.DeadlineExceeded), ctx.Err() != nil:
		in.Reporter.End(stageAttach, core.StageCanceled, text(f.catalog, msgTerminalRestored))
		return nil, ctx.Err()
	case streamErr != nil:
		in.Reporter.End(stageAttach, core.StageFailed, "")
		return nil, execFailure(streamErr, in.Catalog)
	case result.ExitCode != 0:
		in.Reporter.End(stageAttach, core.StageFailed, "")
		return nil, remoteFailure(report, result, in.Catalog)
	}
	in.Reporter.End(stageAttach, core.StageSucceeded, "")
	if in.JSON {
		report.Stdout = capturedOut.String()
		report.Stderr = capturedErr.String()
	}
	// The store keeps exactly what ran, and only after it ran: a command that
	// failed to start is not offered again. A command that looks like it
	// carries a credential is never stored, even though it still ran.
	if looksLikeCredential(strings.Join(report.Command, " ")) {
		// Conditional, so it names the actual command's risk rather than
		// warning every reader about a value they did not type.
		report.Notices = append(report.Notices, text(in.Catalog, msgCredentialRisk))
	} else {
		remember := rememberCommand(in.Target.ProjectDir, report.Command, in.Catalog)
		if remember.Created {
			// The file exists for the first time, so this is the one place the
			// ignore rule can be stated.
			report.Notices = append(report.Notices, fmt.Sprintf(text(f.catalog, msgHistoryIgnore), historyIgnoreLine))
		}
	}
	return Payload{Exec: report}, nil
}

// Present implements core.Presenter for successful results.
func (f *Feature) Present(res core.Result, width int) string {
	return core.ValueLinesText(f.presentLines(res))
}

// Document implements core.ViewPresenter. The service and the command are
// declared kinds, so the TUI can paint them while the CLI text stays byte for
// byte the same.
func (f *Feature) Document(res core.Result) core.Document {
	return core.Document{Blocks: []core.Block{{Kind: core.BlockValueLines, Lines: f.presentLines(res)}}}
}

func (f *Feature) presentLines(res core.Result) []core.ValueLine {
	payload, ok := res.Data.(Payload)
	if !ok {
		return []core.ValueLine{{{Text: text(f.catalog, msgNoPayload)}}}
	}
	report := payload.Exec
	finished := text(f.catalog, msgFinished)
	if report.Substituted {
		finished += " " + text(f.catalog, msgSubstituted)
	}
	return []core.ValueLine{
		{{Text: finished}},
		{
			{Text: text(f.catalog, msgServiceLabel) + ": "},
			{Text: report.Service, Kind: core.ValueService},
			{Text: fmt.Sprintf(" · %s #%d", report.Instance, report.Index)},
		},
		{
			{Text: text(f.catalog, msgCommandLabel) + ": "},
			{Text: strings.Join(report.Command, " "), Kind: core.ValueCommand},
		},
		{{Text: fmt.Sprintf("%s: %d · %s", text(f.catalog, msgExitLabel), report.ExitCode, text(f.catalog, msgServicesRunning))}},
	}
}

// composeIndex returns the Compose --index value for the selected service. A
// single-instance service needs no index; a scaled service uses the chosen
// instance so a stopped first container cannot be mistaken for the target.
func composeIndex(selection selector.Selection) int {
	if len(selection.Instances) < 2 || selection.Chosen == nil {
		return -1
	}
	return selection.Chosen.Index
}

func commandArgv(args []string, cat *i18n.Catalog) ([]string, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return nil, core.Fail(core.Diagnostic{
			Category:    core.CategorySelectionRequired,
			Severity:    core.SeverityError,
			Message:     text(cat, msgCommandRequired),
			NextActions: []string{text(cat, msgCommandRequiredActionOne), text(cat, msgCommandRequiredActionTwo)},
		})
	}
	return append([]string{}, args...), nil
}

func parseIndex(raw string, cat *i18n.Catalog) (int, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return -1, nil
	}
	index, err := strconv.Atoi(value)
	if err != nil || index < 0 {
		return -1, core.Fail(core.Diagnostic{
			Category:    core.CategorySelectionRequired,
			Severity:    core.SeverityError,
			Message:     fmt.Sprintf(text(cat, msgInvalidIndex), raw),
			NextActions: []string{text(cat, msgInvalidIndexActionOne), text(cat, msgInvalidIndexActionTwo)},
		})
	}
	return index, nil
}

// execFailure is a boundary/start failure before the command ran.
func execFailure(err error, cat *i18n.Catalog) error {
	cause := err
	var dockerErr *core.Error
	if errors.As(err, &dockerErr) {
		return err
	}
	return core.FailCause(cause, core.Diagnostic{
		Category:    core.CategoryExecFailed,
		Severity:    core.SeverityError,
		Message:     text(cat, msgNotStarted),
		Detail:      detailOf(err),
		NextActions: []string{text(cat, msgNotStartedActionOne), text(cat, msgNotStartedActionTwo)},
	})
}

// remoteFailure explains a completed command with a non-zero status. dcraft's
// own exit stays 1 (operation failure); the remote code is carried in the
// diagnostic's machine-readable exit_code field so a tool exit 2 is never
// confused with dcraft's usage exit 2.
func remoteFailure(report Report, result stack.ExecResult, cat *i18n.Catalog) error {
	code := result.ExitCode
	message := fmt.Sprintf(text(cat, msgRemoteFailed), code)
	if looksLikeMissingCommand(result.Output) {
		message = fmt.Sprintf(text(cat, msgCommandMissing), report.Command[0])
	}
	if looksLikeNotRunning(result.Output) {
		message = fmt.Sprintf(text(cat, msgServiceStopped), report.Service)
	}
	diag := core.Diagnostic{
		Category:    core.CategoryExecFailed,
		Severity:    core.SeverityError,
		Message:     message,
		Detail:      truncate(result.Output, 800),
		NextActions: []string{text(cat, msgRemoteFailedActionOne), text(cat, msgRemoteFailedActionTwo)},
		ExitCode:    &code,
	}
	if looksLikeMissingCommand(result.Output) {
		diag.NextActions = []string{text(cat, msgCommandMissingActionOne), text(cat, msgCommandMissingActionTwo)}
	}
	if looksLikeNotRunning(result.Output) {
		diag.NextActions = []string{text(cat, msgServiceStoppedActionOne), text(cat, msgServiceStoppedActionTwo)}
	}
	return core.Fail(diag)
}

func looksLikeMissingCommand(output string) bool {
	lower := strings.ToLower(output)
	for _, needle := range []string{
		"executable file not found",
		"not found in $path",
		"no such file or directory",
		`exec: "`,
	} {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}

func looksLikeNotRunning(output string) bool {
	return strings.Contains(strings.ToLower(output), "is not running")
}

func detailOf(err error) string {
	var cmdErr *stack.CommandError
	if errors.As(err, &cmdErr) {
		return cmdErr.Output
	}
	return err.Error()
}

func truncate(text string, max int) string {
	text = strings.TrimSpace(text)
	if len(text) <= max {
		return text
	}
	return text[:max] + "…"
}
