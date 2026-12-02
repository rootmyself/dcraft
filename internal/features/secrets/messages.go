package secrets

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text owned by the secrets feature. Command names, flags,
// phase/delivery/source machine values and JSON keys stay English.
// Descriptor and wizard text is owned by the catalog; the Korean values are
// byte-identical to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.secrets.title")
	msgSummary = i18n.Msg("feature.secrets.summary")
	msgUsage   = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft secrets [--add | --remove | --list] [--json]\n  dcraft secrets --add -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> --phase runtime --delivery environment|file --source env|file --ref <"},
			{Arg: core.UsageArgSecretRef},
			{Literal: "> [--target <"},
			{Arg: core.UsageArgName},
			{Literal: ">]\n  dcraft secrets --add -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> --phase build --source env|file --ref <"},
			{Arg: core.UsageArgSecretRef},
			{Literal: "> [--target <"},
			{Arg: core.UsageArgBuildkitID},
			{Literal: ">]\n  dcraft secrets --add -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> --phase runtime|build --source aws --ref <"},
			{Arg: core.UsageArgSecret},
			{Literal: "> --target <"},
			{Arg: core.UsageArgName},
			{Literal: "> [--field <"},
			{Arg: core.UsageArgFieldPath},
			{Literal: ">] [--region <"},
			{Arg: core.UsageArgRegion},
			{Literal: ">] [--aws-profile <"},
			{Arg: core.UsageArgProfile},
			{Literal: ">]\n  dcraft secrets --remove -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> --delivery environment|file --target <"},
			{Arg: core.UsageArgName},
			{Literal: ">\n  dcraft secrets\n\n"},
		},
		Note: i18n.Msg("feature.secrets.usage.note"),
	}

	msgFlagAdd        = i18n.Msg("feature.secrets.flag.add.usage")
	msgFlagRemove     = i18n.Msg("feature.secrets.flag.remove.usage")
	msgFlagList       = i18n.Msg("feature.secrets.flag.list.usage")
	msgFlagPhase      = i18n.Msg("feature.secrets.flag.phase.usage")
	msgFlagDelivery   = i18n.Msg("feature.secrets.flag.delivery.usage")
	msgFlagSource     = i18n.Msg("feature.secrets.flag.source.usage")
	msgFlagRef        = i18n.Msg("feature.secrets.flag.ref.usage")
	msgFlagTarget     = i18n.Msg("feature.secrets.flag.target.usage")
	msgFlagField      = i18n.Msg("feature.secrets.flag.field.usage")
	msgFlagRegion     = i18n.Msg("feature.secrets.flag.region.usage")
	msgFlagAWSProfile = i18n.Msg("feature.secrets.flag.aws_profile.usage")

	msgWizardTitle          = i18n.Msg("feature.secrets.wizard.title")
	msgWizardServiceTitle   = i18n.Msg("feature.secrets.wizard.service.title")
	msgWizardServicePrompt  = i18n.Msg("feature.secrets.wizard.service.prompt")
	msgWizardPhaseTitle     = i18n.Msg("feature.secrets.wizard.phase.title")
	msgWizardPhasePrompt    = i18n.Msg("feature.secrets.wizard.phase.prompt")
	msgWizardPhaseRuntime   = i18n.Msg("feature.secrets.wizard.phase.runtime")
	msgWizardPhaseBuild     = i18n.Msg("feature.secrets.wizard.phase.build")
	msgWizardDeliveryTitle  = i18n.Msg("feature.secrets.wizard.delivery.title")
	msgWizardDeliveryPrompt = i18n.Msg("feature.secrets.wizard.delivery.prompt")
	msgWizardDeliveryEnv    = i18n.Msg("feature.secrets.wizard.delivery.environment")
	msgWizardDeliveryFile   = i18n.Msg("feature.secrets.wizard.delivery.file")
	msgWizardSourceTitle    = i18n.Msg("feature.secrets.wizard.source.title")
	msgWizardSourcePrompt   = i18n.Msg("feature.secrets.wizard.source.prompt")
	msgWizardSourceEnv      = i18n.Msg("feature.secrets.wizard.source.env")
	msgWizardSourceFile     = i18n.Msg("feature.secrets.wizard.source.file")
	msgWizardSourceAWS      = i18n.Msg("feature.secrets.wizard.source.aws")
	msgWizardRefTitle       = i18n.Msg("feature.secrets.wizard.ref.title")
	msgWizardRefPrompt      = i18n.Msg("feature.secrets.wizard.ref.prompt")
	msgWizardRefHint        = i18n.Msg("feature.secrets.wizard.ref.hint")
	msgWizardTargetTitle    = i18n.Msg("feature.secrets.wizard.target.title")
	msgWizardTargetPrompt   = i18n.Msg("feature.secrets.wizard.target.prompt")
	msgWizardTargetHint     = i18n.Msg("feature.secrets.wizard.target.hint")
	msgWizardFieldTitle     = i18n.Msg("feature.secrets.wizard.field.title")
	msgWizardFieldPrompt    = i18n.Msg("feature.secrets.wizard.field.prompt")
	msgWizardFieldHint      = i18n.Msg("feature.secrets.wizard.field.hint")
	msgWizardRegionTitle    = i18n.Msg("feature.secrets.wizard.region.title")
	msgWizardRegionPrompt   = i18n.Msg("feature.secrets.wizard.region.prompt")
	msgWizardRegionHint     = i18n.Msg("feature.secrets.wizard.region.hint")
	msgWizardProfileTitle   = i18n.Msg("feature.secrets.wizard.profile.title")
	msgWizardProfilePrompt  = i18n.Msg("feature.secrets.wizard.profile.prompt")
	msgWizardProfileHint    = i18n.Msg("feature.secrets.wizard.profile.hint")
)

const (
	msgNoCompose        = "Compose 서비스를 확인할 수 없어 비밀값 참조를 저장하지 않았음."
	msgNoComposeAction  = "Compose 설정과 Docker 상태를 확인한 뒤 다시 실행."
	msgNoServices       = "Compose 설정에 서비스가 없음."
	msgNoServicesAction = "Compose 설정에 서비스를 추가한 뒤 다시 실행."

	msgActionConflict        = "한 번에 하나의 동작만 지정: --add, --remove, --list"
	msgOneService            = "서비스 하나를 -s/--service로 지정."
	msgMissingInput          = "필요한 입력이 없음: %s"
	msgRemoveNeeds           = "참조를 제거하려면 --delivery와 --target을 지정."
	msgRemoveMissing         = "해당 비밀값 참조 찾지 못함: 서비스 %s, %s, 대상 %s"
	msgAdded                 = "비밀값 참조 저장."
	msgRemoved               = "비밀값 참조 제거."
	msgRemovedFileNotice     = "파일 전달 값은 다음 성공적인 dcraft up(서비스 재생성) 또는 dcraft down까지 상태 폴더에 남음. 그래야 실행 중인 컨테이너가 그 사이에도 재시작될 수 있음."
	msgRemovedBuildNotice    = "빌드 시점 비밀값 원본은 다음 성공적인 빌드 또는 dcraft down까지 상태 폴더에 남음. 다음 빌드에서 다시 준비되며 이전 값은 저장·비교하지 않음."
	msgOverrideFailed        = "참조는 저장했지만 dcraft 관리 Compose override 갱신 실패."
	msgBuildModelUnavailable = "빌드 서비스 구성을 확인할 수 없어 빌드 시점 비밀값 참조를 저장하지 않았음."
	msgBuildServiceMissing   = "서비스 '%s'에는 Compose build 설정이 없어 빌드 시점 비밀값 저장 불가."
	msgBuildServiceUnknown   = "서비스를 Compose 빌드 구성에서 찾지 못함: %s"
	msgBuildServiceAction    = "Compose 파일에서 build: 항목이 있는 서비스에만 phase: build 참조 추가."
	msgUnknownServiceAction  = "dcraft status로 현재 Compose 서비스 이름 확인."
	msgOverrideAction        = "다음 dcraft up에서 override를 다시 만들 수 있도록 상태 폴더 권한 확인."

	msgInputActionOne = "dcraft secrets --add -s <서비스> --delivery environment|file --source env|file --ref <참조>"
	msgInputActionTwo = "dcraft secrets로 현재 참조 목록 확인."

	msgPreviewTitle           = "저장할 비밀값 설정"
	msgPreviewService         = "서비스"
	msgPreviewPhase           = "시점"
	msgPreviewDelivery        = "전달"
	msgPreviewSource          = "원본"
	msgPreviewField           = "AWS field"
	msgPreviewRegion          = "AWS 리전"
	msgPreviewProfile         = "AWS profile"
	msgPreviewEffect          = "효과"
	msgPreviewNote            = "dcraft는 해석된 값을 .dcraft.yaml이나 이력에 저장하지 않음."
	msgPreviewEnvVisible      = "환경변수 전달 값은 Docker 조회 권한을 가진 사용자가 컨테이너 환경에서 읽을 수 있음."
	msgPreviewFileApp         = "파일 전달은 앱이 /run/secrets/<target> 경로를 직접 읽어야 동작."
	msgPreviewBuildFixed      = "빌드 시점은 전달 방식이 BuildKit secret mount로 고정됨. 위에서 고른 환경변수/파일 방식 대신 Dockerfile의 RUN --mount=type=secret로 전달."
	msgPreviewBuildDockerfile = "Dockerfile에 RUN --mount=type=secret,id=<target> ... 를 추가해야 값이 전달됨. dcraft는 Dockerfile을 자동으로 수정하지 않음."
	msgPreviewBuildCache      = "값 변경은 Docker 빌드 캐시를 무효화하지 않음. 새 값을 반영하려면 dcraft update --no-cache를 사용."
	msgPreviewAWS             = "AWS Secrets Manager 값은 설치된 AWS CLI의 기존 자격 증명으로 조회. 자격 증명은 dcraft 설정에 저장하지 않으며 현재 작업이 참조하는 원본만 원본별 한 번 조회. 바이너리 전용 원본은 지원하지 않음."

	msgPhaseRuntime       = "실행 시점 (runtime)"
	msgPhaseBuild         = "빌드 시점 (build)"
	msgDeliveryEnvLabel   = "환경변수 %s"
	msgDeliveryFileLabel  = "파일 %s"
	msgDeliveryBuildLabel = "BuildKit secret mount %s"
	msgSourceEnv          = "환경변수"
	msgSourceFile         = "로컬 파일"
	msgSourceAWS          = "AWS Secrets Manager"

	msgEffectEnv     = "dcraft up/restart 시 환경변수 %s 값으로 전달."
	msgEffectFile    = "dcraft up/restart 시 파일 %s 경로로 전달."
	msgEffectBuild   = "dcraft update의 로컬 빌드 시 BuildKit secret mount id=%s로 전달하고 Dockerfile의 RUN --mount에서 %s 경로로 읽음."
	msgEffectUnknown = "전달 방식 확인 불가."

	msgEnvVisible      = "환경변수 전달 값은 Docker 조회 권한이 있는 사용자가 컨테이너 환경에서 읽을 수 있음."
	msgFileApp         = "파일 전달은 앱이 /run/secrets/<target> 경로를 직접 읽어야 하며 dcraft는 앱의 파일 소비를 보장하지 않음."
	msgBuildFixed      = "빌드 시점은 BuildKit secret mount로만 전달. dcraft는 ARG·ENV로 조용히 대체하지 않음."
	msgBuildDockerfile = "Dockerfile이 RUN --mount=type=secret,id=<target>로 값 소비 필요. dcraft는 Dockerfile을 자동으로 수정하지 않음. 필요한 예시만 안내."
	msgBuildCache      = "비밀값 변경은 Docker 빌드 캐시를 무효화하지 않음. 새 값을 반영하려면 dcraft update --no-cache로 다시 빌드. dcraft는 이전 값을 저장하거나 비교하지 않음."
	msgBuildNoFallback = "dcraft는 값을 이미지 설정이나 history에 넣지 않지만 Dockerfile이 값을 출력하거나 이미지에 복사하는 동작은 막을 수 없음."

	msgAWSCredentialDisclosure = "AWS Secrets Manager 원본은 설치된 AWS CLI의 기존 자격 증명(환경변수, 공유 설정, SSO, 인스턴스 역할)을 사용. dcraft는 자격 증명을 설정·상태·생성 스크립트에 저장하지 않음."
	msgAWSFetchPolicy          = "dcraft는 현재 작업이 실제 참조하는 AWS 원본만 조회. 한 작업에서 같은 원본은 한 번만 조회. 선언만 된 다른 참조는 조회하지 않음. 조회한 값은 다음 작업으로 저장하거나 비교하지 않음."

	msgListTitle         = "비밀값 연결"
	msgListEmpty         = "저장된 비밀값 참조가 없음."
	msgListConfig        = "설정 파일"
	msgListOverride      = "dcraft 관리 실행 시점 Compose override"
	msgListBuildOverride = "dcraft 관리 빌드 시점 Compose override"
	msgListSource        = "원본"
	msgListEffect        = "효과"
	msgListNotice        = "알림"
	msgListAddHint       = "추가: dcraft secrets --add -s <서비스> --phase runtime --delivery environment|file --source env|file|aws --ref <참조> (AWS는 --target 필수, 선택: --field/--region/--aws-profile, 빌드는 --phase build)"
	msgMigrationGuide    = "기존 Compose 파일이나 .env에 직접 적은 민감값은 dcraft가 자동으로 찾아 제거하지 않음. 원본을 참조로 옮기려면 dcraft secrets를 사용. Docker 자체의 저장·조회 경계는 dcraft가 통제하지 않음."
)

const (
	msgStageValidate   = "입력 확인"
	msgStageSave       = "참조 저장"
	msgStageRemove     = "참조 제거"
	msgStageList       = "참조 조회"
	msgStageRegenerate = "전달 설정 갱신"
	msgStageWizard     = "설정 단계 준비"
)
