package hooks

import (
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Present implements core.Presenter for the hooks command.
func (f *Feature) Present(res core.Result, width int) string {
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return text(f.catalog, msgNoService)
	}
	report := payload.Hooks
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s\n", text(f.catalog, msgPresentConfig), report.ConfigFile)
	fmt.Fprintf(&b, "%s: %s\n", text(f.catalog, msgPresentAction), actionLabel(report.Action, f.catalog))
	if len(report.Registrations) == 0 {
		fmt.Fprintf(&b, "%s\n", text(f.catalog, msgNoHooks))
	} else {
		b.WriteString(text(f.catalog, msgPresentList))
		b.WriteString("\n")
		for _, view := range report.Registrations {
			fmt.Fprintf(&b, "  - %s: %s\n", view.Stage, view.Path)
			if view.EffectivePath != "" {
				fmt.Fprintf(&b, "    %s: %s\n", text(f.catalog, msgPresentEffective), view.EffectivePath)
			}
			if view.SHA256 != "" {
				fmt.Fprintf(&b, "    %s: sha256:%s\n", text(f.catalog, msgPresentContent), view.SHA256)
			}
			fmt.Fprintf(&b, "    %s: %s\n", text(f.catalog, msgPresentTrust), trustLabel(view, f.catalog))
			if view.Problem != "" {
				fmt.Fprintf(&b, "    %s: %s\n", text(f.catalog, msgPresentProblem), view.Problem)
			}
		}
	}
	if len(report.Notices) > 0 {
		b.WriteString("\n")
		for _, notice := range report.Notices {
			fmt.Fprintf(&b, "- %s\n", notice)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func trustLabel(view RegistrationView, cat *i18n.Catalog) string {
	switch {
	case view.Trusted:
		return text(cat, msgTrustTrusted)
	case view.Changed:
		return text(cat, msgTrustChanged)
	case !view.Present:
		return text(cat, msgTrustUnavailable)
	default:
		return text(cat, msgTrustNeeded)
	}
}

func payloadFrom(data any) (Payload, bool) {
	switch v := data.(type) {
	case Payload:
		return v, true
	case *Payload:
		if v != nil {
			return *v, true
		}
	}
	return Payload{}, false
}
