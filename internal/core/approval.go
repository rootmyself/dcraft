package core

import (
	"context"

	"github.com/rootmyself/dcraft/internal/i18n"
)

// ApprovalKind identifies a distinct approval that cannot be reused for a
// different kind of risk. The engine refuses to run a feature without the
// matching explicit approval; interactive UIs only collect it.
type ApprovalKind string

const (
	ApprovalNone ApprovalKind = ""
	// ApprovalInstall covers installing a missing Compose distribution.
	ApprovalInstall ApprovalKind = "install"
	// ApprovalScriptTrust covers first execution or changed host scripts.
	ApprovalScriptTrust ApprovalKind = "script_trust"
	// ApprovalPreviousGood covers returning to the previous good deployment.
	ApprovalPreviousGood ApprovalKind = "previous_version"
	// ApprovalDataRestore covers replacing data from a backup.
	ApprovalDataRestore ApprovalKind = "data_restore"
	// ApprovalFileOverwrite covers replacing existing generated files.
	ApprovalFileOverwrite ApprovalKind = "file_overwrite"
	// ApprovalToolUpgrade covers replacing the running dcraft executable with
	// a downloaded release. It is independent from every stack approval.
	ApprovalToolUpgrade ApprovalKind = "tool_upgrade"
)

// MsgID is the message that names this approval in user-facing guidance. The
// caller resolves it through the active catalog; the machine values above stay
// English and are never translated.
func (a ApprovalKind) MsgID() i18n.MsgID {
	switch a {
	case ApprovalInstall:
		return msgApprovalInstall
	case ApprovalScriptTrust:
		return msgApprovalScriptTrust
	case ApprovalPreviousGood:
		return msgApprovalPreviousGood
	case ApprovalDataRestore:
		return msgApprovalDataRestore
	case ApprovalFileOverwrite:
		return msgApprovalFileOverwrite
	case ApprovalToolUpgrade:
		return msgApprovalToolUpgrade
	default:
		return msgApprovalExtra
	}
}

// ConditionalApproval is an optional feature capability for independent
// approvals that are only necessary in some situations (for example replacing
// an existing generated file). The feature inspects the resolved target and its
// options without changing anything; the engine enforces the returned kind
// exactly like Descriptor.Approval, sets Result.RequiredApproval and never runs
// the feature without it. The invocation is built before preflight, so only
// Target, Services, Args, Options, OptionLists, Interactive, IO, JSON, Clock
// and State are populated. A read-only wizard "steps" preview is exempt so the
// interactive flow can show the effect and collect the approval for its
// "apply" run.
//
// A targetless feature may implement this capability, but it must decide from
// Options and other request inputs only: its Target is the zero value, so it
// must not depend on target fields.
type ConditionalApproval interface {
	RequiredApproval(ctx context.Context, in Invocation) (ApprovalKind, error)
}

// HasApproval reports whether the caller supplied the required approval.
func HasApproval(approvals []ApprovalKind, required ApprovalKind) bool {
	if required == ApprovalNone {
		return true
	}
	for _, a := range approvals {
		if a == required {
			return true
		}
	}
	return false
}
