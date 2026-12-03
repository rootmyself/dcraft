// Package status implements the first dcraft feature: read-only stack status.
// It is the reference consumer of the common operation seam.
package status

import (
	"context"
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/stack"
	"github.com/rootmyself/dcraft/internal/stack/present"
)

// Feature is the registered status command.
type Feature struct {
	backend stack.Backend
	// catalog is the language the run started in. Present and Document resolve
	// their text in it, so a finished result keeps its own language.
	catalog *i18n.Catalog
}

func New(backend stack.Backend) *Feature { return &Feature{backend: backend} }

// Payload is the machine-readable data of a successful status result.
type Payload struct {
	Stack stack.Snapshot `json:"stack"`
}

// ObservedRunning implements core.StackObserver: the status read is the screen's
// only routine observation of the stack, so it is what a later guided flow
// consults when deciding whether the folder is already running.
func (p Payload) ObservedRunning() bool {
	return p.Stack.Summary.Running > 0
}

func (f *Feature) Descriptor() core.Descriptor {
	return core.Descriptor{
		Name:     "status",
		Title:    msgTitle,
		Summary:  msgSummary,
		Usage:    msgUsage,
		Section:  core.SectionInspect,
		ReadOnly: true,
		Primary:  true,
		Menu: []core.MenuEntry{
			{Kind: core.MenuRun, Feature: "status", Label: msgTitle, Summary: msgSummary, Order: 0},
		},
	}
}

// Run implements core.Feature.
func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.catalog = in.Catalog
	f.catalog = in.Catalog
	if f.backend == nil {
		return nil, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(f.catalog, msgNoBackend),
			NextActions: []string{text(f.catalog, msgNoBackendAction)},
		})
	}
	snap, err := core.RunStageValue(in.Reporter, "inspect_stack", text(f.catalog, msgStageInspect), func() (stack.Snapshot, error) {
		return f.backend.Inspect(ctx, in.Target)
	})
	if err != nil {
		return nil, err
	}
	return Payload{Stack: snap}, nil
}

// Services implements core.ServiceCatalog. It uses the same read-only inspect
// path as the status screen so an interactive service-scope choice sees the
// same stack facts; it never writes state or contacts Docker itself (the
// backend adapter does).
func (f *Feature) Services(ctx context.Context, in core.Invocation) ([]core.ServiceStatus, error) {
	f.catalog = in.Catalog
	if f.backend == nil {
		return nil, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(f.catalog, msgNoBackend),
			NextActions: []string{text(f.catalog, msgNoBackendAction)},
		})
	}
	snap, err := f.backend.Inspect(ctx, in.Target)
	if err != nil {
		return nil, err
	}
	services := make([]core.ServiceStatus, 0, len(snap.Services))
	for _, svc := range snap.Services {
		services = append(services, core.ServiceStatus{
			Name:       svc.Name,
			State:      string(svc.State),
			Health:     string(svc.Health),
			Instances:  len(svc.Instances),
			Configured: svc.Configured,
			Image:      imageText(svc, in.Catalog),
			Ports:      portText(svc, in.Catalog),
		})
	}
	return services, nil
}

// Present implements core.Presenter for successful results.
func (f *Feature) Present(res core.Result, width int) string {
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return text(f.catalog, msgNoPayload)
	}
	snap := payload.Stack

	var b strings.Builder
	writeHeader(&b, res, snap, f.catalog)
	b.WriteString("\n")
	writeSummary(&b, snap, f.catalog)
	b.WriteString("\n")
	if len(snap.Services) == 0 {
		b.WriteString(text(f.catalog, msgNoServices))
		b.WriteString("\n\n")
	} else if width > 0 {
		// The TUI has a bounded screen: keep one line per service so every
		// service stays visible. Detail remains available via `dcraft status`.
		for _, svc := range snap.Services {
			writeCompactService(&b, svc, width, f.catalog)
		}
		b.WriteString("\n")
	} else {
		for i, svc := range snap.Services {
			if i > 0 {
				b.WriteString("\n")
			}
			writeService(&b, svc, f.catalog)
		}
		b.WriteString("\n")
	}
	writeGuidance(&b, width, f.catalog)
	return strings.TrimRight(b.String(), "\n")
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

func writeHeader(b *strings.Builder, res core.Result, snap stack.Snapshot, cat *i18n.Catalog) {
	name := snap.ProjectName
	if name == "" {
		name = text(cat, msgUnknownProject)
	}
	fmt.Fprintf(b, "%s", text(cat, msgHeaderProject, name))
	dir := snap.ProjectDir
	if dir == "" {
		dir = res.Target.ProjectDir
	}
	if dir != "" {
		fmt.Fprintf(b, "%s", text(cat, msgHeaderFolder, dir))
	}
	b.WriteString(text(cat, msgHeaderComposeFiles))
	if len(res.Target.Files) == 0 {
		fmt.Fprintf(b, "  - %s\n", text(cat, msgNone))
	} else {
		for _, f := range res.Target.Files {
			fmt.Fprintf(b, "  - %s\n", f)
		}
	}
	if len(res.Target.EnvFiles) > 0 {
		fmt.Fprintf(b, "%s", text(cat, msgHeaderEnvFile, strings.Join(res.Target.EnvFiles, ", ")))
	} else if res.Target.DefaultEnvFile != "" {
		fmt.Fprintf(b, "%s", text(cat, msgHeaderEnvFileAuto, res.Target.DefaultEnvFile))
	} else {
		fmt.Fprintf(b, "%s", text(cat, msgHeaderEnvFile, text(cat, msgNone)))
	}
	if len(res.Target.Profiles) > 0 {
		fmt.Fprintf(b, "%s", text(cat, msgHeaderProfile, strings.Join(res.Target.Profiles, ", ")))
	} else {
		fmt.Fprintf(b, "%s", text(cat, msgHeaderProfile, text(cat, msgNone)))
	}
	if snap.Environment != "" {
		fmt.Fprintf(b, "%s", text(cat, msgHeaderEnvironment, snap.Environment))
	}
	if tools := toolLine(res.Tools, cat); tools != "" {
		fmt.Fprintf(b, "%s\n", tools)
	}
}

func toolLine(t core.ToolInfo, cat *i18n.Catalog) string {
	var parts []string
	if t.DockerVersion != "" {
		parts = append(parts, "Docker "+t.DockerVersion)
	}
	if t.ComposeVersion != "" {
		parts = append(parts, "Compose "+t.ComposeVersion)
	}
	if t.EndpointKind != "" {
		parts = append(parts, text(cat, msgLocalConnection))
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " · ")
}

func writeSummary(b *strings.Builder, snap stack.Snapshot, cat *i18n.Catalog) {
	s := snap.Summary
	parts := []string{
		text(cat, msgStateServiceCount, s.Services),
		text(cat, msgStateRunningCount, s.Running),
		text(cat, msgStateInstanceCount, s.Instances),
	}
	if s.Healthy > 0 {
		parts = append(parts, text(cat, msgStateHealthyCount, s.Healthy))
	}
	if s.Unverified > 0 {
		parts = append(parts, text(cat, msgStateUnverifiedCount, s.Unverified))
	}
	if s.Unhealthy > 0 {
		parts = append(parts, text(cat, msgStateUnhealthyCount, s.Unhealthy))
	}
	if s.Stopped > 0 {
		parts = append(parts, text(cat, msgStateStoppedCount, s.Stopped))
	}
	if s.NotCreated > 0 {
		parts = append(parts, text(cat, msgStateNotCreatedCount, s.NotCreated))
	}
	fmt.Fprintf(b, "%s\n", strings.Join(parts, " · "))
}

func writeService(b *strings.Builder, svc stack.Service, cat *i18n.Catalog) {
	fmt.Fprintf(b, "%s\n", svc.Name)
	state := present.StateLabel(svc.State, cat)
	health := healthLabel(svc, cat)
	fmt.Fprintf(b, "%s", text(cat, msgServiceState, state))
	if health != "" {
		fmt.Fprintf(b, " · %s", health)
	}
	b.WriteString("\n")
	if !svc.Configured {
		fmt.Fprintf(b, "%s", text(cat, msgServiceConfig, text(cat, msgUnconfigured)))
	}
	switch {
	case svc.Build && svc.Image != "":
		fmt.Fprintf(b, "%s", text(cat, msgServiceImageLocal, svc.Image, text(cat, msgLocalBuild)))
	case svc.Build:
		fmt.Fprintf(b, "%s", text(cat, msgServiceImage, text(cat, msgLocalBuild)))
	case svc.Image != "":
		fmt.Fprintf(b, "%s", text(cat, msgServiceImage, svc.Image))
	}
	if len(svc.Instances) == 0 {
		fmt.Fprintf(b, "  %s\n", text(cat, msgNoInstances))
	} else {
		fmt.Fprintf(b, "%s", text(cat, msgServiceInstances, len(svc.Instances)))
		for _, in := range svc.Instances {
			fmt.Fprintf(b, "    - %s%s\n", in.Name, instanceDetail(in, cat))
		}
	}
	if len(svc.Connections) == 0 {
		fmt.Fprintf(b, "%s", text(cat, msgServiceConnections, text(cat, msgNone)))
	} else {
		b.WriteString(text(cat, msgServiceConnectionsHeading))
		for _, c := range svc.Connections {
			fmt.Fprintf(b, "    - %s\n", connectionLabel(c, cat))
		}
	}
}

// writeCompactService renders one service on a single line for the bounded TUI
// screen. It keeps the identifying facts (service, instance, state, health,
// image, connections) without the verbose multi-line block.
func writeCompactService(b *strings.Builder, svc stack.Service, width int, cat *i18n.Catalog) {
	head := svc.Name
	rest := make([]string, 0, 4)
	if len(svc.Instances) == 1 {
		head += " (" + svc.Instances[0].Name + ")"
	} else if len(svc.Instances) > 1 {
		names := make([]string, 0, len(svc.Instances))
		for _, in := range svc.Instances {
			names = append(names, in.Name)
		}
		rest = append(rest, text(cat, msgStateInstanceCount, len(names), strings.Join(names, ", ")))
	}
	rest = append(rest, present.StateLabel(svc.State, cat))
	if health := healthLabel(svc, cat); health != "" {
		rest = append(rest, health)
	}
	if !svc.Configured {
		rest = append(rest, text(cat, msgUnconfigured))
	}
	switch {
	case svc.Build && svc.Image != "":
		rest = append(rest, svc.Image+" "+text(cat, msgLocalBuild))
	case svc.Build:
		rest = append(rest, text(cat, msgLocalBuild))
	case svc.Image != "":
		rest = append(rest, svc.Image)
	}
	if len(svc.Connections) == 0 {
		rest = append(rest, text(cat, msgConnectionPrefix)+text(cat, msgNone))
	} else {
		for _, c := range svc.Connections {
			rest = append(rest, connectionLabel(c, cat))
		}
	}
	writeCompactLine(b, head+" · "+strings.Join(rest, " · "), width)
}

func writeCompactLine(b *strings.Builder, text string, width int) {
	if width <= 0 {
		fmt.Fprintf(b, "%s\n", text)
		return
	}
	const continuation = "  "
	words := strings.Fields(text)
	if len(words) == 0 {
		return
	}
	line := words[0]
	flush := func() {
		fmt.Fprintf(b, "%s\n", line)
	}
	for _, w := range words[1:] {
		if len([]rune(line))+1+len([]rune(w)) > width {
			flush()
			line = continuation + w
			continue
		}
		line += " " + w
	}
	flush()
}

func instanceDetail(in stack.Instance, cat *i18n.Catalog) string {
	parts := []string{in.State}
	if in.Health != stack.HealthNone {
		parts = append(parts, string(in.Health))
	}
	if in.State == string(stack.StateExited) {
		parts = append(parts, text(cat, msgExitCode, in.ExitCode))
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

func connectionLabel(c stack.Connection, cat *i18n.Catalog) string {
	host := c.HostIP
	if host == "" {
		host = text(cat, msgAllInterfaces)
	}
	published := fmt.Sprintf("%d", c.PublishedPort)
	if c.PublishedPort == 0 {
		published = text(cat, msgDynamicPort)
	}
	label := fmt.Sprintf("%s:%s → %d/%s", host, published, c.TargetPort, c.Protocol)
	if c.Source == stack.SourceConfig {
		label += text(cat, msgConfiguredPort)
	}
	return label
}

func healthLabel(svc stack.Service, cat *i18n.Catalog) string {
	switch {
	case svc.State == stack.StateRunning:
		switch svc.Health {
		case stack.HealthHealthy:
			if svc.AppVerified {
				return text(cat, msgHealthyVerified)
			}
			return text(cat, msgHealthyUnverified)
		case stack.HealthStarting:
			return text(cat, msgHealthStarting)
		case stack.HealthUnhealthy:
			return text(cat, msgHealthUnhealthy)
		default:
			if svc.HealthcheckConfigured {
				return text(cat, msgHealthMissing)
			}
			return text(cat, msgNoHealthcheck)
		}
	case svc.HealthcheckConfigured:
		return text(cat, msgHealthcheckConfigured)
	default:
		return ""
	}
}

func writeGuidance(b *strings.Builder, width int, cat *i18n.Catalog) {
	b.WriteString(text(cat, msgNextActionsHeading))
	lines := []string{
		text(cat, msgGuideRefreshInteractive),
		text(cat, msgGuidePending),
	}
	// The TUI has a fixed viewport and no scroll yet; keep the status screen
	// compact there. The same migration guidance is always shown by
	// `dcraft secrets`, and by the CLI status output.
	if width <= 0 {
		lines = append(lines, text(cat, msgGuideSecrets))
	}
	for _, line := range lines {
		writeWrappedBullet(b, line, width)
	}
}

func writeWrappedBullet(b *strings.Builder, text string, width int) {
	const indent = "  - "
	const continuation = "    "
	if width <= len(indent)+8 {
		fmt.Fprintf(b, "%s%s\n", indent, text)
		return
	}
	limit := width - len(indent)
	words := strings.Fields(text)
	if len(words) == 0 {
		fmt.Fprintf(b, "%s\n", indent)
		return
	}
	line := words[0]
	first := true
	flush := func() {
		if first {
			fmt.Fprintf(b, "%s%s\n", indent, line)
			first = false
		} else {
			fmt.Fprintf(b, "%s%s\n", continuation, line)
		}
	}
	for _, w := range words[1:] {
		if len([]rune(line))+1+len([]rune(w)) > limit {
			flush()
			line = w
			continue
		}
		line += " " + w
	}
	flush()
}
