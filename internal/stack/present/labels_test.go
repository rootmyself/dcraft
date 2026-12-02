package present

import (
	"testing"

	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/stack"
)

func catalog(t testing.TB) *i18n.Catalog {
	t.Helper()
	cat, err := i18n.New()
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return cat
}

// The one mapping resolves through the catalog the caller passes, so the status
// table, the lifecycle table and the service scope table cannot drift and all
// follow the reader's language.
func TestStateLabelsResolveThroughTheCatalog(t *testing.T) {
	want := map[stack.ServiceState]string{
		stack.StateRunning:     "실행 중",
		stack.StateExited:      "중지됨",
		stack.StatePaused:      "일시정지됨",
		stack.StateRestarting:  "재시작 중",
		stack.StateCreated:     "생성됨",
		stack.StateNotCreated:  "컨테이너 없음",
		stack.ServiceState(""): "상태 알 수 없음",
	}
	cat := catalog(t)
	for state, label := range want {
		if got := StateLabel(state, cat); got != label {
			t.Fatalf("%q label = %q, want %q", state, got, label)
		}
	}
}

// An unknown machine value is shown as-is: inventing a word for a state this
// build does not know would hide the fact.
func TestUnknownStateShowsTheMachineValue(t *testing.T) {
	if got := StateLabel(stack.ServiceState("hibernating"), catalog(t)); got != "hibernating" {
		t.Fatalf("unknown state = %q", got)
	}
}

func TestHealthLabelsResolveThroughTheCatalog(t *testing.T) {
	want := map[stack.Health]string{
		stack.HealthHealthy:   "정상",
		stack.HealthUnhealthy: "비정상",
		stack.HealthStarting:  "확인 중",
		stack.HealthNone:      "없음",
		stack.Health(""):      "없음",
	}
	cat := catalog(t)
	for health, label := range want {
		if got := HealthLabel(health, cat); got != label {
			t.Fatalf("%q label = %q, want %q", health, got, label)
		}
	}
}

func TestUnknownHealthShowsTheMachineValue(t *testing.T) {
	if got := HealthLabel(stack.Health("probing"), catalog(t)); got != "probing" {
		t.Fatalf("unknown health = %q", got)
	}
}

// The label follows the active language, which is why the catalog is an argument
// rather than a package variable.
func TestLabelsFollowTheActiveLanguage(t *testing.T) {
	cat := catalog(t)
	cat.SetLocale(i18n.LocaleEN)
	if got := StateLabel(stack.StateRunning, cat); got != "running" {
		t.Fatalf("English state = %q", got)
	}
	if got := HealthLabel(stack.HealthHealthy, cat); got != "healthy" {
		t.Fatalf("English health = %q", got)
	}
}

// The raw-value wrappers exist for the TUI, which publishes states as strings.
// They must agree with the typed functions on every state and health.
func TestRawValueWrappersAgreeWithTheTypedMapping(t *testing.T) {
	cat := catalog(t)
	for _, state := range []stack.ServiceState{
		stack.StateRunning, stack.StateExited, stack.StatePaused,
		stack.StateRestarting, stack.StateCreated, stack.StateNotCreated, "",
	} {
		if got, want := StateLabelValue(string(state), cat), StateLabel(state, cat); got != want {
			t.Fatalf("StateLabelValue(%q) = %q, typed = %q", state, got, want)
		}
		if got, want := StateBadgeValue(string(state)), StateBadge(state); got != want {
			t.Fatalf("StateBadgeValue(%q) = %q, typed = %q", state, got, want)
		}
		if got, want := StateEmphasisValue(string(state)), StateEmphasis(state); got != want {
			t.Fatalf("StateEmphasisValue(%q) = %q, typed = %q", state, got, want)
		}
	}
	for _, health := range []stack.Health{
		stack.HealthNone, stack.HealthHealthy, stack.HealthStarting, stack.HealthUnhealthy, "",
	} {
		if got, want := HealthLabelValue(string(health), cat), HealthLabel(health, cat); got != want {
			t.Fatalf("HealthLabelValue(%q) = %q, typed = %q", health, got, want)
		}
		if got, want := HealthBadgeValue(string(health)), HealthBadge(health); got != want {
			t.Fatalf("HealthBadgeValue(%q) = %q, typed = %q", health, got, want)
		}
	}
}
