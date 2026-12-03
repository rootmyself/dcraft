package core_test

import (
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// A descriptor may name its text with a catalog key. Registration resolves the
// key so a typo is a startup failure that names the feature and the key, not a
// screen that later prints the key itself.
func TestRegistryAcceptsCatalogKeys(t *testing.T) {
	d := validDescriptor("status")
	d.Title = i18n.Msg("nav.section.inspect")
	d.Summary = i18n.Msg("feature.status.title")
	d.Usage = usage("dcraft status")
	if err := register(t, core.NewRegistry(), d); err != nil {
		t.Fatalf("Register: %v", err)
	}
}

// A raw value is the second accepted shape: data that is never translated. It
// carries no catalog key, so validation has nothing to resolve.
func TestRegistryAcceptsRawText(t *testing.T) {
	d := validDescriptor("status")
	d.Title = i18n.Raw("raw title")
	d.Summary = i18n.Raw("raw summary")
	d.Usage = usage("dcraft status")
	if err := register(t, core.NewRegistry(), d); err != nil {
		t.Fatalf("Register: %v", err)
	}
}

// The failure names the feature and the missing key, because a key typo is a
// programmer error and the message is the only clue at startup.
func TestRegistryRejectsAnUnresolvableKeyAndNamesIt(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*core.Descriptor)
		want   string
	}{
		{"title", func(d *core.Descriptor) { d.Title = i18n.Msg("no.such.title") }, "no.such.title"},
		{"summary", func(d *core.Descriptor) { d.Summary = i18n.Msg("no.such.summary") }, "no.such.summary"},
		{"usage arg", func(d *core.Descriptor) {
			d.Usage = core.Usage{Segments: []core.UsageSegment{
				{Literal: "dcraft status [--path <", Arg: "no.such.arg"}, {Literal: ">]"},
			}}
		}, "no.such.arg"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := validDescriptor("status")
			tc.mutate(&d)
			err := register(t, core.NewRegistry(), d)
			if err == nil {
				t.Fatal("descriptor with an unresolvable key was accepted")
			}
			for _, want := range []string{"status", tc.want} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("error %q does not name %q", err, want)
				}
			}
		})
	}
}

// An empty text is still a registration error: a feature with no title cannot be
// drawn, and "resolvable" must not become a way to register nothing.
func TestRegistryRejectsEmptyText(t *testing.T) {
	for _, mut := range []func(*core.Descriptor){
		func(d *core.Descriptor) { d.Title = i18n.Text{} },
		func(d *core.Descriptor) { d.Title = i18n.Msg("") },
		func(d *core.Descriptor) { d.Summary = i18n.Raw("   ") },
		func(d *core.Descriptor) { d.Usage = core.Usage{} },
		func(d *core.Descriptor) {
			d.Usage = core.Usage{Segments: []core.UsageSegment{{Literal: "   "}}}
		},
	} {
		d := validDescriptor("status")
		mut(&d)
		if err := register(t, core.NewRegistry(), d); err == nil {
			t.Fatalf("descriptor with empty text accepted: %+v", d)
		}
	}
}

// A flag usage is user-facing text on the same terms as the title.
func TestRegistryRejectsAnUnresolvableFlagUsage(t *testing.T) {
	d := validDescriptor("status")
	d.Flags = []core.Flag{{
		Name: "tail", Kind: core.FlagString, Usage: i18n.Msg("no.such.flag"),
	}}
	err := register(t, core.NewRegistry(), d)
	if err == nil || !strings.Contains(err.Error(), "no.such.flag") {
		t.Fatalf("error = %v", err)
	}
}

// A menu entry's label and summary are validated the same way, so a typo in a
// hand-written entry fails at startup instead of drawing a key in the sidebar.
func TestRegistryRejectsAnUnresolvableMenuEntryText(t *testing.T) {
	d := validDescriptor("status")
	d.Menu = []core.MenuEntry{{
		Kind: core.MenuRun, Feature: "status",
		Label: i18n.Msg("no.such.label"), Summary: i18n.Msg("nav.section.inspect"),
	}}
	err := register(t, core.NewRegistry(), d)
	if err == nil || !strings.Contains(err.Error(), "no.such.label") {
		t.Fatalf("error = %v", err)
	}
}

// The implicit menu entry copies the descriptor's title and summary, so it is
// valid whenever the descriptor is: the fallback must not invent new text.
func TestImplicitMenuEntryReusesValidatedText(t *testing.T) {
	d := validDescriptor("status")
	d.Title = i18n.Msg("feature.status.title")
	d.Summary = i18n.Msg("nav.section.inspect")
	if err := register(t, core.NewRegistry(), d); err != nil {
		t.Fatalf("Register: %v", err)
	}
}
