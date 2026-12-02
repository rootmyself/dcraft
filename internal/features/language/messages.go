package language

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Descriptor text is owned by the catalog. The Korean values are the same text
// docs/copy-tone.md asks of every product string: a fragment, not a sentence.
var (
	msgTitle   = i18n.Msg("feature.language.title")
	msgSummary = i18n.Msg("feature.language.summary")
	msgUsage   = core.Usage{
		Segments: []core.UsageSegment{{Literal: "dcraft language [--set <auto|ko|en>]"}},
		Note:     i18n.Msg("feature.language.usage.note"),
	}
	msgFlagSet = i18n.Msg("feature.language.flag.set.usage")

	msgPresentTitle     = i18n.Msg("feature.language.present.title")
	msgPresentEffective = i18n.Msg("feature.language.present.effective")
	msgPresentStored    = i18n.Msg("feature.language.present.stored")
	msgPresentConfig    = i18n.Msg("feature.language.present.config")
	msgPresentNotStored = i18n.Msg("feature.language.present.not_stored")

	msgInvalid       = i18n.Msg("feature.language.diagnostic.set_invalid")
	msgNotReady      = i18n.Msg("feature.language.diagnostic.set_not_ready")
	msgFailed        = i18n.Msg("feature.language.diagnostic.set_failed")
	msgUnavailable   = i18n.Msg("feature.language.diagnostic.unavailable")
	msgMissingChoice = i18n.Msg("feature.language.diagnostic.set_missing")
	msgReportAction  = i18n.Msg("feature.language.next_action.report")

	msgInputEffective    = i18n.Msg("feature.language.input.effective")
	msgInputSource       = i18n.Msg("feature.language.input.source")
	msgInputLanguage     = i18n.Msg("feature.language.input.choice")
	msgInputLanguageHelp = i18n.Msg("feature.language.input.choice.help")
	msgOptionAuto        = i18n.Msg("feature.language.input.option.auto")
	msgOptionKO          = i18n.Msg("feature.language.input.option.ko")
	msgOptionEN          = i18n.Msg("feature.language.input.option.en")
)

// msgInvalidValue names the value that was refused, so the reader sees exactly
// what was not accepted.
func msgInvalidValue(value string) i18n.Text {
	return i18n.Msg("feature.language.diagnostic.set_invalid", value)
}
