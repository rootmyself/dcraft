package environments

import (
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Present implements core.Presenter. It renders alias configuration and Korean
// guidance only; env-file values never reach this text.
func (f *Feature) Present(res core.Result, width int) string {
	payload, ok := payloadFromResult(res.Data)
	if !ok {
		return text(f.catalog, msgPresentEmpty)
	}
	report := payload.Environments
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", text(f.catalog, msgPresentTitle))
	switch report.Action {
	case "add":
		fmt.Fprintf(&b, "%s\n", text(f.catalog, msgPresentAdded))
	case "remove":
		fmt.Fprintf(&b, "%s\n", text(f.catalog, msgPresentRemoved))
	}
	fmt.Fprintf(&b, "%s: %s\n", text(f.catalog, msgPresentConfig), report.ConfigFile)
	if len(report.Aliases) == 0 {
		fmt.Fprintf(&b, "\n%s\n", text(f.catalog, msgPresentEmpty))
	} else {
		b.WriteString("\n")
		b.WriteString(text(f.catalog, msgPresentListTitle))
		b.WriteString("\n")
		for _, alias := range report.Aliases {
			fmt.Fprintf(&b, "- %s\n", alias.Name)
			fmt.Fprintf(&b, "  %s: %s\n", text(f.catalog, msgPresentFiles), listText(alias.Files, f.catalog))
			fmt.Fprintf(&b, "  %s: %s\n", text(f.catalog, msgPresentEnvFiles), listText(alias.EnvFiles, f.catalog))
			fmt.Fprintf(&b, "  %s: %s\n", text(f.catalog, msgPresentProfiles), listText(alias.Profiles, f.catalog))
		}
	}
	fmt.Fprintf(&b, "\n%s\n", text(f.catalog, msgPresentLimits))
	fmt.Fprintf(&b, "%s\n", text(f.catalog, msgPresentAddHint))
	fmt.Fprintf(&b, "%s\n", text(f.catalog, msgPresentTUIHint))
	_ = width
	return strings.TrimRight(b.String(), "\n")
}

func listText(values []string, cat *i18n.Catalog) string {
	if len(values) == 0 {
		return text(cat, msgPresentNone)
	}
	return strings.Join(values, ", ")
}

func payloadFromResult(data any) (Payload, bool) {
	switch value := data.(type) {
	case Payload:
		return value, true
	case *Payload:
		if value != nil {
			return *value, true
		}
	}
	return Payload{}, false
}
