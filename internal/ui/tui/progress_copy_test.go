package tui

import (
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// The running/completed heading names the feature through its descriptor. The
// descriptor is built once, so its title is a key; the screen resolves that key
// every frame. A language switch while the progress screen is open must show on
// the next frame, not only after the run is started again.
func TestCompletionLineResolvesTheDescriptorTitleEveryFrame(t *testing.T) {
	catalog := i18n.MustNew()
	feature := &stubFeature{desc: core.Descriptor{
		Name:  "status",
		Title: i18n.Msg("feature.status.title"),
	}}
	m := &Model{catalog: catalog, active: feature}

	if got, want := m.completionLine(), "서비스 상태 완료 · enter 계속"; got != want {
		t.Fatalf("completion line = %q, want %q", got, want)
	}

	catalog.SetLocale(i18n.LocaleEN)
	got := m.completionLine()
	if !strings.Contains(got, "Stack status") {
		t.Fatalf("completion line did not follow the switch: %q", got)
	}
	if strings.Contains(got, "서비스 상태") {
		t.Fatalf("completion line kept the old title after the switch: %q", got)
	}
}
