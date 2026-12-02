package core

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/rootmyself/dcraft/internal/i18n"
)

const hookOutputLimit = 4000

// prepareHooks is the engine-owned host-script seam. It runs only for features
// that declare a HookScope. The order is fixed: plan + independent trust check,
// pre scripts, re-resolve/re-validate the actual inputs, then the feature. Post
// scripts are handled after verification by runHooksPost.
func (e *Engine) prepareHooks(ctx context.Context, rec *recorder, req Request, desc Descriptor, clock Clock, res *Result, target *Target) (HookPlan, error) {
	if desc.Hooks == HookNone {
		return HookPlan{}, nil
	}
	if e.Hooks == nil {
		return HookPlan{}, Fail(Diagnostic{
			Category:    CategoryInternal,
			Severity:    SeverityError,
			Message:     msgText(e.catalog(), msgHooksNotConfigured),
			Detail:      "hook service is not configured",
			NextActions: []string{msgText(e.catalog(), msgHooksNotConfiguredNext)},
		})
	}
	plan, err := e.Hooks.Plan(ctx, *target)
	if err != nil {
		// Surface a failed pre-hook stage even when planning itself failed,
		// because the main operation must not start.
		_ = RunStage(rec, StageNameHooksPre, msgText(e.catalog(), msgStageHooksPre), func() error { return err })
		return HookPlan{}, err
	}
	if len(plan.Entries) == 0 {
		return plan, nil
	}
	if plan.RequiresApproval {
		approved := false
		if len(req.ApprovedHooks) > 0 {
			if changed := firstUnapprovedChange(req.ApprovedHooks, plan); changed != nil {
				return plan, Fail(Diagnostic{
					Category: CategoryHookContentChanged,
					Severity: SeverityError,
					Message:  msgText(e.catalog(), msgHookContentChanged, changed.Path, changed.Stage),
					Detail:   fmt.Sprintf("approved_sha256=%s current_sha256=%s", changed.ApprovedSHA256, changed.SHA256),
					NextActions: []string{
						msgText(e.catalog(), msgHookContentChangedNextCheck),
						msgText(e.catalog(), msgHookContentChangedNextNoRun),
					},
				})
			}
			approved = true
		} else if HasApproval(req.Approvals, ApprovalScriptTrust) {
			approved = true
		}
		if !approved {
			res.RequiredApproval = ApprovalScriptTrust
			return plan, Fail(hookTrustDiagnostic(plan, e.catalog()))
		}
		if err := e.Hooks.Approve(ctx, *target, plan, clock.Now()); err != nil {
			return plan, err
		}
	}

	pre := hookEntriesForStage(plan, HookStagePre)
	if len(pre) == 0 {
		return plan, nil
	}
	err = RunStage(rec, StageNameHooksPre, msgText(e.catalog(), msgStageHooksPre), func() error {
		return e.runHookEntries(ctx, res, req.Feature, res.OperationID, *target, pre)
	})
	if err != nil {
		return plan, err
	}

	err = RunStage(rec, StageNameRevalidate, msgText(e.catalog(), msgStageRevalidateInput), func() error {
		fresh, warnings, resolveErr := e.resolveFreshTarget(ctx, req, desc)
		if resolveErr != nil {
			return resolveErr
		}
		*target = fresh
		res.Target = fresh
		res.Diagnostics = append(res.Diagnostics, warnings...)

		// A pre-hook may also have changed the hook registrations themselves.
		// Post scripts were approved by content identity; a new or changed
		// post script needs a fresh approval before the main operation starts.
		freshPlan, planErr := e.Hooks.Plan(ctx, *target)
		if planErr != nil {
			return planErr
		}
		if changed := firstChangedPostHook(plan, freshPlan); changed != nil {
			return Fail(Diagnostic{
				Category: CategoryHookContentChanged,
				Severity: SeverityError,
				Message:  msgText(e.catalog(), msgHookPostChanged, changed.Path, changed.Stage),
				Detail:   fmt.Sprintf("approved_sha256=%s current_sha256=%s", changed.ApprovedSHA256, changed.SHA256),
				NextActions: []string{
					msgText(e.catalog(), msgHookPostChangedNextRegister),
					msgText(e.catalog(), msgHookPostChangedNextNoStart),
				},
			})
		}
		plan = freshPlan
		return nil
	})
	if err != nil {
		return plan, err
	}
	return plan, nil
}

// runHooksPost executes post scripts after the operation's work and
// verification succeeded. A failure is reported as a warning and never turns
// the completed work into a failure. It returns true when the caller canceled
// the post stage; the deployment itself already completed.
func (e *Engine) runHooksPost(ctx context.Context, rec *recorder, res *Result, action, operationID string, target Target, entries []HookEntry) (canceled bool) {
	if len(entries) == 0 {
		return false
	}
	err := RunStage(rec, StageNameHooksPost, msgText(e.catalog(), msgStageHooksPost), func() error {
		return e.runHookEntries(ctx, res, action, operationID, target, entries)
	})
	if err == nil {
		return false
	}
	if isCanceled(ctx, err) {
		res.Diagnostics = append(res.Diagnostics, Diagnostic{
			Category: CategoryHookPostFailed,
			Severity: SeverityWarning,
			Message:  msgText(e.catalog(), msgHookPostCanceled),
			Detail:   hookErrorDetail(err),
			NextActions: []string{
				msgText(e.catalog(), msgHookPostCanceledNextStatus),
				msgText(e.catalog(), msgHookPostCanceledNextRerun),
			},
		})
		return true
	}
	diags := failureDiagnostics(err, e.catalog())
	for i := range diags {
		diags[i].Severity = SeverityWarning
		if diags[i].Category != CategoryHookContentChanged {
			diags[i].Category = CategoryHookPostFailed
		}
		if strings.TrimSpace(diags[i].Detail) == "" {
			diags[i].Detail = hookErrorDetail(err)
		}
	}
	res.Diagnostics = append(res.Diagnostics, diags...)
	return false
}

// runHookEntries executes entries sequentially. A hook failure stops the
// stage; later entries are not run and the stage/report says so implicitly by
// naming the failed script.
func (e *Engine) runHookEntries(ctx context.Context, res *Result, action, operationID string, target Target, entries []HookEntry) error {
	for _, entry := range entries {
		exec, err := e.Hooks.Execute(ctx, HookRequest{
			Action:      action,
			OperationID: operationID,
			Target:      target,
			Entry:       entry,
		})
		if err != nil {
			if isCanceled(ctx, err) {
				return err
			}
			var ce *Error
			if errors.As(err, &ce) {
				if strings.TrimSpace(exec.Output) != "" {
					appendHookOutput(res, entry, exec.Output, e.catalog())
				}
				return ce
			}
			return FailCause(err, Diagnostic{
				Category: CategoryHookInvalid,
				Severity: SeverityError,
				Message:  msgText(e.catalog(), msgHookExecFailed, entry.Path, entry.Stage),
				Detail:   errDetail(err),
				NextActions: []string{
					msgText(e.catalog(), msgHookExecFailedNextCheck),
					msgText(e.catalog(), msgHookExecFailedNextNoInterpreter),
				},
			})
		}
		detail := hookExecutionDetail(entry, exec)
		if exec.ExitCode != 0 {
			return Fail(Diagnostic{
				Category: CategoryHookFailed,
				Severity: SeverityError,
				Message:  msgText(e.catalog(), msgHookFailed, hookStageLabel(entry.Stage, e.catalog()), entry.Path, exec.ExitCode),
				Detail:   detail,
				NextActions: []string{
					msgText(e.catalog(), msgHookFailedNextFix),
					msgText(e.catalog(), msgHookFailedNextBlocked),
					msgText(e.catalog(), msgHookFailedNextNoRevert),
				},
			})
		}
		if strings.TrimSpace(exec.Output) != "" {
			appendHookOutput(res, entry, exec.Output, e.catalog())
		}
	}
	return nil
}

func appendHookOutput(res *Result, entry HookEntry, output string, c *i18n.Catalog) {
	output = truncateHookOutput(output)
	if output == "" {
		return
	}
	res.Diagnostics = append(res.Diagnostics, Diagnostic{
		Category: CategoryHookOutput,
		Severity: SeverityInfo,
		Message:  msgText(c, msgHookOutput, entry.Path, entry.Stage),
		Detail:   output,
	})
}

func hookExecutionDetail(entry HookEntry, exec HookExecution) string {
	detail := fmt.Sprintf("path=%s stage=%s sha256=%s exit=%d", entry.Path, entry.Stage, entry.SHA256, exec.ExitCode)
	if output := truncateHookOutput(exec.Output); output != "" {
		detail += "\n" + output
	}
	return detail
}

func hookErrorDetail(err error) string {
	var ce *Error
	if errors.As(err, &ce) && len(ce.Diagnostics) > 0 {
		return ce.Diagnostics[0].Detail
	}
	return errDetail(err)
}

func truncateHookOutput(output string) string {
	output = strings.TrimRight(output, "\n")
	if len(output) > hookOutputLimit {
		output = output[:hookOutputLimit] + "…"
	}
	return output
}

func hookEntriesForStage(plan HookPlan, stage HookStage) []HookEntry {
	var out []HookEntry
	for _, entry := range plan.Entries {
		if entry.Stage == stage {
			out = append(out, entry)
		}
	}
	return out
}

type changedPostHook struct {
	Path           string
	Stage          HookStage
	ApprovedSHA256 string
	SHA256         string
}

// firstUnapprovedChange compares the hook entries the user approved with the
// entries about to run. A new or changed script is returned so the engine can
// refuse to reuse the old approval.
func firstUnapprovedChange(approved []HookEntry, current HookPlan) *changedPostHook {
	old := map[string]string{}
	for _, entry := range approved {
		old[entry.Path+"\x00"+string(entry.Stage)] = entry.SHA256
	}
	for _, entry := range current.Entries {
		sha, ok := old[entry.Path+"\x00"+string(entry.Stage)]
		if !ok || sha != entry.SHA256 {
			return &changedPostHook{Path: entry.Path, Stage: entry.Stage, ApprovedSHA256: sha, SHA256: entry.SHA256}
		}
	}
	return nil
}

func firstChangedPostHook(approved, fresh HookPlan) *changedPostHook {
	old := map[string]string{}
	for _, entry := range approved.Entries {
		if entry.Stage == HookStagePost {
			old[entry.Path] = entry.SHA256
		}
	}
	for _, entry := range fresh.Entries {
		if entry.Stage != HookStagePost {
			continue
		}
		sha, ok := old[entry.Path]
		if !ok || sha != entry.SHA256 {
			return &changedPostHook{Path: entry.Path, Stage: entry.Stage, ApprovedSHA256: sha, SHA256: entry.SHA256}
		}
	}
	return nil
}

func (e *Engine) resolveFreshTarget(ctx context.Context, req Request, desc Descriptor) (Target, []Diagnostic, error) {
	if e.Resolver == nil {
		return Target{}, nil, errors.New("target resolver is not configured")
	}
	cwd, err := e.cwd()
	if err != nil {
		return Target{}, nil, FailCause(err, Diagnostic{
			Category:    CategoryTargetInvalid,
			Severity:    SeverityError,
			Message:     msgText(e.catalog(), msgWorkingDirUnknown),
			NextActions: []string{msgText(e.catalog(), msgWorkingDirAction)},
		})
	}
	targetReq := req.Target
	targetReq.AllowMissingConfiguration = desc.TargetOptional
	return e.Resolver.Resolve(ctx, targetReq, cwd)
}

func hookTrustDiagnostic(plan HookPlan, c *i18n.Catalog) Diagnostic {
	var b strings.Builder
	for _, entry := range plan.Entries {
		if entry.Trusted {
			continue
		}
		state := msgText(c, msgHookStateNew)
		if entry.Changed {
			state = msgText(c, msgHookStateChanged)
		}
		fmt.Fprintf(&b, "- %s: %s (sha256:%s, %s)\n", entry.Stage, entry.Path, entry.SHA256, state)
	}
	return Diagnostic{
		Category: CategoryApprovalRequired,
		Severity: SeverityError,
		Message:  msgText(c, msgHookTrust),
		Detail:   strings.TrimRight(b.String(), "\n"),
		NextActions: []string{
			msgText(c, msgHookTrustNextCheck),
			msgText(c, msgHookTrustNextInteractive),
			msgText(c, msgHookTrustNextSandbox),
		},
	}
}

func hookPlanText(plan HookPlan, c *i18n.Catalog) string {
	if len(plan.Entries) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(msgText(c, msgHookPlanTitle))
	b.WriteString("\n")
	for _, entry := range plan.Entries {
		state := msgText(c, msgHookStateApproved)
		switch {
		case entry.Changed:
			state = msgText(c, msgHookStateChangedAgain)
		case !entry.Trusted:
			state = msgText(c, msgHookStateNewAgain)
		}
		b.WriteString(msgText(c, msgHookPlanEntry, entry.Stage, entry.Path, entry.SHA256, state))
	}
	b.WriteString(msgText(c, msgHookPlanRunner))
	b.WriteString("\n")
	b.WriteString(msgText(c, msgHookPlanNoRevert))
	b.WriteString("\n")
	if plan.RequiresApproval {
		b.WriteString(msgText(c, msgHookPlanApproval))
	}
	return strings.TrimRight(b.String(), "\n")
}

func hookStageLabel(stage HookStage, c *i18n.Catalog) string {
	if stage == HookStagePost {
		return msgText(c, msgHookStagePost)
	}
	return msgText(c, msgHookStagePre)
}

func uniqueApprovals(kinds ...ApprovalKind) []ApprovalKind {
	var out []ApprovalKind
	seen := map[ApprovalKind]bool{}
	for _, kind := range kinds {
		if kind == ApprovalNone || seen[kind] {
			continue
		}
		seen[kind] = true
		out = append(out, kind)
	}
	return out
}
