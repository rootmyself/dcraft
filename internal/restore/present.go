package restore

import (
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
)

// Present renders a successful restore for humans. Failure and cancellation
// screens come from the shared diagnostics renderer.
func Present(res core.Result, width int) string {
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return text(msgNoPayload)
	}
	report := payload.Restore
	if report.TargetKind == data.KindImage {
		return presentImage(report)
	}
	var b strings.Builder
	b.WriteString(text(msgDoneHeader))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s", text(msgHeaderProject, report.ProjectName))
	fmt.Fprintf(&b, "%s", text(msgHeaderBackup, report.ArtifactPath))
	if report.TargetKind == data.KindBind {
		fmt.Fprintf(&b, "%s\n", text(msgPreviewBindTarget, report.HostPath))
	} else {
		fmt.Fprintf(&b, "%s", text(msgHeaderTarget, report.VolumeKey, report.VolumeName))
	}
	fmt.Fprintf(&b, "%s", text(msgHeaderContents, report.BackupContent.Entries, humanBytes(report.BackupContent.Bytes)))
	fmt.Fprintf(&b, "%s", text(msgHeaderState, report.DataState))
	fmt.Fprintf(&b, "%s", text(msgHeaderSafety, report.SafetyBackup))
	fmt.Fprintf(&b, "%s\n", text(msgPreviewServices, joinOrNone(report.AffectedServices)))
	fmt.Fprintf(&b, "%s\n", text(msgPreviewRunning, joinOrNone(report.RunningBefore)))
	if len(report.Stopped) > 0 {
		fmt.Fprintf(&b, "%s", text(msgHeaderRestarted, strings.Join(report.Stopped, ", ")))
	} else {
		fmt.Fprintf(&b, "%s", text(msgHeaderStoppedNone))
	}
	fmt.Fprintf(&b, "%s", text(msgHeaderRecovered, joinOrNone(report.Restarted)))
	writeWarnings(&b, report.Warnings)
	core.WriteSection(&b, text(msgGuideHeading))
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

// presentImage renders an image restore. It states what was loaded, the tags
// that were applied and the one action left: the next up.
func presentImage(report Report) string {
	var b strings.Builder
	b.WriteString(text(msgImageDoneHeader))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s", text(msgHeaderProject, report.ProjectName))
	fmt.Fprintf(&b, "%s", text(msgHeaderBackup, report.ArtifactPath))
	fmt.Fprintf(&b, "%s\n", text(msgImageDoneLoaded, report.ImageID))
	fmt.Fprintf(&b, "%s\n", text(msgImageDoneTags, joinOrNone(report.ImageRefs)))
	fmt.Fprintf(&b, "%s\n", text(msgImageDoneService, joinOrNone(report.AffectedServices)))
	fmt.Fprintf(&b, "%s\n", text(msgImagePreviewSize, humanBytes(report.BackupContent.Bytes)))
	writeWarnings(&b, report.Warnings)
	core.WriteSection(&b, text(msgGuideHeading))
	for _, notice := range report.Notices {
		fmt.Fprintf(&b, "  - %s\n", notice)
	}
	b.WriteString(text(msgImageDoneNext))
	return core.NormalizeSections(b.String())
}

// writeWarnings renders the one section both result kinds share. The section
// helper owns the separator so the document renderer never draws a double gap.
func writeWarnings(b *strings.Builder, warnings []string) {
	if len(warnings) == 0 {
		return
	}
	core.WriteSection(b, text(msgWarningHeading))
	for _, warning := range warnings {
		fmt.Fprintf(b, "  - %s\n", warning)
	}
}
