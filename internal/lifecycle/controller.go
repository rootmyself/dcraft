// Package lifecycle implements the four flat stack lifecycle commands for
// both interfaces: up, stop, down and restart. It owns automatic project-name
// allocation, local stack ownership identity and same-stack change
// coordination, all through the published core, stack and state boundaries.
//
// It deliberately does not build, pull, check health, run hooks, back up data
// or roll back. Those are later tickets; this package only starts, stops,
// removes and restarts an existing Compose stack.
package lifecycle

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/stack"
	"github.com/rootmyself/dcraft/internal/state"
)

// Action is one lifecycle operation. The values are stable machine data.
type Action string

const (
	ActionUp      Action = "up"
	ActionStop    Action = "stop"
	ActionDown    Action = "down"
	ActionRestart Action = "restart"
)

// Valid reports whether the action is one of the four lifecycle operations.
func (a Action) Valid() bool {
	switch a {
	case ActionUp, ActionStop, ActionDown, ActionRestart:
		return true
	default:
		return false
	}
}

// MsgID returns the catalog key of the action name used in guidance.
func (a Action) MsgID() i18n.MsgID {
	switch a {
	case ActionUp:
		return msgActionUp
	case ActionStop:
		return msgActionStop
	case ActionDown:
		return msgActionDown
	case ActionRestart:
		return msgActionRestart
	default:
		return i18n.MsgID("")
	}
}

// text resolves one lifecycle message through the catalog. Run and the
// presenters pass the catalog the run started in; a nil catalog is only a
// directly constructed object in a test, and i18n.Resolve then uses Korean.
func text(c *i18n.Catalog, id i18n.MsgID, args ...any) string {
	return i18n.Msg(id, args...).String(c)
}

// Stable stage names published for both interfaces and machine consumers.
const (
	StageResolveProject = "resolve_project"
	StageAllocateName   = "allocate_name"
	StageCoordinate     = "coordinate"
	StageObserve        = "observe"
)

// Report is the machine-readable data of a successful lifecycle operation. It
// is published under data.lifecycle. VolumesRemoved is always false: these
// commands never delete data volumes.
type Report struct {
	Action            string          `json:"action"`
	ProjectName       string          `json:"project_name"`
	ProjectNameSource string          `json:"project_name_source"`
	Scope             string          `json:"scope"`
	Services          []string        `json:"services"`
	VolumesRemoved    bool            `json:"volumes_removed"`
	ConfigApplied     bool            `json:"config_applied"`
	State             *stack.Snapshot `json:"state,omitempty"`
	Notices           []string        `json:"notices"`
}

// Payload is the feature result payload. JSON consumers read data.lifecycle.
type Payload struct {
	Lifecycle Report `json:"lifecycle"`
}

// Controller is the shared implementation consumed by all four features.
type Controller struct {
	life     stack.Lifecycle
	identity stack.Identity
	backend  stack.Backend
	store    *state.Store
	clock    core.Clock
	pid      int
}

// New builds the controller. All boundaries are narrow interfaces or the
// per-computer store; the Compose adapter supplies lifecycle, identity and
// inspection.
func New(life stack.Lifecycle, identity stack.Identity, backend stack.Backend, store *state.Store, clock core.Clock) *Controller {
	if clock == nil {
		clock = core.SystemClock{}
	}
	return &Controller{
		life: life, identity: identity, backend: backend,
		store: store, clock: clock, pid: os.Getpid(),
	}
}

// Run executes one lifecycle operation. Stages are reported in order:
// resolve_project, coordinate, allocate_name, <action>, observe. The change
// lock is taken before the name claim so a blocked operation changes nothing.
func (c *Controller) Run(ctx context.Context, in core.Invocation, action Action) (Payload, error) {
	cat := in.Catalog
	if cat == nil {
		// A directly constructed controller in a test has no resolved locale;
		// Korean is the migration default and keeps its output identical.
		cat = i18n.NewIn(i18n.LocaleKO)
	}
	if !action.Valid() {
		return Payload{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(cat, msgUnknownAction),
			NextActions: []string{text(cat, msgUnknownActionNext)},
		})
	}
	if c.life == nil || c.identity == nil || c.backend == nil || c.store == nil {
		return Payload{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(cat, msgNoLifecycle),
			NextActions: []string{text(cat, msgNoLifecycleNext)},
		})
	}
	clock := c.clock
	if in.Clock != nil {
		clock = in.Clock
	}
	target := in.Target
	var notices []string

	services, err := normalizeServices(in.Services, cat)
	if err != nil {
		return Payload{}, err
	}
	if action == ActionDown && len(services) > 0 {
		return Payload{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(cat, msgDownIsProjectWide),
			NextActions: []string{text(cat, msgDownIsProjectWideNext)},
		})
	}

	declared := ""
	declaredSource := state.NameSource("")
	base := ""
	var allocation state.NameAllocation

	err = core.RunStage(in.Reporter, StageResolveProject, text(cat, msgStageResolveProject), func() error {
		cfg, err := c.identity.ConfigInfo(ctx, target)
		if err != nil {
			return err
		}
		if err := validateServices(services, cfg.Services, cat); err != nil {
			return err
		}
		explicit := strings.TrimSpace(target.ProjectName) != ""
		if explicit {
			declared = cfg.EffectiveName
			if declared == "" {
				declared = strings.TrimSpace(target.ProjectName)
			}
			declaredSource = state.NameSourceExplicit
			return nil
		}
		derived, err := c.identity.DerivedProjectName(ctx, target)
		if err != nil {
			return err
		}
		base = derived
		// Compose reports a resolved name even when the folder default was
		// used. A name that differs from Compose's own derived default was
		// declared by the user or environment and must be honored.
		if cfg.EffectiveName != "" && cfg.EffectiveName != derived {
			declared = cfg.EffectiveName
			declaredSource = state.NameSourceConfigured
		}
		return nil
	})
	if err != nil {
		return Payload{}, err
	}

	// The change lock comes before the name claim. The lock key is already
	// known (project folder + environment), so a blocked operation fails as
	// stack_busy without persisting a rename claim that the next run would
	// adopt as a second project.
	var lock *state.StackLock
	err = core.RunStage(in.Reporter, StageCoordinate, text(cat, msgStageCoordinate), func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		var err error
		lock, err = c.store.AcquireStackLock(ctx, target, state.LockHolder{
			Action: string(action), PID: c.pid, StartedAt: clock.Now(),
		})
		if err == nil {
			return nil
		}
		var busy *state.BusyError
		if errors.As(err, &busy) {
			return core.Fail(busyDiagnostic(busy, cat))
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return err
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return core.FailCause(err, stateFailedDiagnostic(err, cat))
	})
	if err != nil {
		return Payload{}, err
	}
	defer func() { _ = lock.Release() }()

	err = core.RunStage(in.Reporter, StageAllocateName, text(cat, msgStageAllocateName), func() error {
		projects, err := c.identity.Projects(ctx)
		if err != nil {
			return err
		}
		external := make([]state.ExternalProject, 0, len(projects))
		for _, p := range projects {
			external = append(external, state.ExternalProject{Name: p.Name, ProjectDir: p.ProjectDir})
		}
		allocation, err = c.store.AllocateName(ctx, state.NameRequest{
			Target:         target,
			DeclaredName:   declared,
			DeclaredSource: declaredSource,
			BaseName:       base,
			External:       external,
		})
		if err != nil {
			return translateNameError(err, target, cat)
		}
		if allocation.PreviousName != "" && allocation.PreviousName != allocation.Name {
			notices = append(notices, text(cat, msgRenameNotice, allocation.PreviousName, allocation.Name))
		}
		return nil
	})
	if err != nil {
		return Payload{}, err
	}

	opTarget := target
	opTarget.ProjectName = allocation.Name

	actionTitle := stageTitle(action, cat)
	var opResult stack.OpResult
	err = core.RunStage(in.Reporter, string(action), actionTitle, func() error {
		var callErr error
		switch action {
		case ActionUp:
			// A caller that asked for progress gets the operation's own tool
			// output while it runs. A backend without the optional capability
			// keeps capture-only behavior, so no interface loses its result.
			if in.IO.Progress != nil {
				if streaming, ok := c.life.(stack.ProgressLifecycle); ok {
					opResult, callErr = streaming.UpProgress(ctx, opTarget, services, in.IO.Progress)
					break
				}
			}
			opResult, callErr = c.life.Up(ctx, opTarget, services)
		case ActionStop:
			opResult, callErr = c.life.Stop(ctx, opTarget, services)
		case ActionDown:
			opResult, callErr = c.life.Down(ctx, opTarget)
		case ActionRestart:
			opResult, callErr = c.life.Restart(ctx, opTarget, services)
		}
		if callErr == nil {
			return nil
		}
		if ctx.Err() != nil || errors.Is(callErr, context.Canceled) || errors.Is(callErr, context.DeadlineExceeded) {
			return callErr
		}
		return core.FailCause(callErr, c.failureDiagnostic(ctx, opTarget, action, opResult, callErr, cat))
	})
	if err != nil {
		return Payload{}, err
	}
	notices = append(notices, opResult.Notices...)

	var snapshot *stack.Snapshot
	observeErr := core.RunStage(in.Reporter, StageObserve, text(cat, msgStageObserve), func() error {
		snap, inspectErr := c.backend.Inspect(ctx, opTarget)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if inspectErr != nil {
			notices = append(notices, text(cat, msgObserveFailed))
			return inspectErr
		}
		snapshot = &snap
		return nil
	})
	if observeErr != nil {
		if ctx.Err() != nil || errors.Is(observeErr, context.Canceled) || errors.Is(observeErr, context.DeadlineExceeded) {
			return Payload{}, observeErr
		}
		// The stack change already happened; a failed observation is one
		// failed stage plus a notice, not a false operation failure.
	}

	scope := "stack"
	selected := []string{}
	if len(services) > 0 {
		scope = "services"
		selected = append(selected, services...)
	}
	if notices == nil {
		notices = []string{}
	}
	return Payload{Lifecycle: Report{
		Action:            string(action),
		ProjectName:       allocation.Name,
		ProjectNameSource: string(allocation.Source),
		Scope:             scope,
		Services:          selected,
		VolumesRemoved:    false,
		ConfigApplied:     action == ActionUp,
		State:             snapshot,
		Notices:           notices,
	}}, nil
}

func normalizeServices(raw []string, cat *i18n.Catalog) ([]string, error) {
	out := make([]string, 0, len(raw))
	seen := map[string]bool{}
	for _, value := range raw {
		name := strings.TrimSpace(value)
		if name == "" {
			return nil, core.Fail(core.Diagnostic{
				Category:    core.CategoryServiceUnknown,
				Severity:    core.SeverityError,
				Message:     text(cat, msgEmptyService),
				NextActions: []string{text(cat, msgEmptyServiceNext)},
			})
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out, nil
}

func validateServices(selected, configured []string, cat *i18n.Catalog) error {
	if len(selected) == 0 {
		return nil
	}
	known := map[string]bool{}
	for _, name := range configured {
		known[name] = true
	}
	var unknown []string
	for _, name := range selected {
		if !known[name] {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryServiceUnknown,
		Severity:    core.SeverityError,
		Message:     text(cat, msgUnknownService, strings.Join(unknown, ", ")),
		Detail:      text(cat, msgAvailableServices, strings.Join(configured, ", ")),
		NextActions: []string{text(cat, msgUnknownServiceNextOne), text(cat, msgUnknownServiceNextTwo)},
	})
}

func translateNameError(err error, target core.Target, cat *i18n.Catalog) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var conflict *state.NameConflictError
	if errors.As(err, &conflict) {
		return core.Fail(nameConflictDiagnostic(conflict, cat))
	}
	return core.FailCause(err, stateFailedDiagnostic(err, cat))
}

func nameConflictDiagnostic(conflict *state.NameConflictError, cat *i18n.Catalog) core.Diagnostic {
	owner := conflict.OwnerDir
	if conflict.OwnerEnvironment != "" {
		owner += text(cat, msgOwnerEnvironmentSuffix, conflict.OwnerEnvironment)
	}
	if conflict.External {
		owner += text(cat, msgOwnerExternalSuffix)
	}
	diag := core.Diagnostic{
		Category: core.CategoryProjectNameConflict,
		Severity: core.SeverityError,
		Message:  text(cat, msgNameConflict, conflict.Name),
		Detail:   owner,
		NextActions: []string{
			text(cat, msgNameConflictNextOne),
			text(cat, msgNameConflictNextTwo),
			text(cat, msgNameConflictNextThree),
		},
	}
	if conflict.Target.ProjectDir != "" {
		diag.Detail = text(cat, msgOwnerFolders, conflict.Target.ProjectDir, owner)
	}
	return diag
}

func busyDiagnostic(busy *state.BusyError, cat *i18n.Catalog) core.Diagnostic {
	detail := busy.Error()
	if busy.HasHolder && busy.Holder.StartedAt.IsZero() {
		detail = text(cat, msgBusyHolder, busy.Holder.Action, busy.Holder.PID)
	}
	return core.Diagnostic{
		Category:    core.CategoryStackBusy,
		Severity:    core.SeverityError,
		Message:     text(cat, msgStackBusy),
		Detail:      detail,
		NextActions: []string{text(cat, msgStackBusyNextOne), text(cat, msgStackBusyNextTwo)},
	}
}

func stateFailedDiagnostic(err error, cat *i18n.Catalog) core.Diagnostic {
	return core.Diagnostic{
		Category:    core.CategoryStateFailed,
		Severity:    core.SeverityError,
		Message:     text(cat, msgStateFailed),
		Detail:      truncate(err.Error(), 500),
		NextActions: []string{text(cat, msgStateFailedNextOne), text(cat, msgStateFailedNextTwo)},
	}
}

func (c *Controller) failureDiagnostic(ctx context.Context, target core.Target, action Action, result stack.OpResult, cause error, cat *i18n.Catalog) core.Diagnostic {
	output := result.Output
	notices := result.Notices
	stateLine := text(cat, msgStateUnreadable)
	if snap, err := c.backend.Inspect(ctx, target); err == nil && ctx.Err() == nil {
		stateLine = text(cat, msgStateLed, summarizeState(snap, cat))
	}
	detail := strings.TrimSpace(output)
	if detail == "" {
		detail = cause.Error()
	}
	if len(notices) > 0 {
		detail = strings.Join(notices, "\n") + "\n" + detail
	}
	return core.Diagnostic{
		Category:    core.CategoryLifecycleFailed,
		Severity:    core.SeverityError,
		Message:     text(cat, msgLifecycleFailed, text(cat, action.MsgID()), stateLine),
		Detail:      truncate(detail, 800),
		NextActions: recoveryActions(action, cat),
	}
}

func stageTitle(action Action, cat *i18n.Catalog) string {
	switch action {
	case ActionUp:
		return text(cat, msgStageUp)
	case ActionStop:
		return text(cat, msgStageStop)
	case ActionDown:
		return text(cat, msgStageDown)
	case ActionRestart:
		return text(cat, msgStageRestart)
	default:
		return text(cat, msgStageUnknown)
	}
}

func recoveryActions(action Action, cat *i18n.Catalog) []string {
	switch action {
	case ActionUp:
		return []string{text(cat, msgRecoverUpOne), text(cat, msgRecoverUpTwo), text(cat, msgRecoverUpThree)}
	case ActionStop:
		return []string{text(cat, msgRecoverStopOne), text(cat, msgRecoverStopTwo)}
	case ActionDown:
		return []string{text(cat, msgRecoverDownOne), text(cat, msgRecoverDownTwo), text(cat, msgRecoverDownThree)}
	case ActionRestart:
		return []string{text(cat, msgRecoverRestartOne), text(cat, msgRecoverRestartTwo)}
	default:
		return []string{text(cat, msgRecoverGeneric)}
	}
}

func summarizeState(snap stack.Snapshot, cat *i18n.Catalog) string {
	s := snap.Summary
	if s.Services == 0 && s.Instances == 0 {
		return text(cat, msgStateEmpty)
	}
	parts := []string{
		text(cat, msgStateServiceCount, s.Services),
		text(cat, msgStateRunningCount, s.Running),
	}
	if s.Stopped > 0 {
		parts = append(parts, text(cat, msgStateStoppedCount, s.Stopped))
	}
	if s.NotCreated > 0 {
		parts = append(parts, text(cat, msgStateNotCreatedCount, s.NotCreated))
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
	return strings.Join(parts, " · ")
}

func truncate(text string, max int) string {
	text = strings.TrimSpace(text)
	if len(text) <= max {
		return text
	}
	return text[:max] + "…"
}
