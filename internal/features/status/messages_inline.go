package status

import "github.com/rootmyself/dcraft/internal/i18n"

// Inline copy lifted out of the implementation so every line has a catalog
// key.
const (
	msgHeaderProject             = i18n.MsgID("domain.status.inline.headerproject")
	msgHeaderFolder              = i18n.MsgID("domain.status.inline.headerfolder")
	msgHeaderComposeFiles        = i18n.MsgID("domain.status.inline.headercomposefiles")
	msgHeaderEnvFile             = i18n.MsgID("domain.status.inline.headerenvfile")
	msgHeaderEnvFileAuto         = i18n.MsgID("domain.status.inline.headerenvfileauto")
	msgHeaderProfile             = i18n.MsgID("domain.status.inline.headerprofile")
	msgHeaderEnvironment         = i18n.MsgID("domain.status.inline.headerenvironment")
	msgStateServiceCount         = i18n.MsgID("domain.status.inline.stateservicecount")
	msgStateRunningCount         = i18n.MsgID("domain.status.inline.staterunningcount")
	msgStateInstanceCount        = i18n.MsgID("domain.status.inline.stateinstancecount")
	msgStateHealthyCount         = i18n.MsgID("domain.status.inline.statehealthycount")
	msgStateUnverifiedCount      = i18n.MsgID("domain.status.inline.stateunverifiedcount")
	msgStateUnhealthyCount       = i18n.MsgID("domain.status.inline.stateunhealthycount")
	msgStateStoppedCount         = i18n.MsgID("domain.status.inline.statestoppedcount")
	msgStateNotCreatedCount      = i18n.MsgID("domain.status.inline.statenotcreatedcount")
	msgServiceState              = i18n.MsgID("domain.status.inline.servicestate")
	msgServiceConfig             = i18n.MsgID("domain.status.inline.serviceconfig")
	msgServiceImage              = i18n.MsgID("domain.status.inline.serviceimage")
	msgServiceImageLocal         = i18n.MsgID("domain.status.inline.serviceimagelocal")
	msgServiceInstances          = i18n.MsgID("domain.status.inline.serviceinstances")
	msgServiceConnections        = i18n.MsgID("domain.status.inline.serviceconnections")
	msgServiceConnectionsHeading = i18n.MsgID("domain.status.inline.serviceconnectionsheading")
	msgCompactInstances          = i18n.MsgID("domain.status.inline.compactinstances")
	msgConnectionPrefix          = i18n.MsgID("domain.status.inline.connectionprefix")
	msgExitCode                  = i18n.MsgID("domain.status.inline.exitcode")
	msgNextActionsHeading        = i18n.MsgID("domain.status.inline.nextactionsheading")
)
