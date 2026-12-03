package initconfig

import (
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
)

// Present renders the saved-file summary. The exact content was already shown
// in the CLI plan or the TUI wizard preview, so this screen repeats the effects
// and the next command rather than a second full file dump.
func Present(res core.Result, width int) string {
	return strings.Join(textLines(presentLines(res)), "\n") + "\n"
}

// Document implements core.ViewPresenter: the saved path, the validated command
// and the next command are declared kinds. The CLI keeps the same text.
func Document(res core.Result) core.Document {
	return core.Document{Blocks: []core.Block{{Kind: core.BlockValueLines, Lines: documentLines(res)}}}
}

// documentLines is the saved-file screen in the interactive surface's terms.
// The saved file, its path and the validated state are the report. Starting it
// is the next screen's decision, so the success document does not repeat a
// command or name the menu entry; the CLI keeps both.
func documentLines(res core.Result) []core.ValueLine {
	lines := presentLines(res)
	for i, line := range lines {
		if len(line) == 0 || line[0].Text != text(msgPreviewNext)+": " {
			continue
		}
		return lines[:i]
	}
	return lines
}

func presentLines(res core.Result) []core.ValueLine {
	report, ok := payloadReport(res.Data)
	if !ok {
		return []core.ValueLine{
			{{Text: text(msgSaved)}},
			{{Text: text(msgPreviewNext) + ": "}, {Text: text(msgNextCommand), Kind: core.ValueCommand}},
		}
	}
	lines := []core.ValueLine{
		{{Text: text(msgSaved)}},
		{{Text: text(msgSavedPath) + ": "}, {Text: report.Path, Kind: core.ValuePath}},
		{{Text: text(msgSavedService) + ": "}, {Text: report.Service, Kind: core.ValueService}},
	}
	if report.Mode == string(ModeDockerfile) {
		lines[len(lines)-1] = append(lines[len(lines)-1], core.TextRun{Text: text(msgModeBuildNote)})
	} else {
		lines[len(lines)-1] = append(lines[len(lines)-1], core.TextRun{Text: text(msgModeImageNote)})
	}
	if report.ProjectName != "" {
		lines = append(lines, core.ValueLine{
			{Text: text(msgProjectNameLabel)},
			{Text: report.ProjectName, Kind: core.ValueProject},
		})
	}
	if report.Validation.Command != "" {
		lines = append(lines, core.ValueLine{
			{Text: text(msgSavedCheck) + ": "},
			{Text: report.Validation.Command, Kind: core.ValueCommand},
			{Text: text(msgVerifyPassed)},
		})
	}
	if report.Overwritten {
		lines = append(lines, core.ValueLine{{Text: text(msgSavedChanged) + ": " + text(msgSavedReplace)}})
	} else {
		lines = append(lines, core.ValueLine{{Text: text(msgSavedChanged) + ": " + text(msgSavedNew)}})
	}
	for _, notice := range report.Notices {
		lines = append(lines, core.ValueLine{{Text: "- " + notice}})
	}
	lines = append(lines, nil, core.ValueLine{
		{Text: text(msgPreviewNext) + ": "},
		{Text: report.NextCommand, Kind: core.ValueCommand},
	})
	if report.NextCommand == text(msgNextCommand) {
		lines = append(lines, core.ValueLine{{Text: text(msgPreviewInDir)}})
	}
	lines = append(lines, core.ValueLine{{Text: text(msgNoRun)}}, core.ValueLine{{Text: text(msgSavedNoOther)}})
	return lines
}

func textLines(lines []core.ValueLine) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = line.Text()
	}
	return out
}

func payloadReport(data any) (Report, bool) {
	switch value := data.(type) {
	case Payload:
		return value.Init, true
	case *Payload:
		if value != nil {
			return value.Init, true
		}
	case Report:
		return value, true
	case *Report:
		if value != nil {
			return *value, true
		}
	}
	return Report{}, false
}

// CanceledDiagnostic states the save window honestly even though the atomic
// saver leaves either the previous file or the complete new content.
func CanceledDiagnostic() core.Diagnostic {
	return core.Diagnostic{
		Category:    core.CategoryCanceled,
		Severity:    core.SeverityWarning,
		Message:     text(msgCanceled),
		NextActions: []string{text(msgCanceledAct), text(msgExistingConfigAction)},
	}
}
