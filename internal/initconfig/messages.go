package initconfig

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text owned by the first-run configuration feature.
// Title, Summary and Usage are the Korean registration text consumed by the
// thin feature package.
func Title() i18n.Text   { return msgTitle }
func Summary() i18n.Text { return msgSummary }
func Usage() core.Usage  { return msgUsage }

// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.init.title")
	msgSummary = i18n.Msg("feature.init.summary")
	msgUsage   = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft init --from dockerfile|image ["},
			{Arg: core.UsageArgOption},
			{Literal: "]\n\n"},
		},
		Note: i18n.Msg("feature.init.usage.note"),
	}
)

// Wizard text is owned by the catalog too. The machine option values stay as
// they are; only the labels move.
var (
	msgWizardTitle         = i18n.Msg("feature.init.wizard.title")
	msgWizardModeTitle     = i18n.Msg("feature.init.wizard.mode.title")
	msgWizardModePrompt    = i18n.Msg("feature.init.wizard.mode.prompt")
	msgWizardModeDocker    = i18n.Msg("feature.init.wizard.mode.dockerfile")
	msgWizardModeImage     = i18n.Msg("feature.init.wizard.mode.image")
	msgWizardServiceTitle  = i18n.Msg("feature.init.wizard.service.title")
	msgWizardServicePrompt = i18n.Msg("feature.init.wizard.service.prompt")
	msgWizardServiceHint   = i18n.Msg("feature.init.wizard.service.hint")
	msgWizardContextTitle  = i18n.Msg("feature.init.wizard.context.title")
	msgWizardContextPrompt = i18n.Msg("feature.init.wizard.context.prompt")
	msgWizardContextHint   = i18n.Msg("feature.init.wizard.context.hint")
	msgWizardDockerTitle   = i18n.Msg("feature.init.wizard.dockerfile.title")
	msgWizardDockerPrompt  = i18n.Msg("feature.init.wizard.dockerfile.prompt")
	msgWizardDockerHint    = i18n.Msg("feature.init.wizard.dockerfile.hint")
	msgWizardImageTitle    = i18n.Msg("feature.init.wizard.image.title")
	msgWizardImagePrompt   = i18n.Msg("feature.init.wizard.image.prompt")
	msgWizardImageHint     = i18n.Msg("feature.init.wizard.image.hint")
	msgWizardOutputTitle   = i18n.Msg("feature.init.wizard.output.title")
	msgWizardOutputPrompt  = i18n.Msg("feature.init.wizard.output.prompt")
	msgWizardOutputHint    = i18n.Msg("feature.init.wizard.output.hint")
	msgWizardPortTitle     = i18n.Msg("feature.init.wizard.port.title")
	msgWizardPortPrompt    = i18n.Msg("feature.init.wizard.port.prompt")
	msgWizardPortHint      = i18n.Msg("feature.init.wizard.port.hint")
	msgWizardVolumeTitle   = i18n.Msg("feature.init.wizard.volume.title")
	msgWizardVolumePrompt  = i18n.Msg("feature.init.wizard.volume.prompt")
	msgWizardVolumeHint    = i18n.Msg("feature.init.wizard.volume.hint")
	msgWizardEnvTitle      = i18n.Msg("feature.init.wizard.env.title")
	msgWizardEnvPrompt     = i18n.Msg("feature.init.wizard.env.prompt")
	msgWizardEnvHint       = i18n.Msg("feature.init.wizard.env.hint")
	msgWizardCommandTitle  = i18n.Msg("feature.init.wizard.command.title")
	msgWizardCommandPrompt = i18n.Msg("feature.init.wizard.command.prompt")
	msgWizardCommandHint   = i18n.Msg("feature.init.wizard.command.hint")
	msgWizardRestartTitle  = i18n.Msg("feature.init.wizard.restart.title")
	msgWizardRestartPrompt = i18n.Msg("feature.init.wizard.restart.prompt")
	msgWizardRestartNone   = i18n.Msg("feature.init.wizard.restart.none")
)

const (
	msgStageCollect  = "입력 확인"
	msgStagePreview  = "생성 미리보기"
	msgStageValidate = "Compose 검증"
	msgStageWrite    = "파일 저장"

	msgModeMissing    = "구성 방식 지정 필요."
	msgModeInvalid    = "구성 방식은 dockerfile 또는 image만 사용 가능."
	msgServiceMissing = "서비스 이름 지정 필요."
	msgServiceInvalid = "서비스 이름에 사용할 수 없는 문자가 있음."
	msgImageMissing   = "이미지 방식을 선택했다면 이미지 참조 지정 필요."
	msgImageInvalid   = "이미지 참조 형식이 올바르지 않음."
	msgImageModeOnly  = "이미지 방식에서는 --context와 --dockerfile을 사용하지 않음. 이미지 실행에 필요한 값만 지정."
	msgDockerfileMode = "Dockerfile 방식에서는 --image를 사용하지 않음. 빌드 결과 이름이 필요하면 Compose 파일을 직접 편집."
	msgPortInvalid    = "포트 형식이 올바르지 않음."
	msgVolumeInvalid  = "볼륨 형식이 올바르지 않음."
	msgEnvInvalid     = "환경변수 형식이 올바르지 않음."
	msgRestartInvalid = "restart 값이 올바르지 않음."
	msgOutputInvalid  = "저장 경로가 올바르지 않음."
	msgOutputSymlink  = "저장 경로가 심볼릭 링크. 링크 대상이나 다른 파일을 대신 바꾸지 않음."
	msgOutputDir      = "저장 경로가 폴더. 파일 경로 지정."
	msgOutputParent   = "저장 폴더 찾지 못함. dcraft는 폴더를 새로 만들지 않음."
	msgOutputSpecial  = "저장 경로가 일반 파일이 아님."

	msgContextMissing   = "빌드 컨텍스트 폴더 찾지 못함."
	msgContextNotDir    = "빌드 컨텍스트가 폴더가 아님."
	msgDockerfileMiss   = "Dockerfile 찾지 못함."
	msgDockerfileNotReg = "Dockerfile 경로가 일반 파일이 아님."

	msgExistingConfig    = "이미 Compose 설정이 있어 새 파일을 만들지 않았음."
	msgExistingAction    = "기존 파일을 그대로 사용하려면 dcraft status로 현재 상태 확인."
	msgExistingOverwrite = "덮어쓰려면 --output <기존 파일>과 --approve file_overwrite를 함께 지정."
	msgExistingUntouched = "dcraft는 기존 Compose 파일과 Dockerfile을 수정하지 않았음."

	msgComposeRejected    = "생성한 Compose 내용을 Compose가 거부. 파일을 저장하지 않았음."
	msgComposeRejectedAct = "표시된 Compose 오류의 필드를 수정한 뒤 다시 실행."
	msgComposeNoFile      = "저장된 파일은 없으며 기존 파일도 변경되지 않았음."
	msgComposeMissing     = "Docker Compose 찾지 못함. dcraft init은 생성 내용을 Compose로 검증."
	msgComposeMissingAct  = "Docker Compose를 설치한 뒤 다시 실행하거나 설치를 승인해 dcraft install-compose를 사용."
	msgComposeOutput      = "Compose 검증 결과 해석 실패. 파일을 저장하지 않았음."
	msgComposeServiceMiss = "생성한 서비스가 Compose 검증 결과에 없음. 파일을 저장하지 않았음."
	msgComposeNameMiss    = "Compose가 프로젝트 이름 확인 실패. 파일을 저장하지 않았음."

	msgSaveFailed                 = "Compose 파일 저장 실패."
	msgSaveFailedAct              = "저장 폴더의 권한과 여유 공간 확인. 임시 파일은 정리되며 기존 파일은 저장이 완료되기 전까지 그대로."
	msgDestinationChanged         = "미리보기 후 저장 대상이 바뀌었음. 덮어쓰지 않았음."
	msgDestinationChangedActOne   = "저장 경로의 현재 파일을 확인한 뒤 다시 미리보기."
	msgDestinationChangedActTwo   = "덮어쓰려면 --output <기존 파일>과 --approve file_overwrite를 함께 지정."
	msgDestinationChangedActThree = "새로 생긴 파일은 변경하지 않았음."

	msgToolMissing = "Docker CLI 찾지 못함."
	msgToolAction  = "Docker를 설치한 뒤 다시 실행."

	msgNextCommand = "dcraft up"
	msgNoRun       = "저장은 실행이 아님. dcraft는 저장 후 자동으로 up을 실행하지 않았음."
	msgRunInDir    = "다음 명령은 프로젝트 폴더에서 실행."

	msgNoticeEnvPlain    = "environment 값은 compose.yaml에 평문으로 저장됨. 비밀값은 여기에 입력하지 말고 dcraft secrets 참조 사용."
	msgNoticeExpose      = "Dockerfile의 EXPOSE/CMD는 자동으로 사용하지 않았음. 포트와 명령은 직접 입력한 값만 기록."
	msgNoticeEditable    = "생성된 파일은 일반 Compose 파일. dcraft 없이도 편집하고 실행 가능."
	msgNoticeOutside     = "저장 경로가 프로젝트 폴더 밖. 명시한 경로에만 저장하며 다른 폴더는 건드리지 않음."
	msgNoticeOverwrite   = "기존 파일을 새 내용으로 덮어씀. 이전 내용은 백업되지 않음."
	msgNoticeProjectName = "명시한 -p/--project-name 값은 생성 파일에 기록되지 않음. dcraft 실행 시 같은 값을 지정하거나 자동 이름 배정 사용."
	msgNoticeComposeName = "Compose가 폴더와 저장 위치에서 파생한 프로젝트 이름. dcraft 실행 시 충돌하면 가장 작은 번호 접미사가 붙을 수 있음."

	msgPreviewTitle      = "Compose 파일 미리보기"
	msgPreviewMode       = "방식"
	msgPreviewService    = "서비스"
	msgPreviewPath       = "저장 경로"
	msgPreviewName       = "프로젝트 이름(Compose 파생)"
	msgPreviewContent    = "생성 내용"
	msgPreviewEnd        = "내용 끝"
	msgPreviewCheck      = "검증"
	msgPreviewCreates    = "생성/변경"
	msgPreviewResources  = "예상 리소스"
	msgPreviewNext       = "다음 명령"
	msgPreviewRef        = "참고"
	msgPreviewApproval   = "필요한 승인"
	msgApprovalOverwrite = "파일 덮어쓰기"
	msgPreviewNoSave     = "아직 저장하지 않았음. 저장 여부 확인."
	msgPreviewInDir      = "프로젝트 폴더에서 실행."

	msgWizardExistingNotice = "이미 Compose 설정이 있음: %s. 최초 구성은 기존 파일을 덮어쓰지 않으므로 저장 직전에 거부됨."
	msgWizardRunningNotice  = "이 프로젝트의 스택이 이미 실행 중임."
	msgWizardRestartNo      = "no"
	msgWizardRestartAlways  = "always"
	msgWizardRestartUnless  = "unless-stopped"
	msgWizardRestartFailure = "on-failure"

	msgNoticeOtherExisting = "기존 Compose 파일이 여러 개 있음. 이번에는 선택한 파일만 바꾸며 나머지는 그대로 둠."
	msgNoticeOverride      = "기존 override 파일이 있음: %s. dcraft는 수정하지 않으며 생성 후 Compose가 이 파일을 자동으로 병합."

	msgSaved        = "Compose 파일 저장."
	msgSavedPath    = "저장 경로"
	msgSavedService = "서비스"
	msgSavedCheck   = "검증"
	msgSavedChanged = "변경"
	msgSavedNew     = "새 파일을 만들었음."
	msgSavedReplace = "기존 파일을 덮어썼음."
	msgSavedNoOther = "다른 사용자 파일과 Dockerfile은 수정하지 않았음."

	msgCanceled    = "최초 구성이 중단되었음. 저장 단계가 시작된 뒤라면 대상 파일이 이미 바뀌었을 수 있으므로 내용 확인. 임시 파일은 남지 않음."
	msgCanceledAct = "대상 파일 내용을 확인하고 필요하면 같은 명령을 다시 실행."
)
