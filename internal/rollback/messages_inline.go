package rollback

import "github.com/rootmyself/dcraft/internal/i18n"

// Inline copy lifted out of the implementation so every line has a catalog
// key.
const (
	msgOwnerEnvironment           = i18n.MsgID("domain.rollback.inline.ownerenvironment")
	msgBusyHolder                 = i18n.MsgID("domain.rollback.inline.busyholder")
	msgProjectNameMismatch        = i18n.MsgID("domain.rollback.inline.projectnamemismatch")
	msgServiceNotRecorded         = i18n.MsgID("domain.rollback.inline.servicenotrecorded")
	msgDetailNotFolder            = i18n.MsgID("domain.rollback.inline.detailnotfolder")
	msgDetailCompose              = i18n.MsgID("domain.rollback.inline.detailcompose")
	msgDetailEnv                  = i18n.MsgID("domain.rollback.inline.detailenv")
	msgDetailSecretNoName         = i18n.MsgID("domain.rollback.inline.detailsecretnoname")
	msgDetailSecretStage          = i18n.MsgID("domain.rollback.inline.detailsecretstage")
	msgDetailEnvMissing           = i18n.MsgID("domain.rollback.inline.detailenvmissing")
	msgDetailFileMissing          = i18n.MsgID("domain.rollback.inline.detailfilemissing")
	msgDetailAWS                  = i18n.MsgID("domain.rollback.inline.detailaws")
	msgDetailUnsupportedSource    = i18n.MsgID("domain.rollback.inline.detailunsupportedsource")
	msgAWSUnavailable             = i18n.MsgID("domain.rollback.inline.awsunavailable")
	msgPlanPin                    = i18n.MsgID("domain.rollback.inline.planpin")
	msgCaution                    = i18n.MsgID("domain.rollback.inline.caution")
	msgStateRunningHealthy        = i18n.MsgID("domain.rollback.inline.staterunninghealthy")
	msgStateRunningUnverified     = i18n.MsgID("domain.rollback.inline.staterunningunverified")
	msgStateRunningUnhealthy      = i18n.MsgID("domain.rollback.inline.staterunningunhealthy")
	msgStateExited                = i18n.MsgID("domain.rollback.inline.stateexited")
	msgStateNotStarted            = i18n.MsgID("domain.rollback.inline.statenotstarted")
	msgStateTimeout               = i18n.MsgID("domain.rollback.inline.statetimeout")
	msgStateHealthcheckConfigured = i18n.MsgID("domain.rollback.inline.statehealthcheckconfigured")
	msgStateHealthcheckNone       = i18n.MsgID("domain.rollback.inline.statehealthchecknone")
	msgContainerSummary           = i18n.MsgID("domain.rollback.diagnostic.container_summary")
	msgDetailTarget               = i18n.MsgID("domain.rollback.inline.detail_target")
	msgPlanPinLine                = i18n.MsgID("domain.rollback.inline.plan_pin_line")
)
