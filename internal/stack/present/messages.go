package present

import "github.com/rootmyself/dcraft/internal/i18n"

// Message IDs for the one mapping from a stack state or health to the word every
// surface draws. The catalog holds the text; this package holds the keys, so the
// status table, the lifecycle table and the service scope table cannot drift
// apart (docs/i18n.md §8.4).
const (
	MsgStateRunning    = i18n.MsgID("stack.state.running")
	MsgStateExited     = i18n.MsgID("stack.state.exited")
	MsgStatePaused     = i18n.MsgID("stack.state.paused")
	MsgStateRestarting = i18n.MsgID("stack.state.restarting")
	MsgStateCreated    = i18n.MsgID("stack.state.created")
	MsgStateNotCreated = i18n.MsgID("stack.state.not_created")
	MsgStateUnknown    = i18n.MsgID("stack.state.unknown")

	MsgHealthHealthy   = i18n.MsgID("stack.health.healthy")
	MsgHealthUnhealthy = i18n.MsgID("stack.health.unhealthy")
	MsgHealthStarting  = i18n.MsgID("stack.health.starting")
	MsgHealthNone      = i18n.MsgID("stack.health.none")
)
