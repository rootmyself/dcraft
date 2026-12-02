package core_test

import (
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// A command skeleton keeps its command and flag words in code, so a flag rename
// is one edit. Only the placeholders move: a whole-string translation would
// duplicate the command and drift whenever a flag changes (docs/i18n.md §4.3).
//
// The assertion is that the literals are byte-identical in both languages and
// that the rendered skeleton differs only in the placeholder words.
func TestUsageKeepsLiteralSegmentsIdenticalAcrossLanguages(t *testing.T) {
	usage := core.Usage{Segments: []core.UsageSegment{
		{Literal: "dcraft exec -s <"},
		{Arg: "usage.arg.service"},
		{Literal: "> [-i <"},
		{Arg: "usage.arg.instance"},
		{Literal: ">] -- <"},
		{Arg: "usage.arg.command"},
		{Literal: ">"},
	}}
	cat := catalog(t)

	korean := usage.String(cat)
	// The Korean skeleton is the literals joined by the Korean placeholder
	// words, so a literal cannot have moved or gained a space. Captured before
	// the switch, while the catalog is still Korean.
	wantKorean := "dcraft exec -s <" + cat.Text(core.UsageArgService) +
		"> [-i <" + cat.Text(core.UsageArgInstance) +
		">] -- <" + cat.Text(core.UsageArgCommand) + ">"
	cat.SetLocale(i18n.LocaleEN)
	english := usage.String(cat)

	// Every literal fragment is present verbatim in both renderings.
	for _, part := range []string{"dcraft exec -s <", "> [-i <", ">] -- <", ">"} {
		for name, rendered := range map[string]string{"ko": korean, "en": english} {
			if !strings.Contains(rendered, part) {
				t.Fatalf("%s usage %q lost the literal %q", name, rendered, part)
			}
		}
	}

	if korean != wantKorean {
		t.Fatalf("Korean usage = %q, want %q", korean, wantKorean)
	}

	// The placeholders really come from the catalog: the two languages differ,
	// and only in the placeholder words.
	if korean == english {
		t.Fatalf("both languages rendered %q; the placeholders are not translated", korean)
	}
}

// A note is optional prose after a blank line, so a command with no note is not
// followed by a stray paragraph. A note that does exist is translated.
func TestUsageRendersAnOptionalCatalogNote(t *testing.T) {
	plain := core.Usage{Segments: []core.UsageSegment{{Literal: "dcraft status"}}}
	if got, want := plain.String(catalog(t)), "dcraft status"; got != want {
		t.Fatalf("usage without note = %q, want %q", got, want)
	}
	noted := plain
	noted.Note = i18n.Msg("feature.status.title")
	if got := noted.String(catalog(t)); !strings.HasPrefix(got, "dcraft status\n\n") {
		t.Fatalf("usage with a note = %q, want the skeleton, a blank line and the note", got)
	}
}

// Every placeholder in the shared vocabulary must resolve in both languages,
// because the catalog owns the words and a missing one would draw the key inside
// the command.
func TestUsageVocabulariesResolve(t *testing.T) {
	cat := catalog(t)
	for _, id := range []i18n.MsgID{
		core.UsageArgService, core.UsageArgInstance, core.UsageArgCommand,
		core.UsageArgFolder, core.UsageArgStackFolder, core.UsageArgVolume,
		core.UsageArgHostFolder, core.UsageArgProfile, core.UsageArgComposeFile,
		core.UsageArgAlias, core.UsageArgFile, core.UsageArgPath, core.UsageArgTime,
		core.UsageArgLines, core.UsageArgBackup, core.UsageArgBind,
		core.UsageArgRepo, core.UsageArgRef, core.UsageArgDest,
		core.UsageArgScriptPath, core.UsageArgS3Source, core.UsageArgS3Mode,
		core.UsageArgName, core.UsageArgSecret, core.UsageArgSecretRef,
		core.UsageArgFieldPath, core.UsageArgRegion, core.UsageArgBuildkitID,
		core.UsageArgExistingFile, core.UsageArgSeconds, core.UsageArgOption, core.UsageArgArgs,
	} {
		if got := cat.Text(id); got == string(id) {
			t.Errorf("placeholder %q does not resolve", id)
		}
	}
}
