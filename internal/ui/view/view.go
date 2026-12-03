package view

import (
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Message IDs owned by the shared render helpers. A caller resolves them
// through the catalog of the result it is showing, so a finished run keeps the
// language it was produced in; the helpers never read a package-level catalog.
const (
	msgDiagnosticProblem = i18n.MsgID("ui.view.diagnostic.problem")
	msgDiagnosticWarning = i18n.MsgID("ui.view.diagnostic.warning")
	msgDiagnosticInfo    = i18n.MsgID("ui.view.diagnostic.info")
	msgDiagnosticLine    = i18n.MsgID("ui.view.diagnostic.line")
	msgNextActions       = i18n.MsgID("ui.view.diagnostic.next_actions")
	msgFailureTitle      = i18n.MsgID("ui.view.failure.title")
	msgCanceledTitle     = i18n.MsgID("ui.view.canceled.title")
	msgOutcomeLine       = i18n.MsgID("ui.view.outcome.line")
	msgUnknownAction     = i18n.MsgID("ui.view.unknown_action")
	msgTarget            = i18n.MsgID("ui.view.target")
	msgOperationID       = i18n.MsgID("ui.view.operation_id")
	msgStages            = i18n.MsgID("ui.view.stages")
	msgSuccess           = i18n.MsgID("ui.view.success")
	msgDefaultAction     = i18n.MsgID("ui.view.default_action")
	msgStageSucceeded    = i18n.MsgID("ui.view.stage.done")
	msgStageFailed       = i18n.MsgID("ui.view.stage.failed")
	msgStageCanceled     = i18n.MsgID("ui.view.stage.canceled")
	msgStageStarted      = i18n.MsgID("ui.view.stage.running")
	msgStageSkipped      = i18n.MsgID("ui.view.stage.skipped")
)

func text(c *i18n.Catalog, id i18n.MsgID, args ...any) string {
	return i18n.Msg(id, args...).String(c)
}

// Diagnostics renders diagnostics for humans in the catalog's language.
// Errors are problems; warnings are guidance that still allows success. Detail
// is raw tool output.
func Diagnostics(diags []core.Diagnostic, c *i18n.Catalog) string {
	var b strings.Builder
	for _, d := range diags {
		label := text(c, msgDiagnosticProblem)
		if d.Severity == core.SeverityWarning {
			label = text(c, msgDiagnosticWarning)
		} else if d.Severity == core.SeverityInfo {
			label = text(c, msgDiagnosticInfo)
		}
		core.WriteSection(&b, text(c, msgDiagnosticLine, label, d.Message))
		if strings.TrimSpace(d.Detail) != "" {
			for _, line := range strings.Split(strings.TrimSpace(d.Detail), "\n") {
				fmt.Fprintf(&b, "  %s\n", line)
			}
		}
		if len(d.NextActions) > 0 {
			core.WriteSection(&b, text(c, msgNextActions))
			for i, action := range d.NextActions {
				fmt.Fprintf(&b, "  %d. %s\n", i+1, action)
			}
		}
	}
	return core.NormalizeSections(b.String())
}

// Warnings returns only non-blocking diagnostics.
func Warnings(diags []core.Diagnostic) []core.Diagnostic {
	var out []core.Diagnostic
	for _, d := range diags {
		if d.Severity != core.SeverityError {
			out = append(out, d)
		}
	}
	return out
}

// Failure renders a failed or canceled result: outcome, target, diagnostics,
// completed and failed stages. It never claims partial work succeeded.
func Failure(res core.Result, c *i18n.Catalog) string {
	var b strings.Builder
	b.WriteString(FailureText(res, c))
	if stages := StageList(res.Stages, c); stages != "" {
		b.WriteString("\n\n")
		b.WriteString(text(c, msgStages))
		b.WriteString("\n")
		b.WriteString(stages)
	}
	return strings.TrimRight(b.String(), "\n")
}

// FailureText is Failure without the stage list. The CLI appends StageList; the
// TUI appends its own stage timeline, so both render the identical Korean
// outcome, target, operation ID and diagnostics while the stage rows use each
// interface's own glyphs and can show the stages that never ran.
func FailureText(res core.Result, c *i18n.Catalog) string {
	var b strings.Builder
	title := text(c, msgFailureTitle)
	switch res.Outcome {
	case core.OutcomeCanceled:
		title = text(c, msgCanceledTitle)
	}
	action := res.Action
	if action == "" {
		action = text(c, msgUnknownAction)
	}
	fmt.Fprintf(&b, "%s\n", text(c, msgOutcomeLine, title, action))
	if res.Target.ProjectDir != "" {
		fmt.Fprintf(&b, "%s\n", text(c, msgTarget, res.Target.ProjectDir))
	}
	if res.SchemaVersion > 0 && res.OperationID != "" {
		fmt.Fprintf(&b, "%s\n", text(c, msgOperationID, res.OperationID))
	}
	if len(res.Diagnostics) > 0 {
		b.WriteString("\n")
		b.WriteString(Diagnostics(res.Diagnostics, c))
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// SuccessFallback is used when a feature does not implement core.Presenter.
func SuccessFallback(res core.Result, c *i18n.Catalog) string {
	action := res.Action
	if action == "" {
		action = text(c, msgDefaultAction)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", text(c, msgSuccess, action))
	if res.Target.ProjectDir != "" {
		fmt.Fprintf(&b, "%s\n", text(c, msgTarget, res.Target.ProjectDir))
	}
	return strings.TrimRight(b.String(), "\n")
}

// StageList renders ordered stages with the catalog's status words.
func StageList(stages []core.Stage, c *i18n.Catalog) string {
	var b strings.Builder
	for _, st := range stages {
		title := st.Title
		if title == "" {
			title = st.Name
		}
		fmt.Fprintf(&b, "  %s %s (%s)\n", stageSymbol(st.Status), title, StageStatusLabel(st.Status, c))
	}
	return strings.TrimRight(b.String(), "\n")
}

// StageStatusLabel is the status word for one stage. It is exported so the TUI
// can render a stage with its own glyph set without duplicating the wording;
// StageList keeps using it.
func StageStatusLabel(status core.StageStatus, c *i18n.Catalog) string {
	switch status {
	case core.StageSucceeded:
		return text(c, msgStageSucceeded)
	case core.StageFailed:
		return text(c, msgStageFailed)
	case core.StageCanceled:
		return text(c, msgStageCanceled)
	case core.StageStarted:
		return text(c, msgStageStarted)
	default:
		return text(c, msgStageSkipped)
	}
}

func stageSymbol(status core.StageStatus) string {
	switch status {
	case core.StageSucceeded:
		return "✓"
	case core.StageFailed:
		return "✕"
	case core.StageCanceled:
		return "■"
	case core.StageStarted:
		return "·"
	default:
		return "-"
	}
}
