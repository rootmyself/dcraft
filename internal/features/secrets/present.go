package secrets

import (
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/secretref"
)

// Present implements core.Presenter. It renders only saved references and
// Korean guidance; resolved values never reach this text.
func (f *Feature) Present(res core.Result, width int) string {
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return text(f.catalog, msgListEmpty)
	}
	report := payload.Secrets
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", text(f.catalog, msgListTitle))
	switch report.Action {
	case "add":
		fmt.Fprintf(&b, "%s\n", text(f.catalog, msgAdded))
	case "remove":
		fmt.Fprintf(&b, "%s\n", text(f.catalog, msgRemoved))
	}
	fmt.Fprintf(&b, "%s: %s\n", text(f.catalog, msgListConfig), report.ConfigFile)
	if report.OverrideFile != "" {
		fmt.Fprintf(&b, "%s: %s\n", text(f.catalog, msgListOverride), report.OverrideFile)
	}
	if report.BuildOverrideFile != "" {
		fmt.Fprintf(&b, "%s: %s\n", text(f.catalog, msgListBuildOverride), report.BuildOverrideFile)
	}
	if len(report.References) == 0 {
		fmt.Fprintf(&b, "\n%s\n", text(f.catalog, msgListEmpty))
	} else {
		for _, ref := range report.References {
			b.WriteString("\n")
			fmt.Fprintf(&b, "%s · %s\n", ref.Service, phaseLabel(secretrefPhase(ref.Phase), f.catalog))
			fmt.Fprintf(&b, "  %s: %s\n", text(f.catalog, msgPreviewDelivery), deliveryLabel(secretrefPhase(ref.Phase), secretrefDelivery(ref.Delivery), ref.Target, f.catalog))
			fmt.Fprintf(&b, "  %s: %s (%s)\n", text(f.catalog, msgPreviewSource), sourceLabel(secretrefSource(ref.Source), f.catalog), ref.Ref)
			if secretrefSource(ref.Source) == secretref.SourceAWS {
				if ref.Field != "" {
					fmt.Fprintf(&b, "  %s: %s\n", text(f.catalog, msgPreviewField), ref.Field)
				}
				if ref.Region != "" {
					fmt.Fprintf(&b, "  %s: %s\n", text(f.catalog, msgPreviewRegion), ref.Region)
				}
				if ref.Profile != "" {
					fmt.Fprintf(&b, "  %s: %s\n", text(f.catalog, msgPreviewProfile), ref.Profile)
				}
			}
			fmt.Fprintf(&b, "  %s: %s\n", text(f.catalog, msgPreviewEffect), ref.Effect)
		}
	}
	if len(report.Notices) > 0 {
		fmt.Fprintf(&b, "\n%s\n", text(f.catalog, msgListNotice))
		for _, notice := range report.Notices {
			fmt.Fprintf(&b, "  - %s\n", notice)
		}
	}
	fmt.Fprintf(&b, "\n%s\n", text(f.catalog, msgListAddHint))
	_ = width
	return strings.TrimRight(b.String(), "\n")
}

func secretrefPhase(value string) secretref.Phase       { return secretref.Phase(value) }
func secretrefDelivery(value string) secretref.Delivery { return secretref.Delivery(value) }
func secretrefSource(value string) secretref.SourceType { return secretref.SourceType(value) }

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
