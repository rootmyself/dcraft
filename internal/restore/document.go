package restore

import (
	"fmt"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
)

// Document implements core.ViewPresenter for a successful restore. The CLI keeps
// Present, so its full notice and warning lists are unchanged.
//
// The interactive screen reports the replaced data and then only the statements
// that change a later decision: the replacement is not a merge, the safety
// backup holds the previous state, dcraft never deletes old backups, and the
// platform-dependent limits of ownership restore. The service pause and the
// hook behaviour are facts about this run.
func Document(res core.Result) core.Document {
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return core.Document{
			Title:  text(msgDoneHeader),
			Blocks: []core.Block{{Kind: core.BlockParagraph, Text: text(msgDocNoPayload)}},
		}
	}
	report := payload.Restore
	if report.TargetKind == data.KindImage {
		return imageDocument(report)
	}
	blocks := []core.Block{
		{Kind: core.BlockBadges, Badges: []core.Badge{{Kind: core.BadgeRunning, Text: text(msgDoneHeader)}}},
		{Kind: core.BlockKeyValues, Pairs: documentPairs(report)},
	}
	if len(report.Warnings) > 0 {
		blocks = append(blocks, core.Block{
			Kind:    core.BlockCallout,
			Callout: core.CalloutWarn,
			Text:    numberedList(report.Warnings),
		})
	}
	blocks = append(blocks, core.Block{
		Kind:    core.BlockCallout,
		Callout: core.CalloutWarn,
		Text:    numberedList(documentWarnings(report)),
	})
	return core.Document{Title: text(msgDoneHeader), Blocks: blocks}
}

// imageDocument is the image result screen. An image restore replaces no data
// and makes no safety backup, so the volume statements would be false here.
func imageDocument(report Report) core.Document {
	pairs := []core.Pair{
		{Key: text(msgDocProject), Value: report.ProjectName, Kind: core.ValueProject},
		{Key: text(msgDocBackup), Value: report.ArtifactPath, Kind: core.ValuePath},
		{Key: text(msgImageDoneLoaded), Value: report.ImageID},
		{Key: text(msgImageDoneTags), Value: joinOrNone(report.ImageRefs)},
		{Key: text(msgImageDoneService), Value: joinOrNone(report.AffectedServices)},
		{Key: text(msgImagePreviewSize), Value: humanBytes(report.BackupContent.Bytes)},
	}
	blocks := []core.Block{
		{Kind: core.BlockBadges, Badges: []core.Badge{{Kind: core.BadgeRunning, Text: text(msgImageDoneHeader)}}},
		{Kind: core.BlockKeyValues, Pairs: pairs},
	}
	if len(report.Warnings) > 0 {
		blocks = append(blocks, core.Block{
			Kind:    core.BlockCallout,
			Callout: core.CalloutWarn,
			Text:    numberedList(report.Warnings),
		})
	}
	blocks = append(blocks, core.Block{
		Kind:    core.BlockCallout,
		Callout: core.CalloutNote,
		Text:    numberedList([]string{text(msgImageNoStop), text(msgImageNoSafety), text(msgImageNoDelete), text(msgImageRegistryLimit)}),
	})
	// The next up is the one action left, so the interactive screen states it
	// with the same weight the CLI result gives it.
	blocks = append(blocks, core.Block{Kind: core.BlockParagraph, Text: text(msgImageDoneNext)})
	return core.Document{Title: text(msgImageDoneHeader), Blocks: blocks}
}

func documentPairs(report Report) []core.Pair {
	pairs := []core.Pair{
		{Key: text(msgDocProject), Value: report.ProjectName, Kind: core.ValueProject},
		{Key: text(msgDocBackup), Value: report.ArtifactPath, Kind: core.ValuePath},
	}
	if report.TargetKind == data.KindBind {
		pairs = append(pairs, core.Pair{Key: text(msgDocTarget), Value: report.HostPath, Kind: core.ValuePath})
	} else {
		pairs = append(pairs, core.Pair{Key: text(msgDocTarget), Value: report.VolumeKey + " → " + report.VolumeName})
	}
	pairs = append(pairs, core.Pair{Key: text(msgDocDataState), Value: string(report.DataState)})
	if report.SafetyBackup != "" {
		pairs = append(pairs, core.Pair{Key: text(msgDocSafetyBackup), Value: report.SafetyBackup, Kind: core.ValuePath})
	}
	if len(report.Warnings) > 0 {
		pairs = append(pairs, core.Pair{Key: text(msgDocWarnings), Value: fmt.Sprintf(text(msgDocWarningCount), len(report.Warnings))})
	}
	return pairs
}

// documentWarnings keeps only the statements a reader must carry forward.
func documentWarnings(report Report) []string {
	lines := []string{text(msgTUIReplace), text(msgTUISafety), text(msgTUIKeepOld)}
	if report.TargetKind == data.KindBind {
		lines = append(lines, text(msgTUIHostFolderLimit))
	} else {
		lines = append(lines, text(msgTUIOwnershipLimit))
	}
	return lines
}

func numberedList(lines []string) string {
	out := ""
	for i, line := range lines {
		if i > 0 {
			out += "\n"
		}
		out += fmt.Sprintf("%d. %s", i+1, line)
	}
	return out
}
