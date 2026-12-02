package environments

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text for the environments command. Command names and
// machine values stay English.
// Descriptor and wizard text is owned by the catalog; the Korean values are
// byte-identical to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.environments.title")
	msgSummary = i18n.Msg("feature.environments.summary")
	// The TUI menu offers two entries over this one feature, under one
	// heading. They are menu labels only: each screen keeps its own title.
	msgMenuGroup         = i18n.Msg("feature.environments.menu.group.label")
	msgMenuGroupSummary  = i18n.Msg("feature.environments.menu.group.summary")
	msgMenuCreate        = i18n.Msg("feature.environments.menu.run.label")
	msgMenuCreateSummary = i18n.Msg("feature.environments.menu.run.summary")
	msgMenuSwitch        = i18n.Msg("feature.environments.menu.switch_environment.label")
	msgMenuSwitchSummary = i18n.Msg("feature.environments.menu.switch_environment.summary")
	msgUsage             = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft environments --add --name <"},
			{Arg: core.UsageArgAlias},
			{Literal: "> [--file <"},
			{Arg: core.UsageArgComposeFile},
			{Literal: "> ...] [--env-file <"},
			{Arg: core.UsageArgFile},
			{Literal: "> ...] [--profile <"},
			{Arg: core.UsageArgProfile},
			{Literal: "> ...]\n  dcraft environments --list\n  dcraft environments --remove --name <"},
			{Arg: core.UsageArgAlias},
			{Literal: ">\n\n"},
		},
		Note: i18n.Msg("feature.environments.usage.note"),
	}

	msgFlagAdd    = i18n.Msg("feature.environments.flag.add.usage")
	msgFlagList   = i18n.Msg("feature.environments.flag.list.usage")
	msgFlagRemove = i18n.Msg("feature.environments.flag.remove.usage")
	msgFlagName   = i18n.Msg("feature.environments.flag.name.usage")

	msgWizardTitle          = i18n.Msg("feature.environments.wizard.title")
	msgWizardNameTitle      = i18n.Msg("feature.environments.wizard.name.title")
	msgWizardNamePrompt     = i18n.Msg("feature.environments.wizard.name.prompt")
	msgWizardNameHint       = i18n.Msg("feature.environments.wizard.name.hint")
	msgWizardFilesTitle     = i18n.Msg("feature.environments.wizard.files.title")
	msgWizardFilesPrompt    = i18n.Msg("feature.environments.wizard.files.prompt")
	msgWizardFilesHint      = i18n.Msg("feature.environments.wizard.files.hint")
	msgWizardEnvFilesTitle  = i18n.Msg("feature.environments.wizard.env_files.title")
	msgWizardEnvFilesPrompt = i18n.Msg("feature.environments.wizard.env_files.prompt")
	msgWizardEnvFilesHint   = i18n.Msg("feature.environments.wizard.env_files.hint")
	msgWizardProfilesTitle  = i18n.Msg("feature.environments.wizard.profiles.title")
	msgWizardProfilesPrompt = i18n.Msg("feature.environments.wizard.profiles.prompt")
	msgWizardProfilesHint   = i18n.Msg("feature.environments.wizard.profiles.hint")
)

const (
	msgActionRequired = "동작 명시 필요: --add, --list, --remove"
	msgActionConflict = "한 번에 하나의 동작만 지정: --add, --list, --remove"
	msgMissingName    = "필요한 입력이 없음: --name <별칭>"
	msgStageSave      = "별칭 저장"
	msgStageRemove    = "별칭 제거"
	msgStageList      = "별칭 확인"

	msgInputActionOne = "dcraft environments --help로 입력 형식 확인."
	msgInputActionTwo = "별칭 이름과 Compose 파일·환경 파일 경로 확인."

	msgWizardPreviewTitle   = "실행환경 별칭 저장 확인"
	msgWizardConfigPrefix   = "저장 위치: "
	msgWizardPreviewConfirm = "enter 저장 · left 이전 단계 · esc 취소"
	msgDisclosure           = "주의: 외부 볼륨·bind mount·네트워크·고정 호스트 포트는 실행환경끼리 공유될 수 있음."

	msgPresentTitle     = "실행환경 별칭"
	msgPresentConfig    = "설정 파일"
	msgPresentAdded     = "별칭 저장."
	msgPresentRemoved   = "별칭 제거. 실행 중인 스택과 데이터는 그대로 둠."
	msgPresentListTitle = "등록된 별칭:"
	msgPresentEmpty     = "등록된 실행환경 별칭이 없음. 이 폴더는 표준 Compose 입력 사용."
	msgPresentFiles     = "Compose 파일"
	msgPresentEnvFiles  = "환경 파일"
	msgPresentProfiles  = "프로필"
	msgPresentNone      = "(없음)"
	msgPresentAddHint   = "추가: dcraft environments --add --name <별칭> [--file ...] [--env-file ...] [--profile ...]"
	msgPresentTUIHint   = "대화형 화면에서는 같은 내용을 단계별로 입력하고 저장 전에 미리 볼 수 있음."
	msgPresentLimits    = "실행환경은 Compose 입력과 dcraft 상태·이력을 구분하지만 외부 볼륨·bind mount·네트워크·고정 호스트 포트는 격리하지 않음."
)
