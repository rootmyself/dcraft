package core

import "github.com/rootmyself/dcraft/internal/i18n"

// Message IDs owned by the shared vocabulary of the descriptor contract: the
// four nav headings and the approval kinds. The catalog holds the text, so a
// method returns a key instead of a word (docs/i18n.md §8.3).
const (
	msgSectionInspect = i18n.MsgID("nav.section.inspect")
	msgSectionOperate = i18n.MsgID("nav.section.operate")
	msgSectionData    = i18n.MsgID("nav.section.data")
	msgSectionConfig  = i18n.MsgID("nav.section.config")

	msgApprovalInstall       = i18n.MsgID("approval.install.label")
	msgApprovalScriptTrust   = i18n.MsgID("approval.script_trust.label")
	msgApprovalPreviousGood  = i18n.MsgID("approval.previous_version.label")
	msgApprovalDataRestore   = i18n.MsgID("approval.data_restore.label")
	msgApprovalFileOverwrite = i18n.MsgID("approval.file_overwrite.label")
	msgApprovalExtra         = i18n.MsgID("approval.extra.label")

	msgApprovalRequired        = i18n.MsgID("diagnostic.approval.required")
	msgApprovalRequiredInstall = i18n.MsgID("diagnostic.approval.required.install")
)
