package restore

import "github.com/rootmyself/dcraft/internal/i18n"

// User-facing text owned by the image restore path (#64). The same tone rules
// as the rest of the feature apply: fragments, no formal sentence endings.
const (
	msgImageStageSelect = i18n.MsgID("domain.restore.diagnostic.image_stage_select")
	msgImageStageLoad   = i18n.MsgID("domain.restore.diagnostic.image_stage_load")
	msgImageStageTag    = i18n.MsgID("domain.restore.diagnostic.image_stage_tag")
	msgImageStageVerify = i18n.MsgID("domain.restore.diagnostic.image_stage_verify")

	msgImageConflict       = i18n.MsgID("domain.restore.diagnostic.image_conflict")
	msgImageConflictTags   = i18n.MsgID("domain.restore.diagnostic.image_conflict_tags")
	msgImageConflictAction = i18n.MsgID("domain.restore.next_action.image_conflict_action")

	msgImageFlagVolume       = i18n.MsgID("domain.restore.diagnostic.image_flag_volume")
	msgImageFlagBind         = i18n.MsgID("domain.restore.diagnostic.image_flag_bind")
	msgImageFlagReplaceImage = i18n.MsgID("domain.restore.diagnostic.image_flag_replace_image")
	msgImageFlagPathMismatch = i18n.MsgID("domain.restore.diagnostic.image_flag_path_mismatch")
	msgImageFlagAction       = i18n.MsgID("domain.restore.next_action.image_flag_action")

	msgImageLoadFailed       = i18n.MsgID("domain.restore.diagnostic.image_load_failed")
	msgImageLoadFailedAction = i18n.MsgID("domain.restore.next_action.image_load_failed_action")

	msgImageTagFailed        = i18n.MsgID("domain.restore.diagnostic.image_tag_failed")
	msgImageTagFailedAction  = i18n.MsgID("domain.restore.next_action.image_tag_failed_action")
	msgImageLoadedTagMissing = i18n.MsgID("domain.restore.diagnostic.image_loaded_tag_missing")

	msgCanceledImageLoaded = i18n.MsgID("domain.restore.diagnostic.canceled_image_loaded")
	msgCanceledImageNoLoad = i18n.MsgID("domain.restore.diagnostic.canceled_image_no_load")

	msgImageVerifyFailed       = i18n.MsgID("domain.restore.diagnostic.image_verify_failed")
	msgImageVerifyFailedAction = i18n.MsgID("domain.restore.next_action.image_verify_failed_action")

	msgImageInspectFailed       = i18n.MsgID("domain.restore.diagnostic.image_inspect_failed")
	msgImageInspectFailedAction = i18n.MsgID("domain.restore.next_action.image_inspect_failed_action")

	msgImageNoSafety      = i18n.MsgID("domain.restore.diagnostic.image_no_safety")
	msgImageNoStop        = i18n.MsgID("domain.restore.diagnostic.image_no_stop")
	msgImageNoAutoUp      = i18n.MsgID("domain.restore.diagnostic.image_no_auto_up")
	msgImageNoDelete      = i18n.MsgID("domain.restore.diagnostic.image_no_delete")
	msgImageRegistryLimit = i18n.MsgID("domain.restore.diagnostic.image_registry_limit")

	msgImagePreviewHeader    = i18n.MsgID("domain.restore.diagnostic.image_preview_header")
	msgImagePreviewIdentity  = i18n.MsgID("domain.restore.diagnostic.image_preview_identity")
	msgImagePreviewRefs      = i18n.MsgID("domain.restore.diagnostic.image_preview_refs")
	msgImagePreviewSize      = i18n.MsgID("domain.restore.diagnostic.image_preview_size")
	msgImagePreviewSource    = i18n.MsgID("domain.restore.diagnostic.image_preview_source")
	msgImagePreviewReplaces  = i18n.MsgID("domain.restore.diagnostic.image_preview_replaces")
	msgImagePreviewCrossProj = i18n.MsgID("domain.restore.diagnostic.image_preview_cross_proj")
	msgImagePreviewExisting  = i18n.MsgID("domain.restore.diagnostic.image_preview_existing")
	msgImagePreviewMissing   = i18n.MsgID("domain.restore.diagnostic.image_preview_missing")
	msgImagePreviewSteps     = i18n.MsgID("domain.restore.diagnostic.image_preview_steps")

	msgImageDoneHeader  = i18n.MsgID("domain.restore.diagnostic.image_done_header")
	msgImageDoneLoaded  = i18n.MsgID("domain.restore.diagnostic.image_done_loaded")
	msgImageDoneTags    = i18n.MsgID("domain.restore.diagnostic.image_done_tags")
	msgImageDoneService = i18n.MsgID("domain.restore.diagnostic.image_done_service")
	msgImageDoneNext    = i18n.MsgID("domain.restore.diagnostic.image_done_next")
)
