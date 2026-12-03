package tui

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/features/environments"
	"github.com/rootmyself/dcraft/internal/features/status"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/stack"
	"github.com/rootmyself/dcraft/internal/ui/tui/termview"
	"github.com/rootmyself/dcraft/internal/ui/tui/visual"
)

// The golden matrix is the layout contract made reviewable: every main screen is
// rendered at every approved width×height and committed as text, once with the
// painted theme and once with the colorless one. The two sets differ only in
// escape sequences, which the snapshot deliberately strips: what is committed is
// the frame a reader sees, so a diff shows a layout change instead of an ANSI
// byte change. TestGoldenStructureDoesNotDependOnPaint asserts that stripping the
// color from the painted frame yields the colorless frame byte for byte.
//
// Regenerate with:
//   go test ./internal/ui/tui -run TestGolden -update
// or, from the repository root, `scripts/tui-golden.sh` (add -check to verify
// without writing). CI runs the -check form, so a stale snapshot fails the
// build instead of silently drifting.

var updateGolden = flag.Bool("update", false, "rewrite the TUI golden snapshots under internal/ui/tui/testdata/golden")

// goldenLocaleUpdate limits -update to one language, so the frozen Korean set
// is never rewritten by a copy change aimed at the English set.
var goldenLocaleUpdate = flag.String("golden-lang", "", "with -update, rewrite only this locale (ko or en)")

const goldenRegenCommand = "go test ./internal/ui/tui -run TestGolden -update"

// goldenSizes is the approved matrix: 40/80/120/200 columns × 18/30/50 rows.
var goldenSizes = [][2]int{
	{40, 18}, {40, 30}, {40, 50},
	{80, 18}, {80, 30}, {80, 50},
	{120, 18}, {120, 30}, {120, 50},
	{200, 18}, {200, 30}, {200, 50},
}

// goldenThemeSet is one committed snapshot set: the painted theme and the
// colorless theme resolved by the same pure function the TUI uses in production.
type goldenThemeSet struct {
	key   string
	theme visual.Theme
}

func goldenThemeSets() []goldenThemeSet {
	painted := visual.Resolve(visual.Inputs{
		ThemeSetting: "dark", Profile: visual.ProfileTrueColor,
		DarkBackground: true, UTF8: true,
	})
	return []goldenThemeSet{
		{key: "color", theme: painted},
		{key: "nocolor", theme: visual.Plain()},
	}
}

// goldenLanguage is one language of the committed matrix. catalog renders the
// model's own chrome; ready is threaded into the engine exactly as the
// application wiring threads i18n.EnglishReady, so the English set is produced
// without a test mutating the package global.
//
// The Korean fixtures carry their own frozen copy tables so the committed
// Korean snapshots stay byte-identical; the English entries resolve the shipped
// en.yaml keys, so a copy change appears in the English snapshots.
type goldenLanguage struct {
	name    string
	locale  i18n.Locale
	dir     string // subdirectory below testdata/golden; empty is Korean
	catalog *i18n.Catalog
	ready   bool
}

func goldenLanguages() []goldenLanguage {
	ko := i18n.MustNew()
	return []goldenLanguage{
		{name: "ko", locale: i18n.LocaleKO, catalog: ko},
		{name: "en", locale: i18n.LocaleEN, dir: "en", catalog: ko.For(i18n.LocaleEN), ready: true},
	}
}

// goldenKorean is the language every fixture reached by another test uses.
func goldenKorean() goldenLanguage { return goldenLanguages()[0] }

// localized picks the copy of the language being photographed.
func localized(lang goldenLanguage, ko, en string) string {
	if lang.locale == i18n.LocaleEN {
		return en
	}
	return ko
}

func localizedText(lang goldenLanguage, ko, en string) i18n.Text {
	return i18n.Raw(localized(lang, ko, en))
}

// goldenText is the shipped English message for a fixture whose Korean text is
// frozen. The English path resolves the catalog key, so the snapshot proves the
// shipped copy; the Korean path keeps the literal the older snapshots pinned.
func goldenText(lang goldenLanguage, ko, key string) i18n.Text {
	if lang.locale == i18n.LocaleEN {
		return i18n.Msg(i18n.MsgID(key))
	}
	return i18n.Raw(ko)
}

// goldenScreen is one entry of the matrix. Adding a screen is one entry here.
type goldenScreen struct {
	name  string
	build func(t *testing.T, lang goldenLanguage) *Model
}

func goldenScreens() []goldenScreen {
	return []goldenScreen{
		{name: "menu-status", build: goldenMenuStatus},
		{name: "service-selection", build: goldenServiceSelection},
		{name: "confirm-modal", build: goldenConfirmModal},
		{name: "progress", build: goldenProgress},
		{name: "progress-logs", build: goldenProgressLogs},
		{name: "wizard", build: goldenWizard},
		{name: "wizard-list", build: goldenWizardList},
		{name: "wizard-examples", build: goldenWizardExamples},
		{name: "environment-switch", build: goldenEnvironmentSwitch},
		{name: "failure", build: goldenFailure},
		{name: "empty-stack", build: goldenEmptyStack},
		{name: "logs", build: goldenLogs},
		{name: "live-hostile", build: goldenLiveHostileModel},
		{name: "detail", build: goldenDetailView},
		{name: "long-value", build: goldenLongValue},
	}
}

func goldenWizardExamples(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	feature := environments.New()
	payload, err := feature.Run(context.Background(), core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"wizard": "steps"},
	})
	if err != nil {
		t.Fatal(err)
	}
	desc := core.Descriptor{Name: "secrets", Title: goldenText(lang, "실행환경 별칭", "feature.environments.title"), Summary: goldenText(lang, "실행환경 별칭을 만듦.", "feature.environments.summary"), Usage: usage("dcraft environments"), Section: core.SectionConfig, Wizard: true}
	stub := &wizardStub{desc: desc, steps: payload.(core.WizardSpec)}
	m := newGoldenModel(t, lang, replaceFeature(goldenBaseFeatures(lang), "secrets", stub)...)
	if err := chooseFeatureNamed(t, m, "secrets"); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestGoldenMatrix(t *testing.T) {
	for _, lang := range goldenLanguages() {
		lang := lang
		if *updateGolden && *goldenLocaleUpdate != "" && *goldenLocaleUpdate != lang.name {
			continue
		}
		for _, screen := range goldenScreens() {
			screen := screen
			t.Run(lang.name+"/"+screen.name, func(t *testing.T) {
				for _, set := range goldenThemeSets() {
					set := set
					m := screen.build(t, lang)
					var b strings.Builder
					fmt.Fprintf(&b, "# dcraft TUI golden snapshot\n")
					fmt.Fprintf(&b, "# screen: %s\n", screen.name)
					fmt.Fprintf(&b, "# theme: %s\n", set.key)
					fmt.Fprintf(&b, "# regenerate: %s\n", goldenRegenCommand)
					for _, size := range goldenSizes {
						resize(t, m, size[0], size[1])
						m.theme = set.theme
						frame := m.View()
						assertGoldenFrame(t, frame, size[0], size[1])
						// The committed text is the frame a reader sees: the color
						// set is stripped so a snapshot diff shows layout, not ANSI
						// bytes. TestGoldenStructureDoesNotDependOnPaint proves the
						// two sets differ only in paint.
						visible := ansi.Strip(frame)
						fmt.Fprintf(&b, "\n=== %dx%d ===\n", size[0], size[1])
						b.WriteString(strings.Join(trimRightLines(strings.Split(visible, "\n")), "\n"))
						b.WriteString("\n")
					}
					path := filepath.Join("testdata", "golden", lang.dir, set.key, screen.name+".txt")
					compareGolden(t, path, b.String())
				}
			})
		}
	}
}

// TestGoldenStructureDoesNotDependOnPaint is the NO_COLOR proof: the same model
// state rendered with the painted theme and with the colorless theme must have
// identical visible text. If a renderer ever encodes structure through color or
// an attribute that changes layout, this fails before the snapshots do.
func TestGoldenStructureDoesNotDependOnPaint(t *testing.T) {
	painted := goldenThemeSets()[0].theme
	plain := visual.Plain()
	for _, lang := range goldenLanguages() {
		lang := lang
		for _, screen := range goldenScreens() {
			screen := screen
			t.Run(lang.name+"/"+screen.name, func(t *testing.T) {
				m := screen.build(t, lang)
				resize(t, m, 120, 30)
				m.theme = painted
				colored := m.View()
				m.theme = plain
				colorless := m.View()

				if !strings.Contains(colored, ";38;2;") {
					t.Fatalf("the painted frame carries no truecolor sequence; the color set would prove nothing")
				}
				if strings.Contains(colorless, "\x1b[") {
					t.Fatalf("the colorless frame carries an escape sequence:\n%q", colorless)
				}
				if got := ansi.Strip(colored); got != colorless {
					t.Fatalf("structure depends on paint:\n--- stripped color ---\n%s\n--- colorless ---\n%s", got, colorless)
				}
			})
		}
	}
}

// assertGoldenFrame checks the invariants every committed frame must hold. It is
// deliberately independent of the snapshot text: a wrong snapshot is still
// caught by compareGolden, but a frame that is the wrong size or that cut a
// Korean syllable in half fails here even when -update is rewriting the files.
func assertGoldenFrame(t *testing.T, frame string, width, height int) {
	t.Helper()
	if !utf8.ValidString(frame) {
		t.Fatalf("frame is not valid UTF-8:\n%q", frame)
	}
	lines := strings.Split(frame, "\n")
	if len(lines) != height {
		t.Fatalf("%dx%d: frame has %d rows:\n%s", width, height, len(lines), frame)
	}
	for i, line := range lines {
		if got := visual.Width(line); got > width {
			t.Fatalf("%dx%d: row %d is %d cells, over the frame: %q", width, height, i, got, line)
		}
	}
	if !strings.Contains(lines[0], "dcraft") {
		t.Fatalf("%dx%d: header row lost the stack identity: %q", width, height, lines[0])
	}
	if !strings.Contains(lines[height-1], "[") {
		t.Fatalf("%dx%d: footer row lost its keycaps: %q", width, height, lines[height-1])
	}
}

// TestEnglishGoldensCarryNoHangul is the English completion gate for the
// snapshot set: a Korean label left in an English frame is a missed catalog
// key, so the committed snapshots themselves are scanned. It also catches Jamo
// through unicode.Hangul, which covers syllables, Jamo and compatibility Jamo.
func TestEnglishGoldensCarryNoHangul(t *testing.T) {
	root := filepath.Join("testdata", "golden", "en")
	var files int
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".txt") {
			return nil
		}
		files++
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if line, text, ok := firstHangulLine(string(data)); ok {
			t.Errorf("%s:%d carries Hangul:\n\t%s", path, line, text)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk English snapshots: %v", err)
	}
	if files == 0 {
		t.Fatal("no English snapshots were scanned")
	}
}

// firstHangulLine reports the first line that contains a Hangul character.
func firstHangulLine(text string) (int, string, bool) {
	for i, line := range strings.Split(text, "\n") {
		if strings.ContainsFunc(line, func(r rune) bool { return unicode.Is(unicode.Hangul, r) }) {
			return i + 1, line, true
		}
	}
	return 0, "", false
}

func trimRightLines(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = strings.TrimRight(line, " ")
	}
	return out
}

func compareGolden(t *testing.T, path, got string) {
	t.Helper()
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create snapshot dir: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("write snapshot: %v", err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read snapshot %s: %v\nregenerate with: %s", path, err, goldenRegenCommand)
	}
	if string(want) == got {
		return
	}
	t.Fatalf("%s is stale.\n%s\nregenerate with: %s", path, firstDifference(string(want), got), goldenRegenCommand)
}

// firstDifference reports the first differing line so a failing snapshot names
// the regression instead of dumping two long files.
func firstDifference(want, got string) string {
	wantLines := strings.Split(want, "\n")
	gotLines := strings.Split(got, "\n")
	for i := 0; i < len(wantLines) && i < len(gotLines); i++ {
		if wantLines[i] != gotLines[i] {
			return fmt.Sprintf("first difference at line %d:\n  want: %q\n  got:  %q", i+1, wantLines[i], gotLines[i])
		}
	}
	return fmt.Sprintf("line count differs: want %d, got %d", len(wantLines), len(gotLines))
}

// --- fixtures -------------------------------------------------------------
//
// A fixture builds one deterministic model state. States that a command would
// normally reach (a running stage, a live stream) are set directly: the fixture
// exists to render the same screen the command path renders, without a
// goroutine or a wall clock deciding when the frame is photographed.

const (
	goldenProject = "acme-platform"
	goldenDir     = "/work/acme-platform"
)

func goldenTarget() core.TargetRequest {
	return core.TargetRequest{
		Path:        goldenDir,
		ProjectName: goldenProject,
		Environment: "staging",
		Files: []string{
			goldenDir + "/compose.yaml",
			goldenDir + "/compose.staging.yaml",
		},
		Profiles: []string{"observability"},
	}
}

func goldenFacts(lang goldenLanguage) visual.Facts {
	return visual.Facts{
		Project:     goldenProject,
		Environment: "staging",
		Docker:      "29.10.0",
		Compose:     "2.39.1",
		Local:       lang.catalog.Text(msgLocalEndpoint),
	}
}

// newGoldenModel builds a model with a fixed target and a fixed theme, runs the
// primary feature once, and seeds the header facts so the frame does not depend
// on what the stub preflight happened to report.
// goldenResolver is the production target resolver's shape: it reads and records
// the active alias, so the switch entry is drawn exactly as a real build draws
// it. A resolver without that capability would hide the row and the golden would
// pin a menu no user sees.
type goldenResolver struct{}

func (goldenResolver) Resolve(_ context.Context, req core.TargetRequest, _ string) (core.Target, []core.Diagnostic, error) {
	return core.Target{
		ProjectDir: "/project", Files: []string{"/project/compose.yaml"},
		EnvFiles: []string{}, Profiles: []string{}, Environment: req.Environment,
	}, nil, nil
}

func (goldenResolver) Environments(context.Context, core.TargetRequest, string) ([]core.Environment, []core.Diagnostic, error) {
	return nil, nil, nil
}

func (goldenResolver) ActiveEnvironment(context.Context, core.TargetRequest, string) (core.EnvironmentActive, error) {
	return core.EnvironmentActive{}, nil
}

func (goldenResolver) SetActiveEnvironment(context.Context, core.TargetRequest, string, string) error {
	return nil
}

func newGoldenModel(t *testing.T, lang goldenLanguage, features ...core.Feature) *Model {
	t.Helper()
	th := visual.Plain()
	reg := core.NewRegistry()
	for _, f := range features {
		if err := reg.Register(f); err != nil {
			t.Fatalf("register %s: %v", f.Descriptor().Name, err)
		}
	}
	engine := core.NewEngine(reg, goldenResolver{}, stubPreflight{}, stubState{}, stubClock{})
	engine.CWD = func() (string, error) { return goldenDir, nil }
	engine.NewOperationID = func() string { return "op_golden" }
	// The engine's own stage and plan titles resolve through the same catalog
	// the model draws, so an English snapshot cannot keep Korean stage names.
	engine.Catalog = lang.catalog
	// EnglishReady is injected, never read from the package global. The catalog
	// makes every chrome lookup English; the flag makes the engine agree with
	// the released wiring.
	engine.EnglishReady = lang.ready
	m := NewModel(context.Background(), Options{
		Engine: engine, Registry: reg, Target: goldenTarget(), Catalog: lang.catalog,
		// A 1ms tick keeps the command pump moving: the spinner command is part
		// of every run/plan batch, and a real interval would make the fixture
		// wait for the wall clock.
		Theme: &th, SpinnerInterval: time.Millisecond,
	})
	initModel(t, m)
	m.spinnerFrame = 0
	m.facts = goldenFacts(lang)
	return m
}

// goldenDescriptorSpec is one feature of the realistic 18-entry registry. The
// order below is the real registration order, so the sectioned menu and the
// sidebar window render exactly what a real build renders.
type goldenDescriptorSpec struct {
	name        string
	title       string
	summary     string
	section     core.Section
	readOnly    bool
	destructive bool
	// menu mirrors the entries the real feature declares, so the golden matrix
	// pins the two-entry environment feature and the host-script heading.
	menu []goldenMenu
}

// goldenMenu is a menu fixture with plain strings; the descriptor builder wraps
// each value as raw text because the golden pins the rendered words, not a key.
type goldenMenu struct {
	Kind    core.MenuKind
	Feature string
	Label   string
	Summary string
	Parent  string
	Order   int
}

var goldenRegistryOrderKO = []goldenDescriptorSpec{
	{name: "backup", title: "데이터 백업", summary: "볼륨과 폴더 백업.", section: core.SectionData},
	{name: "down", title: "스택 제거", summary: "컨테이너와 네트워크 제거.", section: core.SectionOperate, destructive: true},
	{name: "environments", title: "실행환경 별칭", summary: "이름 붙은 실행환경을 관리.", section: core.SectionConfig,
		menu: []goldenMenu{
			{Kind: core.MenuRun, Feature: "environments", Label: "실행환경 생성", Summary: "실행환경 별칭을 만들거나 제거."},
			{Kind: core.MenuSwitchEnvironment, Feature: "environments", Label: "실행환경 전환", Summary: "작업할 실행환경을 골라 대상 전환.", Order: 1},
		}},
	{name: "exec", title: "서비스 접속", summary: "실행 중인 서비스에 접속.", section: core.SectionInspect, readOnly: true},
	{name: "generate-git-hook", title: "Git 호스트 스크립트 생성", summary: "Git 훅 스크립트를 만듦.", section: core.SectionConfig,
		menu: []goldenMenu{{Kind: core.MenuRun, Feature: "generate-git-hook", Label: "Git", Summary: "저장소를 받아 오는 스크립트를 생성.", Parent: "hooks", Order: 1}}},
	{name: "hooks", title: "호스트 스크립트", summary: "호스트 스크립트 등록.", section: core.SectionConfig,
		menu: []goldenMenu{
			{Kind: core.MenuGroup, Feature: "hooks", Label: "호스트 스크립트", Summary: "up/update 전후에 실행할 스크립트."},
			{Kind: core.MenuRun, Feature: "hooks", Label: "커스텀", Summary: "이미 있는 스크립트를 경로로 등록.", Parent: "hooks"},
		}},
	{name: "install-compose", title: "Compose 설치", summary: "Compose 실행 파일 설치.", section: core.SectionConfig},
	{name: "logs", title: "로그 보기", summary: "서비스 로그 따라보기.", section: core.SectionInspect, readOnly: true},
	{name: "restart", title: "스택 재시작", summary: "스택을 다시 시작.", section: core.SectionOperate},
	{name: "restore", title: "데이터 복원", summary: "백업에서 데이터를 되돌림.", section: core.SectionData, destructive: true},
	{name: "rollback", title: "이전 버전 복원", summary: "마지막 정상 버전으로 되돌림.", section: core.SectionData, destructive: true},
	{name: "generate-s3-hook", title: "S3 호스트 스크립트 생성", summary: "S3 훅 스크립트를 만듦.", section: core.SectionConfig,
		menu: []goldenMenu{{Kind: core.MenuRun, Feature: "generate-s3-hook", Label: "S3", Summary: "S3에서 받아 오는 스크립트를 생성.", Parent: "hooks", Order: 2}}},
	{name: "secrets", title: "비밀값 연결", summary: "비밀값 참조 등록.", section: core.SectionConfig},
	{name: "status", title: "스택 상태", summary: "현재 스택과 서비스 상태를 보여 줌.", section: core.SectionInspect, readOnly: true},
	{name: "stop", title: "스택 중지", summary: "선택한 서비스나 스택 중지.", section: core.SectionOperate},
	{name: "up", title: "스택 시작", summary: "현재 폴더 스택 시작.", section: core.SectionOperate},
	{name: "update", title: "갱신", summary: "이미지를 갱신하고 변경 적용.", section: core.SectionOperate},
	{name: "init", title: "최초 구성", summary: "Compose 파일과 .env를 생성.", section: core.SectionConfig},
}

// goldenKeyMenu is one menu entry expressed as catalog keys. The English
// matrix resolves these against the shipped en.yaml, so the snapshot proves the
// copy a reader actually sees.
type goldenKeyMenu struct {
	Kind    core.MenuKind
	Feature string
	Label   i18n.MsgID
	Summary i18n.MsgID
	Parent  string
	Order   int
}

// goldenKeySpec is one feature of the English matrix, expressed as keys only.
type goldenKeySpec struct {
	name        string
	title       i18n.MsgID
	summary     i18n.MsgID
	section     core.Section
	readOnly    bool
	destructive bool
	menu        []goldenKeyMenu
}

// goldenRegistryKeysEN mirrors the Korean table's feature order and menu shape,
// but every title, summary and menu label is the shipped catalog key. A copy
// change in en.yaml therefore shows up as a golden diff instead of passing
// against hand-written fixture prose.
var goldenRegistryKeysEN = []goldenKeySpec{
	{name: "backup", title: "feature.backup.title", summary: "feature.backup.summary", section: core.SectionData},
	{name: "down", title: "feature.down.title", summary: "feature.down.summary", section: core.SectionOperate, destructive: true},
	{name: "environments", title: "feature.environments.title", summary: "feature.environments.summary", section: core.SectionConfig,
		menu: []goldenKeyMenu{
			{Kind: core.MenuGroup, Feature: "environments", Label: "feature.environments.menu.group.label", Summary: "feature.environments.menu.group.summary", Order: 1},
			{Kind: core.MenuRun, Feature: "environments", Label: "feature.environments.menu.run.label", Summary: "feature.environments.menu.run.summary", Parent: "environments"},
			{Kind: core.MenuSwitchEnvironment, Feature: "environments", Label: "feature.environments.menu.switch_environment.label", Summary: "feature.environments.menu.switch_environment.summary", Parent: "environments", Order: 1},
		}},
	{name: "exec", title: "feature.exec.title", summary: "feature.exec.summary", section: core.SectionInspect, readOnly: true},
	{name: "generate-git-hook", title: "feature.gitgen.title", summary: "feature.gitgen.summary", section: core.SectionConfig,
		menu: []goldenKeyMenu{{Kind: core.MenuRun, Feature: "generate-git-hook", Label: "feature.gitgen.menu.run.label", Summary: "feature.gitgen.menu.run.summary", Parent: "hooks", Order: 1}}},
	{name: "hooks", title: "feature.hooks.title", summary: "feature.hooks.summary", section: core.SectionConfig,
		menu: []goldenKeyMenu{
			{Kind: core.MenuGroup, Feature: "hooks", Label: "feature.hooks.menu.group.label", Summary: "feature.hooks.menu.group.summary"},
			{Kind: core.MenuRun, Feature: "hooks", Label: "feature.hooks.menu.run.label", Summary: "feature.hooks.menu.run.summary", Parent: "hooks"},
		}},
	{name: "install-compose", title: "feature.install_compose.title", summary: "feature.install_compose.summary", section: core.SectionConfig},
	{name: "logs", title: "feature.logs.title", summary: "feature.logs.summary", section: core.SectionInspect, readOnly: true},
	{name: "restart", title: "feature.restart.title", summary: "feature.restart.summary", section: core.SectionOperate},
	{name: "restore", title: "feature.restore.title", summary: "feature.restore.summary", section: core.SectionData, destructive: true},
	{name: "rollback", title: "feature.rollback.title", summary: "feature.rollback.summary", section: core.SectionData, destructive: true},
	{name: "generate-s3-hook", title: "feature.s3gen.title", summary: "feature.s3gen.summary", section: core.SectionConfig,
		menu: []goldenKeyMenu{{Kind: core.MenuRun, Feature: "generate-s3-hook", Label: "feature.s3gen.menu.run.label", Summary: "feature.s3gen.menu.run.summary", Parent: "hooks", Order: 2}}},
	{name: "secrets", title: "feature.secrets.title", summary: "feature.secrets.summary", section: core.SectionConfig},
	{name: "status", title: "feature.status.title", summary: "feature.status.summary", section: core.SectionInspect, readOnly: true},
	{name: "stop", title: "feature.stop.title", summary: "feature.stop.summary", section: core.SectionOperate},
	{name: "up", title: "feature.up.title", summary: "feature.up.summary", section: core.SectionOperate},
	{name: "update", title: "feature.update.title", summary: "feature.update.summary", section: core.SectionOperate},
	{name: "init", title: "feature.init.title", summary: "feature.init.summary", section: core.SectionConfig},
}

// goldenRegistryOrderEN resolves the key table in the given catalog.
func goldenRegistryOrderEN(catalog *i18n.Catalog) []goldenDescriptorSpec {
	out := make([]goldenDescriptorSpec, 0, len(goldenRegistryKeysEN))
	for _, key := range goldenRegistryKeysEN {
		spec := goldenDescriptorSpec{
			name:        key.name,
			title:       catalog.Text(key.title),
			summary:     catalog.Text(key.summary),
			section:     key.section,
			readOnly:    key.readOnly,
			destructive: key.destructive,
		}
		for _, entry := range key.menu {
			spec.menu = append(spec.menu, goldenMenu{
				Kind:    entry.Kind,
				Feature: entry.Feature,
				Label:   catalog.Text(entry.Label),
				Summary: catalog.Text(entry.Summary),
				Parent:  entry.Parent,
				Order:   entry.Order,
			})
		}
		out = append(out, spec)
	}
	return out
}

func goldenRegistryOrder(lang goldenLanguage) []goldenDescriptorSpec {
	if lang.locale == i18n.LocaleEN {
		return goldenRegistryOrderEN(lang.catalog)
	}
	return goldenRegistryOrderKO
}

func goldenDescriptor(spec goldenDescriptorSpec, primary bool) core.Descriptor {
	menu := make([]core.MenuEntry, len(spec.menu))
	for i, entry := range spec.menu {
		menu[i] = core.MenuEntry{
			Kind: entry.Kind, Feature: entry.Feature,
			Label: i18n.Raw(entry.Label), Summary: i18n.Raw(entry.Summary),
			Parent: entry.Parent, Order: entry.Order,
		}
	}
	return core.Descriptor{
		Name: spec.name, Title: i18n.Raw(spec.title), Summary: i18n.Raw(spec.summary),
		Usage:    core.Usage{Segments: []core.UsageSegment{{Literal: "dcraft " + spec.name}}},
		Section:  spec.section,
		ReadOnly: spec.readOnly, Destructive: spec.destructive, Primary: primary,
		Menu: menu,
	}
}

// goldenBaseFeatures is the full 18-feature registry with stub bodies.
func goldenBaseFeatures(lang goldenLanguage) []core.Feature {
	order := goldenRegistryOrder(lang)
	out := make([]core.Feature, 0, len(order))
	for _, spec := range order {
		d := goldenDescriptor(spec, spec.name == "status")
		out = append(out, &stubFeature{desc: d, body: localized(lang, spec.title+" 결과", spec.title+" result")})
	}
	return out
}

// replaceFeature swaps one entry by name, keeping the registry order (and so the
// menu order) intact.
func replaceFeature(list []core.Feature, name string, f core.Feature) []core.Feature {
	out := append([]core.Feature{}, list...)
	for i, existing := range out {
		if existing.Descriptor().Name == name {
			out[i] = f
			return out
		}
	}
	return append(out, f)
}

func featureNamed(t *testing.T, list []core.Feature, name string) core.Feature {
	t.Helper()
	for _, f := range list {
		if f.Descriptor().Name == name {
			return f
		}
	}
	t.Fatalf("feature %q is not registered", name)
	return nil
}

func goldenDescriptorSpecFor(lang goldenLanguage, name string) goldenDescriptorSpec {
	for _, spec := range goldenRegistryOrder(lang) {
		if spec.name == name {
			return spec
		}
	}
	return goldenDescriptorSpec{name: name}
}

func goldenStatusDescriptor(lang goldenLanguage) core.Descriptor {
	return goldenDescriptor(goldenDescriptorSpecFor(lang, "status"), true)
}

// goldenServiceDescriptor keeps the service-capture fixture's Korean title
// exactly as another test built it, and gives the English matrix the same
// feature's English label.
func goldenServiceDescriptor(lang goldenLanguage, name string) core.Descriptor {
	d := serviceDescriptor(name)
	if lang.locale == i18n.LocaleEN {
		spec := goldenDescriptorSpecFor(lang, name)
		d.Title = i18n.Raw(spec.title)
		d.Summary = i18n.Raw(spec.summary)
	}
	return d
}

// goldenSnapshot is a representative stack: a healthy service, an unhealthy one,
// a locally built image, a published port, a stopped service and a service that
// exists only in another environment.
func goldenSnapshot() stack.Snapshot {
	services := []stack.Service{
		{Name: "api", Configured: true, State: stack.StateRunning, Health: stack.HealthHealthy,
			Image: "ghcr.io/acme/platform-api:2026.11.20", Instances: []stack.Instance{{Name: "acme-platform-api-1", State: "running", Health: stack.HealthHealthy}},
			Connections: []stack.Connection{{Source: stack.SourceRuntime, HostIP: "0.0.0.0", PublishedPort: 8080, TargetPort: 8080, Protocol: "tcp"}}},
		{Name: "worker", Configured: true, State: stack.StateRunning, Health: stack.HealthUnhealthy,
			Image: "ghcr.io/acme/platform-worker:2026.11.20", Instances: []stack.Instance{{Name: "acme-platform-worker-1", State: "running", Health: stack.HealthUnhealthy}}},
		{Name: "web", Configured: true, State: stack.StateRunning, Health: stack.HealthStarting,
			Image: "nginx:1.27-alpine", Instances: []stack.Instance{{Name: "acme-platform-web-1", State: "running", Health: stack.HealthStarting}},
			Connections: []stack.Connection{{Source: stack.SourceRuntime, HostIP: "127.0.0.1", PublishedPort: 3000, TargetPort: 80, Protocol: "tcp"}}},
		{Name: "scheduler", Configured: true, State: stack.StateRestarting, Health: stack.HealthNone,
			Image: "ghcr.io/acme/platform-scheduler:2026.11.20", Instances: []stack.Instance{{Name: "acme-platform-scheduler-1", State: "restarting"}}},
		{Name: "db", Configured: true, State: stack.StateRunning, Health: stack.HealthHealthy,
			Image: "postgres:17", Instances: []stack.Instance{{Name: "acme-platform-db-1", State: "running", Health: stack.HealthHealthy}},
			Connections: []stack.Connection{{Source: stack.SourceConfig, HostIP: "0.0.0.0", PublishedPort: 5432, TargetPort: 5432, Protocol: "tcp"}}},
		{Name: "cache", Configured: true, State: stack.StateExited, Health: stack.HealthNone,
			Image: "redis:7-alpine", Instances: []stack.Instance{{Name: "acme-platform-cache-1", State: "exited", ExitCode: 1}}},
		{Name: "migrate", Configured: true, State: stack.StateNotCreated, Health: stack.HealthNone,
			Image: "ghcr.io/acme/platform-api:2026.11.20", Build: true},
		{Name: "legacy", Configured: false, State: stack.StateRunning, Health: stack.HealthNone,
			Image: "ghcr.io/acme/legacy:1.0", Instances: []stack.Instance{{Name: "other-legacy-1", State: "running"}}},
	}
	summary := stack.Summary{Services: len(services)}
	for _, svc := range services {
		summary.Instances += len(svc.Instances)
		switch svc.State {
		case stack.StateRunning:
			summary.Running++
		case stack.StateExited:
			summary.Stopped++
		case stack.StateNotCreated:
			summary.NotCreated++
		}
		switch svc.Health {
		case stack.HealthHealthy:
			summary.Healthy++
		case stack.HealthUnhealthy:
			summary.Unhealthy++
		case stack.HealthStarting:
			summary.Unverified++
		}
	}
	return stack.Snapshot{
		Backend: "compose", ProjectName: goldenProject, ProjectDir: goldenDir,
		Environment: "staging", Services: services, Summary: summary,
	}
}

func goldenStatusResult(snap stack.Snapshot, lang goldenLanguage) core.Result {
	return core.Result{
		SchemaVersion: core.SchemaVersion,
		Locale:        string(lang.locale),
		Action:        "status",
		Outcome:       core.OutcomeSuccess,
		Target: core.Target{
			ProjectDir:  goldenDir,
			Files:       []string{goldenDir + "/compose.yaml", goldenDir + "/compose.staging.yaml"},
			Profiles:    []string{"observability"},
			Environment: "staging",
		},
		FinishedAt: time.Date(2026, 11, 20, 9, 14, 5, 0, time.UTC),
		Data:       status.Payload{Stack: snap},
	}
}

func goldenStatusFeature(snap stack.Snapshot, lang goldenLanguage) *documentOnlyFeature {
	return &documentOnlyFeature{
		desc: goldenStatusDescriptor(lang),
		doc:  status.New(nil).Document(goldenStatusResult(snap, lang)),
	}
}

// goldenMenuStatus is the opening screen: the last status result plus the
// sectioned navigation.
func goldenMenuStatus(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	features := replaceFeature(goldenBaseFeatures(lang), "status", goldenStatusFeature(goldenSnapshot(), lang))
	return newGoldenModel(t, lang, features...)
}

func goldenEnvironmentSwitch(t *testing.T, lang goldenLanguage) *Model {
	m := goldenMenuStatus(t, lang)
	m.phase = phaseSelectingEnvironment
	m.envScreen = envScreenSwitch
	m.envs = []core.Environment{{Name: "staging"}, {Name: "production"}}
	m.envSelected = 1
	return m
}

// goldenServiceSelection pins a scope table with more rows than any approved
// window can show, one checked service and the cursor on another.
func goldenServiceSelection(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	catalog := &catalogStatus{
		stubFeature: &stubFeature{desc: goldenStatusDescriptor(lang), body: localized(lang, "상태 결과", "Status result")},
		services:    goldenServiceCatalog(25),
	}
	stop := &serviceCaptureFeature{desc: goldenServiceDescriptor(lang, "stop"), body: localized(lang, "중지 결과", "Stop result")}
	features := replaceFeature(goldenBaseFeatures(lang), "status", catalog)
	features = replaceFeature(features, "stop", stop)
	m := newGoldenModel(t, lang, features...)
	if err := chooseFeatureNamed(t, m, "stop"); err != nil {
		t.Fatal(err)
	}
	// whole -> svc-01 -> check it -> svc-02: one checked row and a cursor on a
	// different row, so both markers are visible in the snapshot.
	pressDown(m)
	pressSpace(m)
	pressDown(m)
	resize(t, m, 120, 30)
	return m
}

// chooseFeatureNamed is chooseFeature without the fatal-on-wrong-phase check:
// fixtures call it before they know the target size.
func chooseFeatureNamed(t *testing.T, m *Model, name string) error {
	t.Helper()
	index := m.menuIndexForFeature(name)
	if index < 0 {
		return fmt.Errorf("feature %q is not in the menu", name)
	}
	m.selected = index
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	*m = *(nm.(*Model))
	feed(t, m, execute(t, cmd))
	return nil
}

func goldenServiceCatalog(n int) []core.ServiceStatus {
	states := []string{"running", "exited", "restarting", "created"}
	healths := []string{"healthy", "none", "unhealthy", "starting"}
	out := make([]core.ServiceStatus, 0, n)
	for i := 0; i < n; i++ {
		state := states[i%len(states)]
		health := healths[i%len(healths)]
		instances := 1
		if state == "exited" || state == "created" {
			instances = 0
		}
		svc := core.ServiceStatus{
			Name:       fmt.Sprintf("svc-%02d", i+1),
			State:      state,
			Health:     health,
			Instances:  instances,
			Configured: i < n-1,
			Image:      fmt.Sprintf("ghcr.io/acme/platform-svc-%02d:2026.11.20", i+1),
		}
		if i%3 == 0 {
			svc.Ports = fmt.Sprintf("%d→8080", 9000+i)
		}
		out = append(out, svc)
	}
	return out
}

// goldenApprovalPlanner is a plan-then-approve feature: it shows the generic
// confirmation panel with a plan body and one independent approval.
type goldenApprovalPlanner struct {
	*stubFeature
	lang goldenLanguage
}

func (f *goldenApprovalPlanner) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	return core.Plan{Text: i18n.Raw(strings.Join([]string{
		goldenPlanLine(f.lang, "출처: https://github.com/docker/compose/releases",
			"feature.install_compose.plan.source", "https://github.com/docker/compose/releases"),
		goldenPlanLine(f.lang, "버전: v2.39.1",
			"feature.install_compose.plan.version", "v2.39.1"),
		goldenPlanLine(f.lang, "대상 경로: /Users/me/.docker/cli-plugins/docker-compose",
			"feature.install_compose.plan.target", "/Users/me/.docker/cli-plugins/docker-compose"),
		goldenPlanLine(f.lang, "무결성: sha256 확인 후 원자적으로 교체.",
			"feature.install_compose.plan.integrity", f.lang.catalog.Text("feature.install_compose.note.integrity_sha256")),
	}, "\n"))}, nil
}

// goldenPlanLine resolves a plan line from the shipped catalog in English. The
// Korean fixture keeps its frozen literal so the Korean snapshots stay
// byte-identical while the English set proves the catalog.
func goldenPlanLine(lang goldenLanguage, korean, key, value string) string {
	if lang.locale == i18n.LocaleEN {
		return lang.catalog.Text(i18n.MsgID(key)) + ": " + value
	}
	return korean
}

func goldenConfirmModal(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	spec := goldenDescriptorSpec{
		name: "install-compose", title: localized(lang, "Compose 설치", "Install Compose"),
		summary: localized(lang, "dcraft가 Docker Compose 실행 파일 설치.", "Install the Docker Compose binary with dcraft."),
		section: core.SectionConfig,
	}
	if lang.locale == i18n.LocaleEN {
		spec = goldenDescriptorSpecFor(lang, "install-compose")
	}
	d := goldenDescriptor(spec, false)
	d.Requires = core.Requirements{core.RequirementDockerCLI}
	d.Approval = core.ApprovalInstall
	planner := &goldenApprovalPlanner{stubFeature: &stubFeature{desc: d, body: localized(lang, "설치 결과", "Install result")}, lang: lang}
	features := replaceFeature(goldenBaseFeatures(lang), "install-compose", planner)
	m := newGoldenModel(t, lang, features...)
	if err := chooseFeatureNamed(t, m, "install-compose"); err != nil {
		t.Fatal(err)
	}
	if m.phase != phaseConfirm {
		t.Fatalf("phase = %v, want the confirmation panel", m.phase)
	}
	resize(t, m, 120, 30)
	return m
}

// goldenProgress is a mutating run in flight: the target, environment and hook
// stages are done, and the execute stage is running. The rows are fed through
// the model's own stage observer, so the timeline is built exactly as it is
// during a real run.
func goldenProgress(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	up := featureNamed(t, goldenBaseFeatures(lang), "up")
	d := up.Descriptor()
	d.Hooks = core.HookUpUpdate
	d.RecordsHistory = true
	up = &stubFeature{desc: d, body: localized(lang, "시작 결과", "Start result")}
	features := replaceFeature(goldenBaseFeatures(lang), "up", up)
	m := newGoldenModel(t, lang, features...)
	m.active = up
	m.phase = phaseLoading
	// The primary feature already ran during construction; its stages belong to
	// a different operation and must not appear in this timeline.
	m.stages = nil
	plan := core.PlannedStages(up, lang.catalog)
	if len(plan) < 5 {
		t.Fatalf("planned stages = %d, want the full run sequence", len(plan))
	}
	m.setPlan(plan)
	for i := 0; i < 4; i++ {
		m.observeStage(core.Stage{Name: plan[i].Name, Title: plan[i].Title, Status: core.StageSucceeded})
	}
	running := core.Stage{Name: plan[4].Name, Title: plan[4].Title, Status: core.StageStarted}
	m.observeStage(running)
	m.currentStage = &running
	return m
}

// goldenProgressLogs is the split running screen: the stage timeline keeps its
// third and the compose progress lines fill the rest in a tail viewport.
func goldenProgressLogs(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	m := goldenProgress(t, lang)
	lines := []string{
		"web-1  | Pulling nginx:alpine",
		"web-1  | 9a0f2d3c4b5a Pulling fs layer",
		"web-1  | 9a0f2d3c4b5a Downloading 12.4MB",
		"web-1  | 9a0f2d3c4b5a Extracting 1.2MB",
		"web-1  | 9a0f2d3c4b5a Pull complete",
		"api-1  | Building 42.1s (5/7)",
		"api-1  | 7c1b0e2d4f3a CACHED",
		"api-1  | exporting to image",
		"api-1  | naming to docker.io/library/acme-api",
		"cache-1 | Container cache-1  Creating",
		"cache-1 | Container cache-1  Created",
		"web-1  | Container web-1  Creating",
		"web-1  | Container web-1  Created",
		"api-1  | Container api-1  Creating",
		"api-1  | Container api-1  Created",
		"cache-1 | Container cache-1  Starting",
		"web-1  | Container web-1  Starting",
		"api-1  | Container api-1  Starting",
		"cache-1 | Container cache-1  Started",
		"web-1  | Container web-1  Started",
		"api-1  | Container api-1  Started",
	}
	view := termview.NewPipe(120, len(lines)+1)
	for _, line := range lines {
		_, _ = fmt.Fprintln(view, line)
	}
	ch := make(chan struct{}, 1)
	m.progress = &progressState{writer: &liveWriter{view: view, notify: ch}, view: view}
	m.progressCh = ch
	m.progressFollow = true
	return m
}

// goldenWizard is the first question of the guided flow: a choice step rendered
// as selectable cards.
func goldenWizard(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	desc := core.Descriptor{
		Name: "secrets", Title: goldenText(lang, "비밀값 연결", "feature.secrets.title"), Summary: goldenText(lang, "비밀값 참조 등록.", "feature.secrets.summary"),
		Usage: usage("dcraft secrets"), Section: core.SectionConfig, Wizard: true,
	}
	stub := &wizardStub{desc: desc, steps: goldenWizardSpec(lang), preview: goldenWizardPreviewText(lang)}
	features := replaceFeature(goldenBaseFeatures(lang), "secrets", stub)
	m := newGoldenModel(t, lang, features...)
	if err := chooseFeatureNamed(t, m, "secrets"); err != nil {
		t.Fatal(err)
	}
	if m.phase != phaseWizardStep {
		t.Fatalf("phase = %v, want the first wizard step", m.phase)
	}
	resize(t, m, 120, 30)
	return m
}

func goldenWizardList(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	m := goldenWizard(t, lang)
	m.wizardSpec = core.WizardSpec{Title: localizedText(lang, "설정", "Settings"), Steps: []core.WizardStep{{
		Name: "volume", Title: localizedText(lang, "볼륨", "Volumes"), Prompt: localizedText(lang, "볼륨 입력", "Enter a volume"), AllowCustom: true, List: true, Optional: true,
		CustomHint: localizedText(lang, "한 줄에 하나", "One per line"),
	}}}
	m.wizardStep = 0
	m.initWizardStep()
	feed(t, m, []tea.Msg{
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("cache:/data:ro,Z")},
		tea.KeyMsg{Type: tea.KeyEnter},
	})
	return m
}

func goldenWizardSpec(lang goldenLanguage) core.WizardSpec {
	return core.WizardSpec{
		Title: goldenText(lang, "비밀값 연결 설정", "feature.secrets.wizard.title"),
		Steps: []core.WizardStep{
			{
				Name: "service", Title: goldenText(lang, "서비스 선택", "feature.secrets.wizard.service.title"), Prompt: goldenText(lang, "비밀값을 연결할 서비스 선택.", "feature.secrets.wizard.service.prompt"),
				Options: []core.WizardOption{
					{Value: "api", Label: text("api · platform-api")},
					{Value: "worker", Label: text("worker · platform-worker")},
					{Value: "web", Label: text("web · nginx")},
				},
			},
			{
				Name: "delivery", Title: goldenText(lang, "전달 방식", "feature.secrets.wizard.delivery.title"), Prompt: goldenText(lang, "실행 시점에 값을 어떻게 전달 확인", "feature.secrets.wizard.delivery.prompt"), Default: "environment",
				Options: []core.WizardOption{
					{Value: "environment", Label: goldenText(lang, "환경변수", "feature.secrets.wizard.delivery.environment")},
					{Value: "file", Label: goldenText(lang, "파일", "feature.secrets.wizard.delivery.file")},
				},
			},
			{Name: "ref", Title: goldenText(lang, "원본 참조", "feature.secrets.wizard.ref.title"), Prompt: goldenText(lang, "원본 참조 입력.", "feature.secrets.wizard.ref.prompt"), AllowCustom: true, CustomHint: goldenText(lang, "환경변수 이름 또는 파일 경로", "feature.secrets.wizard.ref.hint")},
		},
	}
}

func goldenWizardPreviewText(lang goldenLanguage) string {
	return strings.Join([]string{
		localized(lang, "저장할 비밀값 설정", "Secret settings to save"),
		localized(lang, "서비스: api", "Service: api"),
		localized(lang, "전달: 환경변수 (실행 시점)", "Delivery: environment variable (runtime)"),
		localized(lang, "효과: dcraft up 시 컨테이너 환경변수로 전달.", "Effect: passed as a container environment variable on dcraft up."),
	}, "\n")
}

// goldenFailure is a failed run: the shared Korean failure text, its diagnostics
// and the stage timeline, including the stages that never ran.
func goldenFailure(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	d := goldenDescriptor(goldenDescriptorSpec{
		name: "up", title: localized(lang, "스택 시작", "Start stack"), summary: localized(lang, "현재 폴더 스택 시작.", "Start the stack in the current folder."),
		section: core.SectionOperate,
	}, false)
	if lang.locale == i18n.LocaleEN {
		d = goldenDescriptor(goldenDescriptorSpecFor(lang, "up"), false)
	}
	d.Hooks = core.HookUpUpdate
	d.RecordsHistory = true
	failing := &stubFeature{desc: d, outcome: core.OutcomeFailure}
	features := replaceFeature(goldenBaseFeatures(lang), "up", failing)
	m := newGoldenModel(t, lang, features...)

	// The run sequence the engine planned, with the execute stage failed and
	// the rows after it never reached.
	plan := core.PlannedStages(failing, lang.catalog)
	m.setPlan(core.PlannedStages(failing, lang.catalog))
	m.active = failing
	// The primary feature already ran during construction; its stages belong to
	// a different operation.
	m.stages = nil
	// A failed run reports the stages it reached. The engine sends a terminal
	// snapshot per stage, so the result carries the observed rows, not the
	// untouched plan.
	observed := make([]core.Stage, 0, 5)
	for i := 0; i < 4; i++ {
		st := core.Stage{Name: plan[i].Name, Title: plan[i].Title, Status: core.StageSucceeded}
		m.observeStage(st)
		observed = append(observed, st)
	}
	failed := core.Stage{Name: plan[4].Name, Title: plan[4].Title, Status: core.StageFailed}
	m.observeStage(failed)
	observed = append(observed, failed)
	m.result = &core.Result{
		SchemaVersion: core.SchemaVersion,
		OperationID:   "op_golden_failure",
		Action:        "up",
		Outcome:       core.OutcomeFailure,
		Target: core.Target{
			ProjectDir:  goldenDir,
			Environment: "staging",
			Files:       []string{goldenDir + "/compose.yaml", goldenDir + "/compose.staging.yaml"},
		},
		Stages: observed,
		Diagnostics: []core.Diagnostic{{
			Category: core.CategoryLifecycleFailed, Severity: core.SeverityError,
			Message: localized(lang, "스택을 시작 실패.", "Stack start failed."),
			Detail:  "Container acme-platform-api-1 exited with code 1",
			NextActions: []string{
				localized(lang, "dcraft logs -s api로 서비스 로그 확인.", "Check the service logs with dcraft logs -s api."),
				localized(lang, "Docker Desktop이 실행 중인지 확인한 뒤 다시 시도.", "Make sure Docker Desktop is running, then try again."),
			},
		}},
	}
	m.phase = phaseReady
	return m
}

// goldenEmptyStack is a stack with no services: an explained empty state, not a
// blank panel and not a failure.
func goldenEmptyStack(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	snap := stack.Snapshot{
		Backend: "compose", ProjectName: goldenProject, ProjectDir: goldenDir,
		Environment: "staging", Summary: stack.Summary{},
	}
	features := replaceFeature(goldenBaseFeatures(lang), "status", goldenStatusFeature(snap, lang))
	// mark .env so the empty-stack key-values show a resolved environment
	return newGoldenModel(t, lang, features...)
}

// goldenLiveHostileModel draws a live log whose lines carry the control
// characters a hostile child can print: a carriage-return rewrite, tabs, a
// cursor move, an OSC title and a 400-cell line. The snapshot proves the sidebar
// column survives them, because every row is drawn at one fixed width.
//
// It carries no colour SGR on purpose: a colourless snapshot must not contain an
// escape sequence, and the child's own paint is not the theme's. Survival of a
// colour SGR is asserted on the live screen.
func goldenLiveHostileModel(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	features := goldenBaseFeatures(lang)
	m := newGoldenModel(t, lang, features...)
	logs := featureNamed(t, features, "logs")
	lines := []string{
		"api-1  | \x1b[2A\x1b[K100%\r90%\tdone\x1b]0;title\x07",
		"api-1  | " + strings.Repeat("x", 400),
		"api-1  | error connection refused",
	}
	m.active = logs
	m.phase = phaseLoading
	m.req = core.Request{Feature: "logs", Target: goldenTarget()}
	view := termview.NewPipe(120, len(lines)+1)
	for _, line := range lines {
		_, _ = fmt.Fprintln(view, line)
	}
	ch := make(chan struct{}, 1)
	m.live = &liveState{mode: core.LiveStream, streams: []*liveStream{{name: "api", view: view, writer: &liveWriter{view: view, notify: ch}}}}
	m.liveCh = ch
	m.liveFollow = true
	return m
}

// goldenLogs is a live log screen with more output than the window can show, so
// the pinned header, the scrolling band and the position row are all visible.
func goldenLogs(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	features := goldenBaseFeatures(lang)
	m := newGoldenModel(t, lang, features...)
	logs := featureNamed(t, features, "logs")
	lines := make([]string, 0, 60)
	for i := 0; i < 60; i++ {
		lines = append(lines, fmt.Sprintf(
			"api-1  | 2026-11-20T09:14:%02d.%03dZ INFO  request completed method=GET path=/v1/health status=200 duration=%dms",
			i%60, i*7%1000, 3+i%11))
	}
	m.active = logs
	m.phase = phaseLoading
	m.req = core.Request{Feature: "logs", Target: goldenTarget()}
	view := termview.NewPipe(120, 20)
	for _, line := range lines {
		_, _ = fmt.Fprintln(view, line)
	}
	ch := make(chan struct{}, 1)
	m.live = &liveState{mode: core.LiveStream, streams: []*liveStream{{name: "api", view: view, writer: &liveWriter{view: view, notify: ch}}}}
	m.liveCh = ch
	m.liveFollow = true
	return m
}

// goldenDetailView is the full-value screen: the status table's cut cells shown
// whole with a hanging indent. It reuses the menu fixture and opens the view the
// `d` key opens, so the snapshot photographs the screen a reader reaches.
func goldenDetailView(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	m := goldenMenuStatus(t, lang)
	if !m.hasDetail() {
		t.Fatal("the fixture result has nothing cut; the detail view would be empty")
	}
	m.openDetail()
	return m
}

// goldenLongValue is a long prose value at a narrow width: the callout wraps
// across rows instead of being cut, which is the pair to the table's explicit
// ellipsis. The template is the status feature's own callout text, repeated so
// it cannot fit one row at any approved width.
func goldenLongValue(t *testing.T, lang goldenLanguage) *Model {
	t.Helper()
	long := localized(lang,
		"Compose 파일의 services 항목과 .env 값을 확인한 뒤 같은 작업을 다시 실행. ",
		"Check the Compose services and .env values, then run the same operation again. ")
	doc := core.Document{
		Title: localized(lang, "긴 값", "Long value"),
		Blocks: []core.Block{
			{Kind: core.BlockParagraph, Text: strings.TrimSpace(strings.Repeat(long, 6))},
			{Kind: core.BlockCallout, Callout: core.CalloutInfo, Text: strings.TrimSpace(strings.Repeat(long, 3))},
		},
	}
	d := descriptor("status", true)
	if lang.locale == i18n.LocaleEN {
		spec := goldenDescriptorSpecFor(lang, "status")
		d.Title = i18n.Raw(spec.title)
		d.Summary = i18n.Raw(spec.summary)
	}
	f := &documentOnlyFeature{desc: d, doc: doc}
	return newGoldenModel(t, lang, f)
}
