package rollback

import (
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/stack"
)

// Present implements core.Presenter for successful rollbacks. It states the
// recorded images that were applied, what the runtime actually reports, and
// what was not restored.
func Present(res core.Result, width int) string {
	payload, ok := payloadFrom(res.Data)
	if !ok {
		return text(msgNoController)
	}
	report := payload.Rollback
	var b strings.Builder
	title := text(msgSuccessHeader)
	if !report.Verified {
		title = text(msgSuccessUnverified)
	}
	fmt.Fprintf(&b, "%s\n", title)
	fmt.Fprintf(&b, "%s: %s\n", text(msgSuccessProject), report.ProjectName)
	fmt.Fprintf(&b, "%s: %s\n", text(msgSuccessFolder), res.Target.ProjectDir)
	if len(report.Files) > 0 {
		fmt.Fprintf(&b, "%s: %s\n", text(msgSuccessFiles), strings.Join(report.Files, ", "))
	}
	if len(report.EnvFiles) > 0 {
		fmt.Fprintf(&b, "%s: %s\n", text(msgSuccessEnvFiles), strings.Join(report.EnvFiles, ", "))
	}
	if len(report.Profiles) > 0 {
		fmt.Fprintf(&b, "%s: %s\n", text(msgSuccessProfiles), strings.Join(report.Profiles, ", "))
	}
	if report.Environment != "" {
		fmt.Fprintf(&b, "%s: %s\n", text(msgSuccessEnv), report.Environment)
	}
	fmt.Fprintf(&b, "%s: %s\n", text(msgSuccessServices), strings.Join(report.Services, ", "))
	b.WriteString("\n" + text(msgPlanImages) + "\n")
	for _, pin := range report.Images {
		fmt.Fprintf(&b, "%s", text(msgPlanPin, pin.Service, pin.ImageID, pin.RetentionTag))
	}
	b.WriteString("\n" + text(msgSuccessReadiness) + "\n")
	if len(report.Readiness) == 0 {
		fmt.Fprintf(&b, "  %s\n", text(msgSuccessNone))
	}
	for _, svc := range report.Readiness {
		fmt.Fprintf(&b, "  - %s: %s (%s)\n", svc.Service, readinessLabel(svc), readinessDetailText(svc))
	}
	b.WriteString("\n" + text(msgSuccessRecord) + "\n")
	fmt.Fprintf(&b, "  %s\n", text(msgSuccessRecordKept))
	if len(report.Notices) > 0 {
		core.WriteSection(&b, text(msgCaution))
		for _, notice := range report.Notices {
			fmt.Fprintf(&b, "  - %s\n", notice)
		}
	}
	b.WriteString("\n" + text(msgSuccessNext) + "\n")
	fmt.Fprintf(&b, "  - %s\n", text(msgSuccessNextStatus))
	fmt.Fprintf(&b, "  - %s\n", text(msgSuccessNextUpdate))
	fmt.Fprintf(&b, "  - %s\n", text(msgSuccessNextData))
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

func readinessLabel(svc stack.ServiceReadiness) string {
	switch svc.Status {
	case stack.ReadinessHealthy:
		return text(msgStateRunningHealthy)
	case stack.ReadinessRunningUnverified:
		return text(msgStateRunningUnverified)
	case stack.ReadinessUnhealthy:
		return text(msgStateRunningUnhealthy)
	case stack.ReadinessRestarting:
		return text(msgStateRestarting)
	case stack.ReadinessExited:
		return text(msgStateExited)
	case stack.ReadinessNotStarted:
		return text(msgStateNotStarted)
	case stack.ReadinessNotCreated:
		return text(msgStateNoContainer)
	case stack.ReadinessTimeout:
		return text(msgStateTimeout)
	default:
		return string(svc.Status)
	}
}

func readinessDetailText(svc stack.ServiceReadiness) string {
	parts := []string{}
	if svc.HealthcheckConfigured {
		parts = append(parts, text(msgStateHealthcheckConfigured))
	} else {
		parts = append(parts, text(msgStateHealthcheckNone))
	}
	if svc.Detail != "" {
		parts = append(parts, svc.Detail)
	}
	return strings.Join(parts, " · ")
}
