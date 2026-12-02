package composeinstall

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text owned by the Compose install feature. Commands,
// flags, JSON keys and machine values stay English.
// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.install_compose.title")
	msgSummary = i18n.Msg("feature.install_compose.summary")
	msgUsage   = core.Usage{Segments: []core.UsageSegment{{Literal: "dcraft install-compose [--approve install] [--json]"}}}
)

const (
	msgPlanTitle = i18n.MsgID("feature.install_compose.plan.title")

	msgStagePlan     = i18n.MsgID("feature.install_compose.stage.plan")
	msgStageDownload = i18n.MsgID("feature.install_compose.stage.download")
	msgStageVerify   = i18n.MsgID("feature.install_compose.stage.verify")
	msgStageInstall  = i18n.MsgID("feature.install_compose.stage.install")
	msgStageRecheck  = i18n.MsgID("feature.install_compose.stage.recheck")

	msgReleaseUnavailable   = i18n.MsgID("feature.install_compose.diagnostic.release_unavailable")
	msgReleaseAssetMissing  = i18n.MsgID("feature.install_compose.diagnostic.release_asset_missing")
	msgPlatformUnsupported  = i18n.MsgID("feature.install_compose.diagnostic.platform_unsupported")
	msgIntegrityUnavailable = i18n.MsgID("feature.install_compose.diagnostic.integrity_unavailable")
	msgIntegrityConflicting = i18n.MsgID("feature.install_compose.diagnostic.integrity_conflicting")

	msgDownloadFailed    = i18n.MsgID("feature.install_compose.diagnostic.download_failed")
	msgChecksumMismatch  = i18n.MsgID("feature.install_compose.diagnostic.checksum_mismatch")
	msgArtifactInvalid   = i18n.MsgID("feature.install_compose.diagnostic.artifact_invalid")
	msgArtifactArch      = i18n.MsgID("feature.install_compose.diagnostic.artifact_arch")
	msgInstallExists     = i18n.MsgID("feature.install_compose.diagnostic.install_exists")
	msgInstallPermission = i18n.MsgID("feature.install_compose.diagnostic.install_permission")
	msgInstallFailed     = i18n.MsgID("feature.install_compose.diagnostic.install_failed")
	msgRecheckFailed     = i18n.MsgID("feature.install_compose.diagnostic.recheck_failed")
	msgAlreadyAvailable  = i18n.MsgID("feature.install_compose.diagnostic.already_available")
	msgNoDockerCLI       = i18n.MsgID("feature.install_compose.diagnostic.no_docker_cli")

	msgPlanSourceLabel = i18n.MsgID("feature.install_compose.plan.source")
	msgPlanVersion     = i18n.MsgID("feature.install_compose.plan.version")
	msgPlanTarget      = i18n.MsgID("feature.install_compose.plan.target")
	msgPlanPermission  = i18n.MsgID("feature.install_compose.plan.permission")
	msgPlanEffect      = i18n.MsgID("feature.install_compose.plan.effect")
	msgPlanIntegrity   = i18n.MsgID("feature.install_compose.plan.integrity")
	msgPlanNoChange    = i18n.MsgID("feature.install_compose.plan.no_change")

	msgPermissionUserArea = i18n.MsgID("feature.install_compose.note.permission_user_area")
	msgEffectInstall      = i18n.MsgID("feature.install_compose.note.effect_install")
	msgIntegritySHA256    = i18n.MsgID("feature.install_compose.note.integrity_sha256")

	msgStatusInstalled = i18n.MsgID("feature.install_compose.status.installed")
	msgStatusUnchanged = i18n.MsgID("feature.install_compose.status.unchanged")
	msgGuidanceOne     = i18n.MsgID("feature.install_compose.report.guidance_status")
	msgGuidanceTwo     = i18n.MsgID("feature.install_compose.report.guidance_no_sudo")
)

// Manual install guidance used when dcraft refuses to write the plugin.
const (
	msgManualDownload = i18n.MsgID("feature.install_compose.next_action.manual_download")
	msgManualCommand  = i18n.MsgID("feature.install_compose.next_action.manual_command")
	msgManualVerify   = i18n.MsgID("feature.install_compose.next_action.manual_verify")
	msgManualNoSudo   = i18n.MsgID("feature.install_compose.next_action.manual_no_sudo")
)

// Artifact verification guidance.
const (
	msgArtifactRetry        = i18n.MsgID("feature.install_compose.next_action.artifact_retry")
	msgArtifactNotInstalled = i18n.MsgID("feature.install_compose.next_action.artifact_not_installed")
	msgArchCheck            = i18n.MsgID("feature.install_compose.next_action.arch_check")
	msgArchRetry            = i18n.MsgID("feature.install_compose.next_action.arch_retry")
	msgArchNotInstalled     = i18n.MsgID("feature.install_compose.next_action.arch_not_installed")
)

// Install-stage guidance.
const (
	msgDockerCheck           = i18n.MsgID("feature.install_compose.next_action.docker_check")
	msgDockerNoReplace       = i18n.MsgID("feature.install_compose.next_action.docker_no_replace")
	msgPlanIntegrityVerified = i18n.MsgID("feature.install_compose.plan.integrity_verified")
	msgPlanRecheck           = i18n.MsgID("feature.install_compose.plan.recheck")
	msgNetworkRetry          = i18n.MsgID("feature.install_compose.next_action.network_retry")
	msgNetworkNoInstall      = i18n.MsgID("feature.install_compose.next_action.network_no_install")
	msgNetworkManual         = i18n.MsgID("feature.install_compose.next_action.network_manual")
	msgChecksumRetry         = i18n.MsgID("feature.install_compose.next_action.checksum_retry")
	msgChecksumNoInstall     = i18n.MsgID("feature.install_compose.next_action.checksum_no_install")
	msgChecksumCleaned       = i18n.MsgID("feature.install_compose.next_action.checksum_cleaned")
	msgAlreadyStatus         = i18n.MsgID("feature.install_compose.next_action.already_status")
	msgExistsCheck           = i18n.MsgID("feature.install_compose.next_action.exists_check")
	msgExistsUpdate          = i18n.MsgID("feature.install_compose.next_action.exists_update")
	msgExistsNoStandalone    = i18n.MsgID("feature.install_compose.next_action.exists_no_standalone")
	msgPermissionPrefix      = i18n.MsgID("feature.install_compose.next_action.permission_prefix")
	msgPermissionNoSudo      = i18n.MsgID("feature.install_compose.next_action.permission_no_sudo")
	msgPermissionNoChange    = i18n.MsgID("feature.install_compose.next_action.permission_no_change")
	msgInstallRetry          = i18n.MsgID("feature.install_compose.next_action.install_retry")
	msgInstallAtomic         = i18n.MsgID("feature.install_compose.next_action.install_atomic")
	msgInstallManual         = i18n.MsgID("feature.install_compose.next_action.install_manual")
	msgRecheckRun            = i18n.MsgID("feature.install_compose.next_action.recheck_run")
	msgRecheckDockerConfig   = i18n.MsgID("feature.install_compose.next_action.recheck_docker_config")
	msgRecheckPath           = i18n.MsgID("feature.install_compose.next_action.recheck_path")
)

func manualInstallActions(dir string) []string {
	if dir == "" {
		dir = "~/.docker/cli-plugins"
	}
	return []string{
		text(msgManualDownload),
		text(msgManualCommand, dir, dir, dir),
		text(msgManualVerify),
		text(msgManualNoSudo),
	}
}

// Cancellation text specific to the atomic plugin install. The install is
// published with one rename-like operation, so the target is either absent or
// complete; this is what the user needs to know after an interruption.
const (
	msgInstallCanceled          = i18n.MsgID("feature.install_compose.diagnostic.install_canceled")
	msgInstallCanceledActionOne = i18n.MsgID("feature.install_compose.next_action.canceled_check")
	msgInstallCanceledActionTwo = i18n.MsgID("feature.install_compose.next_action.canceled_no_change")
)
