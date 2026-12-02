package lifecycle

import (
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/stack"
	"github.com/rootmyself/dcraft/internal/stack/present"
)

// Document implements core.ViewPresenter for the four stack lifecycle features.
// The CLI keeps using Present, so this introduces no wording change there.
//
// Block order follows the approved status screen: a one-line outcome badge, the
// identity and effect key-values, the observed stack table, then the next
// actions. A lifecycle result is a report of what just happened, so the first
// badge states the outcome rather than a count.
func Document(res core.Result, cat *i18n.Catalog) core.Document {
	if cat == nil {
		// A document built outside a run has no captured catalog; the result
		// still records the language it was produced in.
		cat = i18n.NewIn(i18n.Locale(resultLocale(res)))
	}
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return core.Document{
			Title:  text(cat, msgTitle),
			Blocks: []core.Block{{Kind: core.BlockParagraph, Text: text(cat, msgNoPayload)}},
		}
	}
	report := payload.Lifecycle
	action := Action(report.Action)

	var blocks []core.Block
	blocks = append(blocks, core.Block{Kind: core.BlockBadges, Badges: documentBadges(action, report, cat)})
	blocks = append(blocks, core.Block{Kind: core.BlockKeyValues, Pairs: documentPairs(res, report, action, cat)})
	if report.State != nil {
		blocks = append(blocks, core.Block{Kind: core.BlockTable, Table: StateTable(*report.State, cat)})
	} else {
		// An unread state is a fact, not an empty stack: say so in a callout
		// instead of rendering a table that would look like "no services".
		blocks = append(blocks, core.Block{
			Kind:    core.BlockCallout,
			Callout: core.CalloutWarn,
			Text:    text(cat, msgObserveFailed),
		})
	}
	// A successful run states what happened and stops there. The screen's own
	// keys lead to the next action, so a list of "next steps" would only repeat
	// the menu.
	return core.Document{Title: text(cat, msgTitle), Blocks: blocks}
}

func documentBadges(action Action, report Report, cat *i18n.Catalog) []core.Badge {
	badges := []core.Badge{{Kind: core.BadgeRunning, Text: doneLine(action, cat)}}
	if len(report.Notices) > 0 {
		badges = append(badges, core.Badge{Kind: core.BadgeRisk, Text: text(cat, msgBadgeNotices, len(report.Notices))})
	}
	return badges
}

func documentPairs(res core.Result, report Report, action Action, cat *i18n.Catalog) []core.Pair {
	pairs := []core.Pair{
		{Key: text(cat, msgProjectLabel), Value: report.ProjectName + " (" + nameSourceLabel(report.ProjectNameSource, cat) + ")", Kind: core.ValueProject},
	}
	if res.Target.ProjectDir != "" {
		pairs = append(pairs, core.Pair{Key: text(cat, msgFolderLabel), Value: res.Target.ProjectDir, Kind: core.ValuePath})
	}
	if report.Scope == "services" && len(report.Services) > 0 {
		pairs = append(pairs, core.Pair{Key: text(cat, msgScopeLabel), Value: strings.Join(report.Services, ", ") + " (" + text(cat, msgScopeServices) + ")"})
	} else {
		pairs = append(pairs, core.Pair{Key: text(cat, msgScopeLabel), Value: text(cat, msgScopeStack)})
	}
	pairs = append(pairs, core.Pair{Key: text(cat, msgEffectLabel), Value: effectLine(action, cat)})
	for _, notice := range report.Notices {
		pairs = append(pairs, core.Pair{Key: text(cat, msgNoticesLabel), Value: notice})
	}
	return pairs
}

// StateTable is the observed stack after the operation, in the same column order
// as the status screen. It is exported so the status feature and the lifecycle
// features cannot drift apart on their table shape.
func StateTable(snap stack.Snapshot, cat *i18n.Catalog) *core.Table {
	table := &core.Table{
		EmptyText: text(cat, msgStateEmpty),
		Columns: []core.Column{
			{Header: text(cat, msgColumnService), Weight: 30, Min: 12, Max: 24},
			{Header: text(cat, msgColumnState), Fixed: 11},
			{Header: text(cat, msgColumnInstances), Fixed: 8, Align: core.AlignRight},
			{Header: text(cat, msgColumnHealth), Fixed: 8, DropPriority: 3},
			{Header: text(cat, msgColumnImage), Weight: 45, Min: 16, Max: 34, DropPriority: 2},
			{Header: text(cat, msgColumnPort), Fixed: 13, DropPriority: 1},
		},
	}
	for _, svc := range snap.Services {
		table.Rows = append(table.Rows, core.Row{
			Selectable: svc.Configured,
			Cells: []core.Cell{
				{Text: svc.Name, Detail: svc.Name, Kind: core.ValueService},
				{Text: present.StateLabel(svc.State, cat), Badge: present.StateBadge(svc.State), Emphasis: present.StateEmphasis(svc.State)},
				{Text: fmt.Sprintf("%d", len(svc.Instances))},
				{Text: present.HealthLabel(svc.Health, cat), Badge: present.HealthBadge(svc.Health)},
				{Text: svc.Image, Detail: svc.Image, Kind: core.ValueImage},
				{Text: portText(svc), Detail: portDetail(svc, cat)},
			},
		})
	}
	return table
}

func portText(svc stack.Service) string {
	var parts []string
	for _, c := range svc.Connections {
		if c.TargetPort == 0 || c.PublishedPort == 0 {
			continue
		}
		parts = append(parts, fmt.Sprintf("%d→%d", c.PublishedPort, c.TargetPort))
	}
	if len(parts) == 0 {
		return msgNoPort
	}
	return strings.Join(parts, ", ")
}

func portDetail(svc stack.Service, cat *i18n.Catalog) string {
	if len(svc.Connections) == 0 {
		return ""
	}
	var lines []string
	for _, c := range svc.Connections {
		if c.TargetPort == 0 {
			continue
		}
		host := c.HostIP
		if host == "" {
			host = text(cat, msgAllInterfaces)
		}
		published := fmt.Sprintf("%d", c.PublishedPort)
		if c.PublishedPort == 0 {
			published = text(cat, msgDynamicPort)
		}
		line := fmt.Sprintf("%s:%s → %d/%s", host, published, c.TargetPort, c.Protocol)
		if c.Source == stack.SourceConfig {
			line += text(cat, msgConfiguredPort)
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n")
}
