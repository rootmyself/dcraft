package selector

import "github.com/rootmyself/dcraft/internal/i18n"

// Korean user-facing text for explicit service/instance selection. Command
// names, flag names and machine categories stay English.
const (
	msgUnknownService          = i18n.MsgID("domain.selector.diagnostic.service_unknown")
	msgAvailableServices       = i18n.MsgID("domain.selector.diagnostic.available_services")
	msgUnknownServiceActionOne = i18n.MsgID("domain.selector.next_action.unknown_service_status")
	msgUnknownServiceActionTwo = i18n.MsgID("domain.selector.next_action.unknown_service_name")

	msgInstanceOutOfRange = i18n.MsgID("domain.selector.diagnostic.instance_out_of_range")
	msgInstanceActionOne  = i18n.MsgID("domain.selector.next_action.instance_zero_based")
	msgInstanceActionTwo  = i18n.MsgID("domain.selector.next_action.instance_status")

	msgInstanceListHeader = i18n.MsgID("domain.selector.instance_list_header")
	msgNoInstances        = i18n.MsgID("domain.selector.no_instances")

	msgServiceRequired          = i18n.MsgID("domain.selector.diagnostic.service_required")
	msgMultipleServices         = i18n.MsgID("domain.selector.diagnostic.multiple_services")
	msgServiceRequiredActionOne = i18n.MsgID("domain.selector.next_action.service_required_exec")
	msgServiceRequiredActionTwo = i18n.MsgID("domain.selector.next_action.service_required_logs")

	msgServiceNotRunning     = i18n.MsgID("domain.selector.diagnostic.service_not_running")
	msgChosenInstanceStopped = i18n.MsgID("domain.selector.diagnostic.instance_stopped")
	msgStoppedActionOne      = i18n.MsgID("domain.selector.next_action.stopped_start")
	msgStoppedActionTwo      = i18n.MsgID("domain.selector.next_action.stopped_status")

	msgInstanceAmbiguous      = i18n.MsgID("domain.selector.diagnostic.instance_ambiguous")
	msgExitAmbiguousActionOne = i18n.MsgID("domain.selector.next_action.instance_ambiguous_exec")

	msgIndexNeedsOneService          = i18n.MsgID("domain.selector.diagnostic.index_needs_one_service")
	msgIndexNeedsOneServiceActionOne = i18n.MsgID("domain.selector.next_action.index_needs_one_logs")
	msgIndexNeedsOneServiceActionTwo = i18n.MsgID("domain.selector.next_action.index_needs_one_status")
)
