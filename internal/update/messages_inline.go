package update

import "github.com/rootmyself/dcraft/internal/i18n"

// Inline copy lifted out of the implementation so every line has a catalog
// key.
const (
	msgServiceUnknown        = i18n.MsgID("domain.update.inline.serviceunknown")
	msgAvailableServices     = i18n.MsgID("domain.update.inline.availableservices")
	msgServiceUnknownActOne  = i18n.MsgID("domain.update.inline.serviceunknownactone")
	msgServiceUnknownActTwo  = i18n.MsgID("domain.update.inline.serviceunknownacttwo")
	msgContainerSummary      = i18n.MsgID("domain.update.inline.containersummary")
	msgOwnerEnvironment      = i18n.MsgID("domain.update.inline.ownerenvironment")
	msgOwnerExternal         = i18n.MsgID("domain.update.inline.ownerexternal")
	msgOwnerFolders          = i18n.MsgID("domain.update.inline.ownerfolders")
	msgBusyHolder            = i18n.MsgID("domain.update.inline.busyholder")
	msgCacheNormal           = i18n.MsgID("domain.update.inline.cachenormal")
	msgCacheDisabled         = i18n.MsgID("domain.update.inline.cachedisabled")
	msgPullBase              = i18n.MsgID("domain.update.inline.pullbase")
	msgPlanBuild             = i18n.MsgID("domain.update.inline.planbuild")
	msgPlanAcquire           = i18n.MsgID("domain.update.inline.planacquire")
	msgPlanSkipPull          = i18n.MsgID("domain.update.inline.planskippull")
	msgPlanApply             = i18n.MsgID("domain.update.inline.planapply")
	msgPlanFlag              = i18n.MsgID("domain.update.inline.planflag")
	msgPlanList              = i18n.MsgID("domain.update.inline.planlist")
	msgPlanNoCache           = i18n.MsgID("domain.update.inline.plannocache")
	msgPlanPullBase          = i18n.MsgID("domain.update.inline.planpullbase")
	msgPlanPull              = i18n.MsgID("domain.update.inline.planpull")
	msgPlanForce             = i18n.MsgID("domain.update.inline.planforce")
	msgTimeoutSeconds        = i18n.MsgID("domain.update.inline.timeoutseconds")
	msgYes                   = i18n.MsgID("domain.update.inline.yes")
	msgNo                    = i18n.MsgID("domain.update.inline.no")
	msgCaution               = i18n.MsgID("domain.update.inline.caution")
	msgRunningPrefix         = i18n.MsgID("domain.update.inline.runningprefix")
	msgHealthcheckConfigured = i18n.MsgID("domain.update.inline.healthcheckconfigured")
	msgHealthcheckNone       = i18n.MsgID("domain.update.inline.healthchecknone")
)
