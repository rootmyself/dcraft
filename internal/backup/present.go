package backup

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
)

// Present renders a successful backup for humans. It shows the user-chosen
// location, size, completion/integrity state, affected services and the
// sensitive-data notice. It never prints file contents or environment values.
func Present(res core.Result, width int) string {
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return text(msgPresentNoPayload)
	}
	report := payload.Backup
	var b strings.Builder
	b.WriteString(text(msgDoneHeader))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s", text(msgHeaderProject, report.ProjectName))
	fmt.Fprintf(&b, "%s", text(msgPresentOutput, report.OutputDir))
	fmt.Fprintf(&b, "%s", text(msgPresentSources, joinOrNone(sourceKeys(report.Sources))))
	fmt.Fprintf(&b, "%s\n", text(msgPlanServices, joinOrNone(report.AffectedServices)))
	fmt.Fprintf(&b, "%s\n", text(msgPlanRunning, joinOrNone(report.RunningBefore)))
	if len(report.Stopped) > 0 {
		fmt.Fprintf(&b, "%s", text(msgPresentRestarted, strings.Join(report.Stopped, ", ")))
	} else {
		b.WriteString(text(msgServiceListPrefix))
	}
	fmt.Fprintf(&b, "%s", text(msgPresentStateRestored, joinOrNone(report.Restarted)))
	core.WriteSection(&b, text(msgPresentArtifacts))
	for _, art := range report.Artifacts {
		fmt.Fprintf(&b, "  - %s\n", art.Path)
		if art.Source.Kind == data.KindImage {
			b.WriteString(text(msgPresentImageLine,
				strconv.FormatBool(art.Complete), text(msgSizeLabel), humanBytes(art.ArtifactSizeBytes)) + "\n")
			fmt.Fprintf(&b, "%s", text(msgPresentImageTag, art.Source.ImageID, joinOrNone(art.Source.ImageRefs)))
			fmt.Fprintf(&b, "    SHA-256: %s\n", art.SHA256)
			continue
		}
		b.WriteString(text(msgPresentDataLine,
			strconv.FormatBool(art.Complete), text(msgSizeLabel), humanBytes(art.ArtifactSizeBytes), text(msgFilesLabel), art.Entries) + "\n")
		b.WriteString(text(msgPresentDataDetail,
			strconv.FormatFloat(percent(art.SizeBytes, art.ArtifactSizeBytes), 'f', 1, 64), art.SHA256) + "\n")
	}
	core.WriteSection(&b, text(msgPresentGuideHeading))
	for _, notice := range report.Notices {
		fmt.Fprintf(&b, "  - %s\n", notice)
	}
	return core.NormalizeSections(b.String())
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

func sourceKeys(sources []Source) []string {
	out := make([]string, 0, len(sources))
	for _, src := range sources {
		switch src.Kind {
		case data.KindBind:
			out = append(out, text(msgFolderPrefix)+src.HostPath)
		case data.KindImage:
			label := text(msgImagePrefix) + strings.Join(src.Services, ",")
			if len(src.ImageRefs) > 0 {
				label += " → " + src.ImageRefs[0]
			}
			out = append(out, label)
		default:
			key := src.VolumeKey
			if key == "" {
				key = src.VolumeName
			}
			if key != "" {
				out = append(out, key)
			}
		}
	}
	return out
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for n/div >= unit && exp < 4 {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

func percent(part, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return float64(part) * 100 / float64(total)
}
