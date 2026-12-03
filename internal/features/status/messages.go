package status

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Descriptor text is owned by the catalog: the Korean values are byte-identical
// to the literals they replaced. Other copy in this file stays put until the
// feature-copy ticket.
var (
	msgTitle   = i18n.Msg("feature.status.title")
	msgSummary = i18n.Msg("feature.status.summary")
	msgUsage   = core.Usage{Segments: []core.UsageSegment{
		{Literal: "dcraft status [--path <"},
		{Arg: core.UsageArgFolder},
		{Literal: ">] [--json]"},
	}}
)

// Korean user-facing text owned by the status feature.
const (
	msgStageInspect    = i18n.MsgID("feature.status.stage_inspect")
	msgNoBackend       = i18n.MsgID("feature.status.diagnostic.no_backend")
	msgNoBackendAction = i18n.MsgID("feature.status.next_action.no_backend_action")
	msgNoPayload       = i18n.MsgID("feature.status.diagnostic.no_payload")
	msgNoServices      = i18n.MsgID("feature.status.diagnostic.no_services")
	msgUnknownProject  = i18n.MsgID("feature.status.diagnostic.unknown_project")
	msgNone            = i18n.MsgID("feature.status.diagnostic.none")
	msgLocalConnection = i18n.MsgID("feature.status.diagnostic.local_connection")

	msgNoInstances           = i18n.MsgID("feature.status.diagnostic.no_instances")
	msgUnconfigured          = i18n.MsgID("feature.status.diagnostic.unconfigured")
	msgLocalBuild            = i18n.MsgID("feature.status.diagnostic.local_build")
	msgAllInterfaces         = i18n.MsgID("feature.status.diagnostic.all_interfaces")
	msgDynamicPort           = i18n.MsgID("feature.status.diagnostic.dynamic_port")
	msgConfiguredPort        = i18n.MsgID("feature.status.diagnostic.configured_port")
	msgNoHealthcheck         = i18n.MsgID("feature.status.diagnostic.no_healthcheck")
	msgHealthcheckConfigured = i18n.MsgID("feature.status.diagnostic.healthcheck_configured")
	msgHealthMissing         = i18n.MsgID("feature.status.diagnostic.health_missing")
	msgHealthStarting        = i18n.MsgID("feature.status.diagnostic.health_starting")
	msgHealthyVerified       = i18n.MsgID("feature.status.diagnostic.healthy_verified")
	msgHealthyUnverified     = i18n.MsgID("feature.status.diagnostic.healthy_unverified")
	msgHealthUnhealthy       = i18n.MsgID("feature.status.diagnostic.health_unhealthy")

	// Detail reasons for an unverified running service. They reuse the column's
	// own words so the detail screen has one vocabulary.
	msgHealthReasonNoCheck  = i18n.MsgID("feature.status.diagnostic.health_reason_no_check")
	msgHealthReasonStarting = i18n.MsgID("feature.status.diagnostic.health_reason_starting")
	msgHealthReasonPartial  = i18n.MsgID("feature.status.diagnostic.health_reason_partial")

	msgGuideRefreshInteractive = i18n.MsgID("feature.status.diagnostic.guide_refresh_interactive")
	msgGuidePending            = i18n.MsgID("feature.status.diagnostic.guide_pending")
	msgGuideSecrets            = i18n.MsgID("feature.status.diagnostic.guide_secrets")

	// State and health wording comes from internal/stack/present, the single
	// mapping the TUI surfaces share; this file keeps only the status
	// document's own labels. The summary badges are the document's counts, not
	// the CLI's sentence form.
	msgBadgeServices   = i18n.MsgID("feature.status.diagnostic.badge_services")
	msgBadgeRunning    = i18n.MsgID("feature.status.diagnostic.badge_running")
	msgBadgeInstances  = i18n.MsgID("feature.status.diagnostic.badge_instances")
	msgBadgeUnhealthy  = i18n.MsgID("feature.status.diagnostic.badge_unhealthy")
	msgBadgeUnverified = i18n.MsgID("feature.status.diagnostic.badge_unverified")
	msgBadgeStopped    = i18n.MsgID("feature.status.diagnostic.badge_stopped")
	msgBadgeNotCreated = i18n.MsgID("feature.status.diagnostic.badge_not_created")

	msgPairObserved    = i18n.MsgID("feature.status.diagnostic.pair_observed")
	msgPairComposeFile = i18n.MsgID("feature.status.diagnostic.pair_compose_file")
	msgPairProject     = i18n.MsgID("feature.status.diagnostic.pair_project")
	msgColumnService   = i18n.MsgID("feature.status.diagnostic.column_service")
	msgColumnState     = i18n.MsgID("feature.status.diagnostic.column_state")
	msgColumnInstances = i18n.MsgID("feature.status.diagnostic.column_instances")
	msgColumnHealth    = i18n.MsgID("feature.status.diagnostic.column_health")
	msgColumnImage     = i18n.MsgID("feature.status.diagnostic.column_image")
	msgColumnPort      = i18n.MsgID("feature.status.diagnostic.column_port")
	msgEmptyStack      = i18n.MsgID("feature.status.diagnostic.empty_stack")
	msgNoPort          = i18n.MsgID("feature.status.diagnostic.no_port")

	msgEmptyBadge = i18n.MsgID("feature.status.diagnostic.empty_badge")
)
