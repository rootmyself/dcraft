package update

import (
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/stack"
)

// Present implements core.Presenter for successful updates. It states what ran,
// what was verified, what was only observed running, and what was recorded; it
// never claims an app is healthy without a healthcheck or a rollback that did
// not happen.
func Present(res core.Result, width int) string {
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return text(msgNoUpdater)
	}
	var b strings.Builder
	writeTarget(&b, res, payload.Update)
	b.WriteString("\n")
	// The plan is shown once, before the run (CLI preview / TUI plan screen).
	// Repeating it in the success output would print it twice per operation.
	b.WriteString(renderSuccess(payload, width))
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

func writeTarget(b *strings.Builder, res core.Result, report Report) {
	fmt.Fprintf(b, "%s: %s\n", text(msgSuccessProject), report.ProjectName)
	fmt.Fprintf(b, "%s: %s\n", text(msgSuccessFolder), res.Target.ProjectDir)
	writeList(b, text(msgSuccessFiles), res.Target.Files, text(msgSuccessNone))
	writeList(b, text(msgSuccessEnvFiles), res.Target.EnvFiles, text(msgSuccessNone))
	writeList(b, text(msgSuccessProfiles), res.Target.Profiles, text(msgSuccessNone))
	if res.Target.Environment != "" {
		fmt.Fprintf(b, "%s: %s\n", text(msgSuccessEnv), res.Target.Environment)
	}
	if report.Scope == "services" {
		fmt.Fprintf(b, "%s: %s\n", text(msgSuccessServices), strings.Join(report.Services, ", "))
	} else {
		fmt.Fprintf(b, "%s: %s\n", text(msgSuccessServices), text(msgSuccessWhole))
	}
}

func writeList(b *strings.Builder, label string, items []string, empty string) {
	if len(items) == 0 {
		fmt.Fprintf(b, "%s: %s\n", label, empty)
		return
	}
	fmt.Fprintf(b, "%s: %s\n", label, strings.Join(items, ", "))
}

func renderSuccess(payload Payload, width int) string {
	report := payload.Update
	var b strings.Builder
	title := text(msgSuccessHeader)
	if !report.Verified {
		title = text(msgSuccessUnverified)
	}
	fmt.Fprintf(&b, "%s\n", title)
	b.WriteString(text(msgSuccessWork) + "\n")
	fmt.Fprintf(&b, "  - %s: %s\n", text(msgSuccessBuild), listOrNone(report.Built))
	fmt.Fprintf(&b, "  - %s: %s\n", text(msgSuccessPull), listOrNone(report.Pulled))
	apply := text(msgPlanDefaultRecreate)
	if report.Options.ForceRecreate {
		apply = text(msgPlanForceRecreate)
	}
	fmt.Fprintf(&b, "  - %s:%s\n", text(msgSuccessApply), apply)
	b.WriteString("\n" + text(msgSuccessReadiness) + "\n")
	if len(report.Readiness) == 0 {
		fmt.Fprintf(&b, "  %s\n", text(msgSuccessNone))
	}
	for _, svc := range report.Readiness {
		fmt.Fprintf(&b, "  - %s: %s (%s)\n", svc.Service, readinessLabel(svc), readinessDetailText(svc))
	}
	b.WriteString("\n" + text(msgSuccessRecord) + "\n")
	switch report.RecordStatus {
	case RecordRecorded:
		for _, line := range goodVersionSummary(report.GoodVersion) {
			b.WriteString(line + "\n")
		}
		if report.GoodVersion != nil {
			fmt.Fprintf(&b, "  %s\n", text(msgGoodRetentionNote))
		}
	case RecordFailed:
		fmt.Fprintf(&b, "  %s\n", text(msgGoodRecordFailed))
		if strings.TrimSpace(report.RecordDetail) != "" {
			fmt.Fprintf(&b, "  %s\n", report.RecordDetail)
		}
	default:
		fmt.Fprintf(&b, "  %s\n", text(msgSuccessNone))
	}
	if len(report.Notices) > 0 {
		core.WriteSection(&b, text(msgCaution))
		for _, notice := range report.Notices {
			fmt.Fprintf(&b, "  - %s\n", notice)
		}
	}
	b.WriteString("\n" + text(msgSuccessNext) + "\n")
	fmt.Fprintf(&b, "  - %s\n", text(msgSuccessNextStatus))
	fmt.Fprintf(&b, "  - %s\n", text(msgSuccessNextUpdate))
	fmt.Fprintf(&b, "  - %s\n", text(msgSuccessNextRoll))
	return core.NormalizeSections(b.String())
}

func readinessLabel(svc stack.ServiceReadiness) string {
	switch svc.Status {
	case stack.ReadinessHealthy:
		return text(msgRunningPrefix) + text(msgHealthVerified)
	case stack.ReadinessRunningUnverified:
		return text(msgRunningPrefix) + text(msgHealthUnverified)
	case stack.ReadinessUnhealthy:
		return text(msgHealthUnhealthy)
	case stack.ReadinessRestarting:
		return text(msgStateRestarting)
	case stack.ReadinessExited:
		return text(msgStateExited)
	case stack.ReadinessNotStarted:
		return text(msgStateNotStarted)
	case stack.ReadinessNotCreated:
		return text(msgStateMissing)
	case stack.ReadinessTimeout:
		return text(msgStateTimeout)
	default:
		return string(svc.Status)
	}
}

func readinessDetailText(svc stack.ServiceReadiness) string {
	parts := []string{}
	if svc.HealthcheckConfigured {
		parts = append(parts, text(msgHealthcheckConfigured))
	} else {
		parts = append(parts, text(msgHealthcheckNone))
	}
	if svc.Detail != "" {
		parts = append(parts, svc.Detail)
	}
	return strings.Join(parts, " · ")
}

func listOrNone(items []string) string {
	if len(items) == 0 {
		return text(msgSuccessNone)
	}
	return strings.Join(items, ", ")
}
