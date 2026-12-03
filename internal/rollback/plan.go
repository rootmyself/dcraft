package rollback

import (
	"context"
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/state"
)

// Plan is the read-only preview of a rollback. It is a step plan, never an
// exact future-state diff.
type Plan struct {
	Text string `json:"text"`
}

// Preview resolves the same record and prechecks as Run but changes nothing: no
// lock, no apply, no record write. Both interfaces show it before the
// independent previous_version approval is collected.
func (c *Controller) Preview(ctx context.Context, in core.Invocation) (Plan, error) {
	if c == nil || c.updater == nil || c.applier == nil || c.identity == nil || c.store == nil {
		return Plan{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(msgNoController),
			NextActions: []string{text(msgNoControllerAct)},
		})
	}
	ls, ok := c.store.(lockStore)
	if !ok {
		return Plan{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(msgNoState),
			NextActions: []string{text(msgNoStateAct)},
		})
	}
	rec, found, err := ls.LoadGoodVersion(in.Target)
	if err != nil {
		return Plan{}, core.FailCause(err, stateFailedDiagnostic(err))
	}
	if !found {
		return Plan{}, core.Fail(noRecordDiagnostic(in.Target))
	}
	if err := validateRecord(rec, in.Target); err != nil {
		return Plan{}, err
	}
	p, err := c.precheck(ctx, in, rec)
	if err != nil {
		return Plan{}, err
	}
	return Plan{Text: planText(rec, p, in.Catalog)}, nil
}

func planText(rec state.GoodVersion, p plan, cat *i18n.Catalog) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", text(msgPlanHeader))
	fmt.Fprintf(&b, "  %s: %s\n", text(msgSuccessFolder), rec.Target.ProjectDir)
	fmt.Fprintf(&b, "  %s: %s\n", text(msgSuccessFiles), strings.Join(rec.Target.Files, ", "))
	if len(rec.Target.EnvFiles) > 0 {
		fmt.Fprintf(&b, "  %s: %s\n", text(msgSuccessEnvFiles), strings.Join(rec.Target.EnvFiles, ", "))
	}
	if len(rec.Target.Profiles) > 0 {
		fmt.Fprintf(&b, "  %s: %s\n", text(msgSuccessProfiles), strings.Join(rec.Target.Profiles, ", "))
	}
	fmt.Fprintf(&b, "  %s: %s\n", text(msgSuccessProject), rec.Target.ProjectName)
	if rec.Target.Environment != "" {
		fmt.Fprintf(&b, "  %s: %s\n", text(msgSuccessEnv), rec.Target.Environment)
	}
	fmt.Fprintf(&b, "  %s: %s\n", text(msgSuccessRecorded), rec.RecordedAt.Format("2006-01-02 15:04:05 MST"))
	fmt.Fprintf(&b, "  %s: %s\n", text(msgSuccessServices), strings.Join(p.services, ", "))
	b.WriteString("  " + text(msgPlanImages) + ":\n")
	for _, pin := range p.pins {
		b.WriteString(text(msgPlanPinLine, pin.Service, pin.ImageID, pin.RetentionTag))
	}
	fmt.Fprintf(&b, "  %s: %s\n", text(msgPlanApply), text(msgPlanApplyValue))
	b.WriteString("  " + text(msgPlanApproval, cat.Text(core.ApprovalPreviousGood.MsgID()), core.ApprovalPreviousGood, "previous_version") + "\n")
	b.WriteString(text(msgPlanInterrupt) + "\n")
	fmt.Fprintf(&b, "  %s: %s\n", text(msgPlanNotRestored), text(msgPlanNotRestoredValue))
	b.WriteString(text(msgPlanRecordNote) + "\n")
	if p.alreadyAtVersion {
		b.WriteString(text(msgPlanRepeatNote) + "\n")
	}
	for _, notice := range p.notices {
		if notice == text(msgSuccessAlready) {
			continue
		}
		b.WriteString("  " + notice + "\n")
	}
	b.WriteString(text(msgPlanDisclaimer))
	return b.String()
}
