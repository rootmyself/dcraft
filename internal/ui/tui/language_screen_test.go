package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/features/language"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// languageTestStore is the one write path's store. It records what the engine
// persisted, so the TUI test can prove the screen did not write it directly.
type languageTestStore struct {
	stored string
	path   string
	writes int
}

func (s *languageTestStore) StoredLanguage() (string, error) { return s.stored, nil }

func (s *languageTestStore) StoreLanguage(value string) error {
	s.stored = value
	s.writes++
	return nil
}

func (s *languageTestStore) LanguageConfigPath() string { return s.path }

// countingState records history writes. A settings save must leave it empty.
type countingState struct {
	stubState
	appended int
}

func (s *countingState) AppendOperation(target core.Target, rec core.OperationRecord) error {
	s.appended++
	return nil
}

// newLanguageScreenModel wires the real language feature to a real engine with
// a store and a catalog, so the model test exercises the same path the release
// binary uses. English readiness is injected, never a process global.
func newLanguageScreenModel(t *testing.T, englishReady bool) (*Model, *core.Engine, *languageTestStore, *countingState) {
	t.Helper()
	cat := i18n.MustNew()
	store := &languageTestStore{stored: "ko", path: "/state/config.yaml"}
	state := &countingState{}
	reg := core.NewRegistry()
	engine := core.NewEngine(reg, stubResolver{}, stubPreflight{}, state, stubClock{})
	engine.CWD = func() (string, error) { return "/cwd", nil }
	engine.NewOperationID = func() string { return "op_language" }
	engine.Catalog = cat
	engine.LanguageStore = store
	engine.EnglishReady = englishReady
	engine.LanguageResolver = func(stored string) (i18n.Locale, i18n.Source) {
		switch stored {
		case "ko":
			return i18n.LocaleKO, i18n.SourceConfig
		case "en":
			return i18n.LocaleEN, i18n.SourceConfig
		default:
			return cat.Active(), i18n.SourceDefault
		}
	}
	status := &stubFeature{desc: descriptor("status", true), body: "상태 본문"}
	reg.MustRegister(status)
	reg.MustRegister(language.New(engine))
	m := NewModel(context.Background(), Options{Engine: engine, Registry: reg, Catalog: cat})
	m.theme = *plainTheme()
	initModel(t, m)
	resize(t, m, 120, 40)
	return m, engine, store, state
}

func openLanguageScreen(t *testing.T, m *Model) {
	t.Helper()
	if err := chooseFeatureNamed(t, m, "language"); err != nil {
		t.Fatal(err)
	}
	if m.phase != phaseForm {
		t.Fatalf("phase = %v, want the language form", m.phase)
	}
}

// submitLanguageSave picks the named value and confirms the last field.
func submitLanguageSave(t *testing.T, m *Model, value string) tea.Cmd {
	t.Helper()
	if m.form == nil {
		t.Fatal("no language form")
	}
	choice := m.form.fields[m.form.focus]
	index := -1
	for i, option := range choice.Options {
		if option.Value == value {
			index = i
		}
	}
	if index < 0 {
		t.Fatalf("value %q is not offered", value)
	}
	m.form.choices[choice.Key] = index
	return pressKey(t, m, tea.KeyMsg{Type: tea.KeyEnter})
}

// The settings section carries the language entry, and selecting it opens the
// screen the feature describes: current value, source and the offered values.
func TestSettingsMenuOpensTheLanguageScreen(t *testing.T) {
	m, _, _, _ := newLanguageScreenModel(t, false)
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "언어") {
		t.Fatalf("sidebar has no language entry:\n%s", view)
	}
	openLanguageScreen(t, m)
	view = ansi.Strip(m.View())
	for _, want := range []string{"적용", "ko", "근거", "ko (한국어)", "auto (시스템 로케일)", "언어 선택"} {
		if !strings.Contains(view, want) {
			t.Fatalf("language screen missing %q:\n%s", want, view)
		}
	}
	// English is not offered before it is ready, so a reader cannot choose a
	// language that would resolve back to Korean.
	for _, field := range m.form.fields {
		for _, option := range field.Options {
			if option.Value == string(i18n.LocaleEN) {
				t.Fatalf("form offered English while it is not ready: %+v", field)
			}
		}
	}
}

// Saving en changes the labels, the section heading, the summary hint and the
// footer without recreating the model, and the cursor stays on the same entry.
func TestSavingLanguageSwitchesTheScreenImmediately(t *testing.T) {
	m, engine, store, _ := newLanguageScreenModel(t, true)
	openLanguageScreen(t, m)
	selected := m.selected
	m.body.Top = 2

	cmds := submitLanguageSave(t, m, "en")
	feed(t, m, execute(t, cmds))

	if got := engine.Catalog.Active(); got != i18n.LocaleEN {
		t.Fatalf("catalog = %q, want en", got)
	}
	if store.stored != "en" || store.writes != 1 {
		t.Fatalf("store = %q (%d writes), want one en write", store.stored, store.writes)
	}
	if m.selected != selected {
		t.Fatalf("selection moved from %d to %d", selected, m.selected)
	}
	if m.body.Top != 2 {
		t.Fatalf("scroll moved from 2 to %d", m.body.Top)
	}
	view := ansi.Strip(m.View())
	for _, want := range []string{"Language", "Settings", "Show and change the"} {
		if !strings.Contains(view, want) {
			t.Fatalf("switched frame missing %q:\n%s", want, view)
		}
	}
	// The hint the feature declares is English on the next opening too.
	openLanguageScreen(t, m)
	view = ansi.Strip(m.View())
	for _, want := range []string{"Choose language", "auto (system locale)", "ko (Korean)", "en (English)", "Choose the language to store"} {
		if !strings.Contains(view, want) {
			t.Fatalf("English form missing %q:\n%s", want, view)
		}
	}
}

// A report already produced keeps the language it recorded. The save ran in
// Korean even though it swapped the catalog to English, so its body stays
// Korean while the rest of the frame is English.
func TestFinishedReportKeepsTheLanguageItRecorded(t *testing.T) {
	m, engine, _, _ := newLanguageScreenModel(t, true)
	openLanguageScreen(t, m)
	feed(t, m, execute(t, submitLanguageSave(t, m, "en")))

	if engine.Catalog.Active() != i18n.LocaleEN {
		t.Fatalf("catalog = %q, want en", engine.Catalog.Active())
	}
	if m.result == nil || m.result.Locale != string(i18n.LocaleKO) {
		t.Fatalf("result locale = %+v, want the ko the run started in", m.result)
	}
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "언어 설정") {
		t.Fatalf("finished Korean report was retranslated:\n%s", view)
	}
	if strings.Contains(view, "Effective:") {
		t.Fatalf("finished report rendered in the new language:\n%s", view)
	}
}

// A language save is a settings write, not a stack change: the form submits
// straight to the run, asks for no approval and records no history.
func TestLanguageSaveNeedsNoApprovalAndRecordsNoHistory(t *testing.T) {
	m, _, _, state := newLanguageScreenModel(t, true)
	openLanguageScreen(t, m)
	cmd := submitLanguageSave(t, m, "ko")

	if m.phase == phaseConfirm {
		t.Fatal("saving opened an approval screen")
	}
	if m.pendingApproval != "" || len(m.pendingApprovals) != 0 {
		t.Fatalf("saving asked for approval: %q %v", m.pendingApproval, m.pendingApprovals)
	}
	feed(t, m, execute(t, cmd))
	if state.appended != 0 {
		t.Fatalf("saving recorded %d history entries", state.appended)
	}
	if m.result == nil || m.result.Outcome != core.OutcomeSuccess {
		t.Fatalf("result = %+v", m.result)
	}
	for _, stage := range m.result.Stages {
		if stage.Name == core.StageNameHistory {
			t.Fatal("result contains a history stage")
		}
	}
}
