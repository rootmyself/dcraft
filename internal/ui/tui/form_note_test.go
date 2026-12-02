package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// noteFormFeature declares a read-only note plus one choice, the shape the
// language screen uses. The feature owns the fields; the TUI only draws them.
type noteFormFeature struct {
	desc   core.Descriptor
	fields []core.InputField
	got    map[string]string
}

func (f *noteFormFeature) Descriptor() core.Descriptor { return f.desc }

func (f *noteFormFeature) Inputs(ctx context.Context, in core.Invocation) ([]core.InputField, error) {
	return f.fields, nil
}

func (f *noteFormFeature) WithInputs(req core.Request, values map[string]string) (core.Request, error) {
	f.got = values
	return req, nil
}

func (f *noteFormFeature) Run(ctx context.Context, in core.Invocation) (any, error) {
	return "payload", nil
}

func (f *noteFormFeature) Present(res core.Result, width int) string { return "같은 결과" }

func TestFormRendersANoteAndStartsOnTheDeclaredOption(t *testing.T) {
	note := &noteFormFeature{
		desc: descriptor("panel", false),
		fields: []core.InputField{
			{Key: "effective", Label: i18n.Raw("현재"), Kind: core.InputNote, Value: "ko"},
			{
				Key: "choice", Label: i18n.Raw("고를 값"), Kind: core.InputChoice,
				Options: []core.InputOption{
					{Value: "auto", Label: i18n.Raw("auto")},
					{Value: "ko", Label: i18n.Raw("ko")},
				},
				Default: "ko", Required: true,
			},
		},
	}
	status := &stubFeature{desc: descriptor("status", true), body: "상태"}
	m := newTestModel(t, status, note)
	initModel(t, m)
	resize(t, m, 100, 30)
	if err := chooseFeatureNamed(t, m, "panel"); err != nil {
		t.Fatal(err)
	}
	if m.phase != phaseForm {
		t.Fatalf("phase = %v, want the form", m.phase)
	}
	if m.form.focus != 1 {
		t.Fatalf("focus = %d, want the collectable field after the note", m.form.focus)
	}
	view := ansi.Strip(m.View())
	for _, want := range []string{"현재", "ko", "고를 값"} {
		if !strings.Contains(view, want) {
			t.Fatalf("form missing %q:\n%s", want, view)
		}
	}
	// The default is the row the feature declared, not the first row: saving
	// without moving re-stores the current value.
	pressKey(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if got := note.got["choice"]; got != "ko" {
		t.Fatalf("choice = %q, want the declared default ko", got)
	}
	if _, ok := note.got["effective"]; ok {
		t.Fatal("a note contributed a value the reader cannot edit")
	}
}
