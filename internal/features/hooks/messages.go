package hooks

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text for the hooks command. Command names and machine
// values stay English.
// Descriptor and wizard text is owned by the catalog; the Korean values are
// byte-identical to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.hooks.title")
	msgSummary = i18n.Msg("feature.hooks.summary")
	// Menu labels. The group heading owns the generated-script features that
	// declare it as Parent; this feature's own entry is the "custom" child that
	// registers a script the project already has.
	msgMenuGroup         = i18n.Msg("feature.hooks.menu.group.label")
	msgMenuGroupSummary  = i18n.Msg("feature.hooks.menu.group.summary")
	msgMenuCustom        = i18n.Msg("feature.hooks.menu.run.label")
	msgMenuCustomSummary = i18n.Msg("feature.hooks.menu.run.summary")
	msgUsage             = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft hooks [--list|--add|--remove] [--stage pre|post] [--script "},
			{Arg: core.UsageArgPath},
			{Literal: "]\n\n"},
		},
		Note: i18n.Msg("feature.hooks.usage.note"),
	}

	msgFlagList   = i18n.Msg("feature.hooks.flag.list.usage")
	msgFlagAdd    = i18n.Msg("feature.hooks.flag.add.usage")
	msgFlagRemove = i18n.Msg("feature.hooks.flag.remove.usage")
	msgFlagStage  = i18n.Msg("feature.hooks.flag.stage.usage")
	msgFlagScript = i18n.Msg("feature.hooks.flag.script.usage")

	msgWizardTitle        = i18n.Msg("feature.hooks.wizard.title")
	msgWizardActionTitle  = i18n.Msg("feature.hooks.wizard.action.title")
	msgWizardActionPrompt = i18n.Msg("feature.hooks.wizard.action.prompt")
	msgWizardAddLabel     = i18n.Msg("feature.hooks.wizard.action.add")
	msgWizardRemoveLabel  = i18n.Msg("feature.hooks.wizard.action.remove")
	msgWizardStageTitle   = i18n.Msg("feature.hooks.wizard.stage.title")
	msgWizardStagePrompt  = i18n.Msg("feature.hooks.wizard.stage.prompt")
	msgWizardPreLabel     = i18n.Msg("feature.hooks.wizard.stage.pre")
	msgWizardPostLabel    = i18n.Msg("feature.hooks.wizard.stage.post")
	msgWizardScriptTitle  = i18n.Msg("feature.hooks.wizard.script.title")
	msgWizardScriptPrompt = i18n.Msg("feature.hooks.wizard.script.prompt")
	msgWizardScriptHint   = i18n.Msg("feature.hooks.wizard.script.hint")
)

const (
	msgStageRegister = "등록 저장"
	msgStageRemove   = "등록 제거"
	msgStageList     = "등록 확인"

	msgActionConflict  = "한 번에 하나의 동작만 지정: --list, --add, --remove"
	msgMissingInput    = "필요한 입력이 없음: %s"
	msgUnknownStage    = "지원하지 않는 실행 시점: %s (pre 또는 post)"
	msgNoService       = "스크립트 등록 연결이 준비되지 않았음."
	msgNoServiceAction = "dcraft를 다시 빌드하거나 설치한 뒤 실행."
	msgInputActionOne  = "dcraft hooks --help로 입력 형식 확인."
	msgInputActionTwo  = "경로와 실행 시점(pre/post)을 확인."

	msgAdded        = "스크립트 등록. 등록과 신뢰 승인은 별개이며 다음 up/update에서 경로·시점·내용 식별자를 확인한 뒤 승인 필요."
	msgRemoved      = "스크립트 등록 제거."
	msgNoHooks      = "등록된 호스트 스크립트가 없음. up/update는 스크립트를 실행하지 않음."
	msgTrustPending = "아직 승인되지 않았거나 내용이 바뀐 스크립트가 있음. up/update 전에 별도 스크립트 신뢰 승인이 필요."
	msgDisclosure   = "호스트 스크립트는 up/update에서만 실행됨. 사용자 권한으로 프로젝트 폴더에서 실행되며 dcraft는 샌드박싱하거나 자동으로 되돌리지 않음."

	msgWizardPreviewTitle = "등록 적용 확인"

	msgWizardWorkdirPrefix = "실행 위치: "
	msgWizardWorkdir       = "프로젝트 폴더"
	msgWizardMissing       = "스크립트 파일 찾지 못함: %s"
	msgWizardDirectory     = "스크립트 경로가 폴더: %s"
	msgWizardNotExecutable = "실행 권한이 없음. 등록할 수는 있지만 실행 전에 chmod +x가 필요."
	msgWizardNotRegistered = "등록된 스크립트 찾지 못함: %s (%s)"
	msgPartialScripts      = "%d개 저장한 뒤 실패: %s. 저장된 항목은 그대로 남음."

	msgStagePreLabel  = "사전 (up/update 전)"
	msgStagePostLabel = "사후 (up/update 후)"

	msgPresentConfig     = "설정 파일"
	msgPresentAction     = "동작"
	msgPresentActionList = "목록 확인"
	msgPresentList       = "등록된 스크립트:"
	msgPresentEffective  = "실제 경로"
	msgPresentContent    = "내용 식별자"
	msgPresentTrust      = "신뢰 상태"
	msgPresentProblem    = "문제"
	msgTrustTrusted      = "승인됨"
	msgTrustChanged      = "내용 변경됨 — 새 승인 필요"
	msgTrustNeeded       = "새 승인 필요"
	msgTrustUnavailable  = "실행할 수 없음"
)
