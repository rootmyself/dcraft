package status

import (
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/stack"
	"github.com/rootmyself/dcraft/internal/stack/present"
)

// Document implements core.ViewPresenter. The TUI renders these three blocks in
// the approved order: summary badges, key-values, and the service table. A
// successful snapshot is a statement of fact; the screen's own keys refresh it,
// so no separate next-action callout repeats them. The CLI keeps using Present.
func (f *Feature) Document(res core.Result) core.Document {
	cat := f.catalog
	if cat == nil {
		cat = i18n.NewIn(i18n.Locale(res.Locale))
	}
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return core.Document{
			Title: msgTitle.String(cat),
			Blocks: []core.Block{
				{Kind: core.BlockParagraph, Text: text(f.catalog, msgNoPayload)},
			},
		}
	}
	snap := payload.Stack
	return core.Document{
		Title: msgTitle.String(cat),
		Blocks: []core.Block{
			{Kind: core.BlockBadges, Badges: documentBadges(snap, cat)},
			{Kind: core.BlockKeyValues, Pairs: documentPairs(res, snap, cat)},
			{Kind: core.BlockTable, Table: documentTable(snap, cat)},
		},
	}
}

// documentBadges is the one-glance summary: how many services, how many run,
// how many instances, and how health splits. Zero counts are omitted so the row
// stays readable for a small stack.
func documentBadges(snap stack.Snapshot, cat *i18n.Catalog) []core.Badge {
	s := snap.Summary
	if s.Services == 0 {
		// A row of zeros is noise: one chip states the fact and the table's
		// empty text explains what to check.
		return []core.Badge{{Kind: core.BadgeNotCreated, Text: text(cat, msgEmptyBadge)}}
	}
	// The first and third chips are totals, not states, so they carry no state
	// icon: an icon would claim a meaning the count does not have. Only the
	// state counts below carry a badge kind.
	badges := []core.Badge{
		{Text: text(cat, msgBadgeServices, s.Services)},
		{Kind: core.BadgeRunning, Text: text(cat, msgBadgeRunning, s.Running)},
	}
	if s.Instances > 0 {
		badges = append(badges, core.Badge{Text: text(cat, msgBadgeInstances, s.Instances)})
	}
	if s.Unhealthy > 0 {
		badges = append(badges, core.Badge{Kind: core.BadgeUnhealthy, Text: text(cat, msgBadgeUnhealthy, s.Unhealthy)})
	}
	if s.Unverified > 0 {
		badges = append(badges, core.Badge{Kind: core.BadgeStarting, Text: text(cat, msgBadgeUnverified, s.Unverified)})
	}
	if s.Stopped > 0 {
		badges = append(badges, core.Badge{Kind: core.BadgeStopped, Text: text(cat, msgBadgeStopped, s.Stopped)})
	}
	if s.NotCreated > 0 {
		badges = append(badges, core.Badge{Kind: core.BadgeNotCreated, Text: text(cat, msgBadgeNotCreated, s.NotCreated)})
	}
	return badges
}

// documentPairs is the last-observed identity: when the read happened, which
// Compose input it used, and which project it belongs to.
func documentPairs(res core.Result, snap stack.Snapshot, cat *i18n.Catalog) []core.Pair {
	// The observation time is omitted, not blank: a zero timestamp is an
	// unknown fact and a dangling label would suggest it was read as empty.
	var pairs []core.Pair
	if at := observedAt(res); at != "" {
		pairs = append(pairs, core.Pair{Key: text(cat, msgPairObserved), Value: at, Kind: core.ValueTime})
	}
	files := res.Target.Files
	value := strings.Join(files, ", ")
	if len(files) == 0 {
		value = text(cat, msgNone)
	}
	pairs = append(pairs, core.Pair{Key: text(cat, msgPairComposeFile), Value: value, Kind: core.ValuePath})
	name := snap.ProjectName
	if name == "" {
		name = text(cat, msgUnknownProject)
	}
	pairs = append(pairs, core.Pair{Key: text(cat, msgPairProject), Value: name, Kind: core.ValueProject})
	return pairs
}

func observedAt(res core.Result) string {
	if res.FinishedAt.IsZero() {
		return ""
	}
	return res.FinishedAt.Format("15:04:05")
}

// documentTable is the comparable view of every service. Columns and widths are
// the approved T1 contract; the renderer owns actual cells and drops columns it
// cannot fit.
func documentTable(snap stack.Snapshot, cat *i18n.Catalog) *core.Table {
	table := &core.Table{
		EmptyText: text(cat, msgEmptyStack),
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
				{Text: present.HealthLabel(svc.Health, cat), Badge: present.HealthBadge(svc.Health), DetailNote: healthDetail(svc, cat)},
				{Text: imageText(svc, cat), Detail: imageText(svc, cat), Kind: core.ValueImage},
				{Text: portText(svc, cat), Detail: portDetail(svc, cat)},
			},
		})
	}
	return table
}

// healthDetail is the fact the eight-cell health column cannot carry: why a
// running service is not verified. It reuses the same wording the column and the
// CLI use, so the detail screen never invents a second vocabulary. Empty means
// the cell already says everything.
func healthDetail(svc stack.Service, cat *i18n.Catalog) string {
	if svc.State != stack.StateRunning || svc.AppVerified {
		return ""
	}
	switch {
	case !svc.HealthcheckConfigured:
		return text(cat, msgHealthReasonNoCheck)
	case svc.Health == stack.HealthStarting:
		return text(cat, msgHealthReasonStarting)
	default:
		return text(cat, msgHealthReasonPartial)
	}
}

// imageText is one cell: the image reference, marked when the service builds
// locally. The full reference is the detail value so a truncated cell never
// hides it.
func imageText(svc stack.Service, cat *i18n.Catalog) string {
	switch {
	case svc.Build && svc.Image != "":
		return svc.Image + " " + text(cat, msgLocalBuild)
	case svc.Build:
		return text(cat, msgLocalBuild)
	default:
		return svc.Image
	}
}

// portText joins the published bindings of one service into a single cell; a
// service with no published port renders as the approved dash.
func portText(svc stack.Service, cat *i18n.Catalog) string {
	var parts []string
	for _, c := range svc.Connections {
		if c.Source != stack.SourceRuntime {
			continue
		}
		if c.PublishedPort == 0 {
			continue
		}
		parts = append(parts, fmt.Sprintf("%d→%d", c.PublishedPort, c.TargetPort))
	}
	if len(parts) == 0 {
		for _, c := range svc.Connections {
			if c.TargetPort == 0 {
				continue
			}
			parts = append(parts, fmt.Sprintf("%d→%d", c.PublishedPort, c.TargetPort))
		}
	}
	if len(parts) == 0 {
		return text(cat, msgNoPort)
	}
	return strings.Join(parts, ", ")
}

// portDetail is the full binding the compact cell cannot fit: every connection
// with host, protocol and whether it came from the Compose file. Empty when the
// cell already says everything.
func portDetail(svc stack.Service, cat *i18n.Catalog) string {
	if len(svc.Connections) == 0 {
		return ""
	}
	lines := make([]string, 0, len(svc.Connections))
	for _, c := range svc.Connections {
		if c.TargetPort == 0 {
			continue
		}
		lines = append(lines, connectionLabel(c, cat))
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n")
}
