package gitgen

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing registration text owned by the Git generator. Command
// names, flag names and machine values stay English.
// Descriptor and wizard text is owned by the catalog; the Korean values are
// byte-identical to the literals they replaced.
var (
	msgTitle       = i18n.Msg("feature.gitgen.title")
	msgSummary     = i18n.Msg("feature.gitgen.summary")
	msgMenuLabel   = i18n.Msg("feature.gitgen.menu.run.label")
	msgMenuSummary = i18n.Msg("feature.gitgen.menu.run.summary")
	msgUsage       = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft generate-git-hook --repo <"},
			{Arg: core.UsageArgRepo},
			{Literal: "> --ref <"},
			{Arg: core.UsageArgRef},
			{Literal: "> --dest <"},
			{Arg: core.UsageArgDest},
			{Literal: "> --output <"},
			{Arg: core.UsageArgScriptPath},
			{Literal: "> [--stage pre|post] --approve file_overwrite\n\n"},
		},
		Note: i18n.Msg("feature.gitgen.usage.note"),
	}

	msgFlagRepo  = i18n.Msg("feature.gitgen.flag.repo.usage")
	msgFlagRef   = i18n.Msg("feature.gitgen.flag.ref.usage")
	msgFlagDest  = i18n.Msg("feature.gitgen.flag.dest.usage")
	msgFlagOut   = i18n.Msg("feature.gitgen.flag.output.usage")
	msgFlagStage = i18n.Msg("feature.gitgen.flag.stage.usage")

	msgWizardTitle       = i18n.Msg("feature.gitgen.wizard.title")
	msgWizardRepoTitle   = i18n.Msg("feature.gitgen.wizard.repo.title")
	msgWizardRepoPrompt  = i18n.Msg("feature.gitgen.wizard.repo.prompt")
	msgWizardRepoHint    = i18n.Msg("feature.gitgen.wizard.repo.hint")
	msgWizardRefTitle    = i18n.Msg("feature.gitgen.wizard.ref.title")
	msgWizardRefPrompt   = i18n.Msg("feature.gitgen.wizard.ref.prompt")
	msgWizardRefHint     = i18n.Msg("feature.gitgen.wizard.ref.hint")
	msgWizardDestTitle   = i18n.Msg("feature.gitgen.wizard.dest.title")
	msgWizardDestPrompt  = i18n.Msg("feature.gitgen.wizard.dest.prompt")
	msgWizardDestHint    = i18n.Msg("feature.gitgen.wizard.dest.hint")
	msgWizardOutTitle    = i18n.Msg("feature.gitgen.wizard.output.title")
	msgWizardOutPrompt   = i18n.Msg("feature.gitgen.wizard.output.prompt")
	msgWizardOutHint     = i18n.Msg("feature.gitgen.wizard.output.hint")
	msgWizardStageTitle  = i18n.Msg("feature.gitgen.wizard.stage.title")
	msgWizardStagePrompt = i18n.Msg("feature.gitgen.wizard.stage.prompt")
	msgWizardPreLabel    = i18n.Msg("feature.gitgen.wizard.stage.pre")
	msgWizardPostLabel   = i18n.Msg("feature.gitgen.wizard.stage.post")
)

const (
	msgStageValidate = "입력 검증"
	msgStageWrite    = "스크립트 저장"

	msgInputActionOne = "저장소·ref·받을 폴더·스크립트 경로 확인."
	msgInputActionTwo = "받을 폴더와 스크립트 경로는 프로젝트 폴더 안이어야 함."
	msgWriteActionOne = "스크립트 상위 폴더의 쓰기 권한과 남은 공간 확인."
	msgWriteActionTwo = "기존 경로가 심볼릭 링크나 폴더가 아닌 일반 파일인지 확인."

	msgPlanHeader      = "Git 호스트 스크립트 생성 계획"
	msgPlanNoNetwork   = "지금은 원격 저장소에 접속하지 않음. Git 명령도 실행하지 않고 스크립트 파일만 저장."
	msgPlanNoRegister  = "이 작업은 .dcraft.yaml을 수정하거나 스크립트를 자동 등록하지 않음. 실행하거나 자동 신뢰하지도 않음."
	msgPlanInputs      = "입력"
	msgPlanExecution   = "실행 위치와 저장"
	msgPlanEffects     = "스크립트가 실행될 때 하는 일"
	msgPlanPrereq      = "전제 조건"
	msgPlanFailure     = "실패 시"
	msgPlanEdit        = "수정 방법"
	msgPlanApproval    = "저장 승인"
	msgPlanNext        = "다음 단계 (자동 등록·자동 실행 아님)"
	msgPlanNewFile     = "새 파일을 만듦."
	msgPlanReplaceFile = "기존 파일을 교체. 기존 내용은 사라짐."
	msgPlanKindAuto    = "자동 판별(auto): 실행할 때 원격에서 branch/tag를 확인하고 같은 이름이 둘 다 있으면 추측하지 않고 실패."
	msgPlanKindBranch  = "branch: refs/heads/ 네임스페이스로 fetch."
	msgPlanKindTag     = "tag: refs/tags/ 네임스페이스로 fetch하고 annotated tag는 commit으로 peel."
	msgPlanKindCommit  = "전체 SHA: 짧은 SHA 없이 해당 commit을 직접 fetch. 서버가 임의 커밋 fetch 허용 필요."
	msgPlanEffectsBody = "  - 받을 폴더가 Git 저장소가 아니면 clone.\n" +
		"  - 이미 같은 origin의 저장소면 fetch 후 요청한 ref를 checkout.\n" +
		"  - 작업 트리에 커밋되지 않은 변경(추적/미추적)이 있으면 아무것도 바꾸지 않고 실패.\n" +
		"  - 마지막으로 받은 commit과 현재 HEAD가 다르면 로컬 commit/checkout으로 보고 중단.\n" +
		"  - git reset --hard, 강제 checkout, 폴더 삭제, 임의 경로 덮어쓰기, 도구 설치는 하지 않음.\n" +
		"  - checkout 전에 이전 HEAD를 refs/dcraft/previous에 보관하고 checkout은 detached HEAD일 수 있음.\n" +
		"  - 받은 폴더를 Compose build context/볼륨 등 실제 입력으로 연결. dcraft는 기존 Compose를 자동 수정하지 않음."
	msgPlanPrereqBody = "  - 실행 시 git CLI가 PATH에 있어야 함. 생성 시에는 Git이 없어도 됨.\n" +
		"  - 인증은 기존 credential helper 또는 SSH agent를 사용. 스크립트 파일에는 인증 정보가 없음.\n" +
		"  - 저장소 URL에 사용자 이름/비밀번호/토큰 넣기 금지. 스크립트는 그런 URL을 거부.\n" +
		"  - AI 호출이나 별도 서비스 계정이 필요하지 않음. 저장소 접근은 사용자의 기존 Git 인증을 따름.\n" +
		"  - 전체 SHA fetch는 서버 정책에 따라 거부될 수 있음. 그때는 branch 또는 tag를 사용."
	msgPlanFailureBody = "  - 사전(pre) 훅 실패는 dcraft가 본 작업(up/update)을 시작하지 않게 함.\n" +
		"  - 사후(post) 훅 실패는 이미 완료된 본 작업과 별도로 경고로 보고됨.\n" +
		"  - 이미 받은 파일은 남아 있을 수 있고 dcraft가 자동으로 되돌리지 않음."
	msgPlanEditBody = "  - 스크립트의 REPO, REF, REF_KIND, DEST 값을 직접 고치거나 이 명령으로 다시 생성.\n" +
		"  - 파일 내용이 바뀌면 script_trust 승인을 다시 받아야 함."

	msgDoneHeader     = "Git 호스트 스크립트 저장."
	msgDoneScript     = "스크립트"
	msgDoneDest       = "받을 폴더"
	msgDoneRef        = "ref"
	msgDoneSave       = "저장"
	msgDoneSHA        = "내용 식별자"
	msgDoneNotRun     = "아직 등록하거나 실행하지 않았음. 다음 명령으로 직접 등록."
	msgDoneTrust      = "첫 실행 또는 내용 변경 후에는 별도의 script_trust 승인이 필요."
	msgDoneGeneration = "생성 시 원격 저장소에 접속하지 않았음."
)
