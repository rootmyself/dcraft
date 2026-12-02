package generators

import "github.com/rootmyself/dcraft/internal/i18n"

// Layout validation text. The generator features resolve it in the language
// the run started in, so a rejected path reads the same in the CLI and the
// wizard.
const (
	msgLayoutProject       = i18n.MsgID("script.layout.diagnostic.project")
	msgLayoutDestMissing   = i18n.MsgID("script.layout.diagnostic.dest_missing")
	msgLayoutOutputMissing = i18n.MsgID("script.layout.diagnostic.output_missing")
	msgLayoutDestControl   = i18n.MsgID("script.layout.diagnostic.dest_control")
	msgLayoutOutputControl = i18n.MsgID("script.layout.diagnostic.output_control")
	msgLayoutDestGit       = i18n.MsgID("script.layout.diagnostic.dest_git")
	msgLayoutOutputGit     = i18n.MsgID("script.layout.diagnostic.output_git")
	msgLayoutDestResolve   = i18n.MsgID("script.layout.diagnostic.dest_resolve")
	msgLayoutOutputResolve = i18n.MsgID("script.layout.diagnostic.output_resolve")
	msgLayoutDestOutside   = i18n.MsgID("script.layout.diagnostic.dest_outside")
	msgLayoutOutputOutside = i18n.MsgID("script.layout.diagnostic.output_outside")
	msgLayoutDestProject   = i18n.MsgID("script.layout.diagnostic.dest_project")
	msgLayoutOutputInDest  = i18n.MsgID("script.layout.diagnostic.output_in_dest")
	msgLayoutDestScriptDir = i18n.MsgID("script.layout.diagnostic.dest_script_dir")
	msgLayoutOutputSymlink = i18n.MsgID("script.layout.diagnostic.output_symlink")
	msgLayoutOutputDir     = i18n.MsgID("script.layout.diagnostic.output_dir")
	msgLayoutOutputSpecial = i18n.MsgID("script.layout.diagnostic.output_special")
	msgLayoutDestNotDir    = i18n.MsgID("script.layout.diagnostic.dest_not_dir")
	msgLayoutOutputRel     = i18n.MsgID("script.layout.diagnostic.output_rel")
)
