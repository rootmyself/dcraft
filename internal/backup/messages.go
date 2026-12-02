package backup

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text owned by the backup feature and its shared contract.
// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.backup.title")
	msgSummary = i18n.Msg("feature.backup.summary")
	msgUsage   = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft backup --volume <"},
			{Arg: core.UsageArgVolume},
			{Literal: "> --bind <"},
			{Arg: core.UsageArgHostFolder},
			{Literal: "> --image <"},
			{Arg: core.UsageArgService},
			{Literal: "> --output <"},
			{Arg: core.UsageArgFolder},
			{Literal: "> [--path <"},
			{Arg: core.UsageArgStackFolder},
			{Literal: ">]\n\n"},
		},
		Note: i18n.Msg("feature.backup.usage.note"),
	}

	msgWizardTitle        = i18n.Msg("feature.backup.wizard.title")
	msgWizardSourceTitle  = i18n.Msg("feature.backup.wizard.sources.title")
	msgWizardSourcePrompt = i18n.Msg("feature.backup.wizard.sources.prompt")
	msgWizardOutputTitle  = i18n.Msg("feature.backup.wizard.output.title")
	msgWizardOutputPrompt = i18n.Msg("feature.backup.wizard.output.prompt")
	msgWizardOutputHint   = i18n.Msg("feature.backup.wizard.output.hint")
)

const (
	msgNoBackend       = "백업 기능이 데이터 경계와 연결되지 않았음."
	msgNoBackendAction = "dcraft를 다시 빌드하거나 설치한 뒤 실행."

	msgStageOutput        = "저장 위치 확인"
	msgStageCoordinate    = "스택 잠금"
	msgStageResolve       = "프로젝트 확인"
	msgStageDiscover      = "데이터 선택"
	msgStageRecheck       = "선택 재확인"
	msgStageCheckPaths    = "경로 안전 확인"
	msgStageConsumers     = "소비자 확인"
	msgStageStop          = "서비스 중지"
	msgStageArchive       = "볼륨 복사"
	msgStageArchiveBind   = "폴더 복사"
	msgStageArchiveImage  = "이미지 저장"
	msgStageVerifyArchive = "무결성 확인"
	msgStagePublish       = "백업 공개"
	msgStageRestoreState  = "서비스 상태 복구"
	msgStageComplete      = "완료 표시"
	msgStageSpace         = "여유 공간 확인"

	msgOutputRequired       = "백업 저장 위치를 지정하지 않았음."
	msgOutputRequiredAction = "--output/-o로 백업을 저장할 폴더 지정. dcraft는 숨은 기본 위치를 선택하지 않음."
	msgOutputUsageAction    = "예: dcraft backup --volume data --output ./dcraft-backups"

	msgOutputInvalid       = "백업 저장 위치 사용 불가."
	msgOutputInvalidAction = "폴더 경로와 쓰기 권한, 남은 공간을 확인한 뒤 다시 실행."

	msgSourceRequired       = "백업할 데이터를 지정하지 않았음."
	msgSourceRequiredAction = "--volume으로 이름 있는 볼륨, --bind로 호스트 연결 폴더, --image로 서비스 이미지를 하나 이상 지정."
	msgSourceListAction     = "대화형 화면에서는 사용 가능한 볼륨·연결 폴더·이미지를 함께 선택 가능."

	msgVolumeUnknown       = "선택한 데이터 볼륨 찾지 못함."
	msgVolumeUnknownAction = "볼륨 키는 docker compose config의 volumes 키. 컨테이너 경로가 아니라 키 지정."

	msgVolumeUnsupported       = "이 데이터 원본은 이 명령으로 백업 불가."
	msgVolumeUnsupportedAction = "익명 볼륨은 안정적인 이름이 없어 이 명령으로 백업 불가. 이름 있는 볼륨 선택."

	msgBindUnknown               = "선택한 호스트 연결 폴더 찾지 못함."
	msgBindUnknownAction         = "--bind에는 현재 스택의 Compose 파일이 선언한 호스트 폴더만 지정 가능. dcraft는 임의 호스트 경로를 추가하지 않음."
	msgBindAmbiguous             = "연결 폴더 참조가 여러 폴더와 일치."
	msgBindAmbiguousAction       = "컨테이너 마운트 경로 대신 백업 계획에 표시된 호스트 폴더 절대 경로 지정."
	msgBindInsteadOfVolumeAction = "컨테이너에 연결된 호스트 폴더는 --volume이 아니라 --bind로 지정."

	msgBindInvalid            = "호스트 연결 폴더를 읽을 수 없어 백업하지 않았음."
	msgBindArchiveFailed      = "호스트 연결 폴더 복사 완료 실패."
	msgBindInvalidAction      = "폴더가 존재하고 디렉터리인지, dcraft를 실행하는 사용자에게 읽기 권한이 있는지 확인."
	msgBindInvalidPermissions = "권한이 없는 하위 항목이 하나라도 있으면 일관된 백업을 만들 수 없음. dcraft는 서비스를 중지하지 않았거나 원래 상태로 되돌렸음."
	msgBindOutputInside       = "백업 저장 폴더가 선택한 연결 폴더 안에 있어 백업을 만들지 않았음."
	msgBindOutputInsideAction = "연결 폴더 밖의 다른 폴더를 --output으로 지정. 폴더 안에 저장하면 백업 파일이 자기 자신을 다시 포함하게 됨."
	msgBindOutputInsideNoStop = "dcraft는 서비스를 중지하지 않았고 연결 폴더에 아무것도 쓰지 않았음."
	msgBindRootUnsafe         = "파일 시스템 루트를 연결 폴더로 백업 불가."
	msgBindRootUnsafeAction   = "Compose가 선언한 실제 데이터 폴더 선택. dcraft는 관련 없는 호스트 전체 폴더를 수집하지 않음."

	msgImageUnknown           = "선택한 이미지 서비스 찾지 못함."
	msgImageUnknownAction     = "--image에는 현재 스택의 Compose 서비스 이름 지정. dcraft는 임의 이미지를 추가하지 않음."
	msgImageBuildOnly         = "이미지를 아직 확인할 수 없음. 컨테이너가 없고 설정된 이미지 참조도 로컬에 없음."
	msgImageBuildOnlyAction   = "dcraft up 또는 build로 서비스를 한 번 실행한 뒤 다시 백업. dcraft는 백업 중 이미지를 빌드하지 않음."
	msgImageInspectFailed     = "이미지 정보를 확인하지 못해 백업하지 않았음."
	msgImageInspectFailedAct  = "docker image inspect로 이미지가 로컬에 있는지 확인한 뒤 다시 실행."
	msgImageSaveFailed        = "이미지 저장 완료 실패."
	msgImageSaveFailedAction  = "docker save 실행 권한과 백업 폴더의 남은 공간 확인. 레지스트리 push·pull은 하지 않음."
	msgImageSpaceInsufficient = "이미지 백업 저장 공간이 부족해 시작하지 않았음."
	msgImageSpaceAction       = "백업 폴더가 있는 파일 시스템의 남은 공간을 확보한 뒤 다시 실행."
	msgImageSpaceDetail       = "필요 약 %d bytes, 사용 가능 %d bytes"
	msgImageNoStopNotice      = "이미지 백업은 서비스 중지 없음. docker save는 읽기 전용."
	msgImageNoBuildNotice     = "이미지는 현재 저장된 결과를 그대로 저장. 재빌드·레지스트리 push는 하지 않음. 복원은 load만 하고 다음 up에서 적용."
	msgImagePlanLine          = "이미지 저장은 서비스 중지 없음. 읽기 전용 docker save로 수행."
	msgImagePlanRef           = "이미지 ID: %s"
	msgImagePlanSize          = "이미지 크기: %s"

	msgSelectionChanged       = "선택한 데이터 원본이 확인 후 바뀌어 백업하지 않았음."
	msgSelectionChangedBefore = "확인한 선택: "
	msgSelectionChangedAfter  = "다시 확인한 선택: "
	msgSelectionChangedAction = "스택 구성을 바꾼 작업이 없는지 확인한 뒤 dcraft backup을 다시 실행. dcraft는 바뀐 대상을 임의로 백업하지 않음."

	msgConsumerUnsafe       = "다른 스택의 컨테이너가 같은 볼륨을 사용하고 있어 일관된 백업을 만들 수 없음."
	msgConsumerUnsafeAction = "해당 컨테이너를 소유한 스택이나 사용자가 직접 중지한 뒤 다시 실행."
	msgConsumerUnsafeNoStop = "dcraft는 다른 스택의 컨테이너를 중지하지 않았고 일관성을 보장하지 않음."
	msgConsumerUnsafeRetry  = "확인할 수 없는 소비자가 있으면 백업을 진행하지 않음."

	msgPausedUnsafe       = "일시 중지된 서비스를 안전하게 중지하고 원래 상태로 되돌릴 수 없음."
	msgPausedUnsafeAction = "해당 서비스를 docker compose unpause로 재개하거나 stop한 뒤 다시 실행."
	msgPausedUnsafeNoStop = "dcraft는 서비스를 중지하거나 백업을 만들지 않았음."

	msgIdentityFailed       = "스택 이름을 확인하지 못해 백업하지 않았음."
	msgIdentityFailedAction = "dcraft status로 스택을 확인하고 상태 폴더(DCRAFT_STATE_DIR)의 권한과 JSON 내용 확인."

	msgStopFailed       = "서비스를 중지하지 못해 백업하지 않았음."
	msgStopFailedAction = "dcraft status로 현재 서비스 상태를 확인하고 남아 있는 컨테이너를 직접 확인."
	msgStopFailedNoData = "백업 파일은 만들지 않았음. 중지가 일부 진행됐다면 원래 실행 중이던 서비스를 다시 시작하려고 시도."

	msgArchiveFailed       = "볼륨 복사 완료 실패."
	msgArchiveFailedAction = "볼륨 내용의 읽기 권한과 백업 폴더의 남은 공간을 확인한 뒤 다시 실행."
	msgArchiveDiskFull     = "백업 저장 공간이 부족해 볼륨 복사 완료 실패."
	msgArchiveDiskFullNext = "백업 폴더가 있는 파일 시스템의 남은 공간을 확보한 뒤 다시 실행."
	msgArchiveReadFailed   = "볼륨 내용 일부를 읽지 못해 백업을 중단."
	msgArchiveReadRead     = "컨테이너 안에서 읽을 수 없는 파일이 있으면 일관된 백업을 만들 수 없음."

	msgIntegrityFailed       = "백업 파일의 무결성 확인 실패."
	msgIntegrityFailedAction = "백업 파일을 정상 백업으로 사용 금지. 저장 공간과 파일 시스템 오류를 확인한 뒤 다시 실행."

	msgCompleteFailed       = "백업 데이터는 검증됐지만 완료 표시 확정 실패."
	msgCompleteFailedAction = "이 백업을 정상 백업으로 사용 금지. 저장 공간과 파일 시스템 권한을 확인한 뒤 다시 실행."
	msgPublishFailed        = "검증된 백업을 최종 위치로 옮기지 못함."
	msgPublishFailedAction  = "백업 폴더의 권한과 남은 공간 확인. .partial 폴더는 정상 백업이 아님."

	msgRestoreFailed       = "백업 후 서비스 상태를 원래대로 되돌리지 못함."
	msgRestoreFailedAction = "docker compose start <서비스>로 직접 다시 시작하고 dcraft status로 확인."
	msgRestoreFailedData   = "백업 파일은 이미 완료됐을 수 있음. 아래 위치 확인."

	msgPublishedRemain  = "이미 완료된 백업은 그대로 남아 있음:"
	msgPublishedInvalid = "게시된 폴더: %s (완료 표시가 없어 정상 백업이 아님)"
	msgPartialCleaned   = "부분 출력은 정리."
	msgPartialKept      = "부분 출력이 남아 있음. 정상 백업이 아니므로 사용 금지."
	msgPartialLocation  = "부분 출력 위치: %s"

	msgSensitiveNotice       = "선택한 데이터에는 비밀번호·토큰·개인정보가 포함될 수 있음. dcraft는 내용을 검사하거나 암호화하지 않음. 백업 파일을 안전하게 보관하고 공유 금지."
	msgOwnershipNote         = "볼륨 백업은 컨테이너 파일의 uid/gid와 모드를 tar에 기록. 호스트에서 직접 풀면 컨테이너 소유권을 완전히 복원할 수 없으므로 복원은 dcraft restore를 사용."
	msgBindOwnershipNote     = "연결 폴더 백업은 호스트 사용자 권한으로 직접 tar를 만들며 파일 모드·uid/gid·심볼릭 링크·하드 링크를 기록. 확장 속성(xattr)·ACL은 보존하지 않고 일부 플랫폼에서는 소유권 복원 불가."
	msgImageOwnershipNote    = "이미지 백업은 docker save 결과를 그대로 저장. 레지스트리 push·pull·재빌드는 하지 않으며 복원은 이미지를 load만 하고 다음 up에서 적용."
	msgHelperImageNotice     = "볼륨 복사는 Docker 컨테이너(tar)로 수행하며 이미지는 %s."
	msgBindHostArchiveNotice = "연결 폴더는 Docker 컨테이너를 사용하지 않고 호스트에서 직접 tar로 복사."
	msgNoAutoDeleteNote      = "dcraft는 기존 백업을 자동으로 삭제하거나 예약·원격 업로드하지 않음."
	msgExcludedNotice        = "로그, 환경 변수, 비밀 파일 전체는 백업하지 않음. 이미지는 서비스 단위로 선택한 것만 그대로 저장."
	msgStoppedOnlyOurs       = "이미 중지된 서비스는 시작하지 않았음."

	msgDoneHeader = "백업 완료"
	msgSizeLabel  = "크기"

	// The interactive document's own labels. The CLI keeps the sentence form in
	// present.go; these are the label/value pairs of the structured screen.
	msgProjectLabel   = "프로젝트"
	msgOutputLabel    = "저장 폴더"
	msgSourcesLabel   = "백업 대상"
	msgServicesLabel  = "영향 서비스"
	msgStoppedLabel   = "중지 후 재시작"
	msgRestartedLabel = "복구한 서비스"
	msgColumnSource   = "대상"
	msgColumnState    = "상태"
	msgColumnPath     = "경로"
	msgColumnSize     = "크기"
	msgColumnEntries  = "파일"
	// msgColumnImagePayload stands in for the file count on an image row: an
	// image artifact has no directory tree.
	msgColumnImagePayload = "이미지"
	msgComplete           = "완료"
	msgIncomplete         = "미완료"
	msgNoPayload          = "백업 결과 표시 불가."

	// The three statements the interactive screen keeps. They change a later
	// decision; the rest of the CLI notice list describes this run.
	msgTUIDataRisk        = "선택한 데이터에 비밀번호·토큰·개인정보가 있을 수 있음. dcraft는 내용을 검사하거나 암호화하지 않음. 백업 파일 공유 금지."
	msgTUIHostFolderLimit = "연결 폴더는 호스트 사용자 권한으로 복사. uid/gid·xattr·ACL은 보존되지 않을 수 있음."
	msgTUIKeepOld         = "dcraft는 기존 백업을 자동으로 삭제하지 않음."
	msgFilesLabel         = "파일"

	msgPlanHeader   = "백업 계획"
	msgPlanProject  = "프로젝트: %s"
	msgPlanOutput   = "저장 폴더: %s"
	msgPlanFormat   = "형식: dcraft 백업 v2 (manifest.json + data.tar.gz 또는 image.tar, SHA-256 및 항목별 무결성)"
	msgPlanSources  = "백업 대상:"
	msgPlanServices = "영향 서비스: %s"
	msgPlanRunning  = "실행 중(중지 예정): %s"
	msgPlanStopped  = "이미 중지됨(시작하지 않음): %s"
	// One step line per selection shape: the text must never promise a stop
	// that this run does not perform.
	msgPlanStepImageOnly = "이미지 저장(docker save, 서비스 중지 없음) → 무결성 확인 → 원자적 공개"
	msgPlanStepNoStop    = "데이터 복사(볼륨은 tar 컨테이너, 연결 폴더는 호스트 tar) → 추출·무결성 확인 → 원자적 공개"
	msgPlanStopStep      = "이미지 저장(docker save, 서비스 중지 없음) → 서비스 중지 → 데이터 복사(볼륨은 tar 컨테이너, 연결 폴더는 호스트 tar) → 추출·무결성 확인 → 원자적 공개 → 중지한 서비스만 다시 시작"
	msgPlanHelper        = "복사 도구: 읽기 전용 볼륨 마운트 + tar 컨테이너 이미지 %s"
	msgPlanHostTar       = "연결 폴더 복사 도구: 호스트 tar (Docker 컨테이너 사용 안 함)"
	msgPlanSensitive     = "민감정보: 선택한 데이터에는 비밀이 포함될 수 있으며 dcraft는 검사·암호화하지 않음."
	msgPlanNoAutoDelete  = "기존 백업 자동 삭제·예약·원격 업로드·백업 훅은 없음."
	msgPlanNoneRunning   = "없음"
	msgPlanCreateDir     = "저장 폴더가 없으면 실행 시 새로 만듦."
	msgPlanOutputExists  = "저장 폴더가 이미 있으며 쓰기 가능 여부는 실행 직전에 다시 확인."
	msgPlanLock          = "실행 중에는 같은 스택의 다른 작업을 막는 잠금을 잡고 다른 스택은 건드리지 않음."
	msgPlanConsumerOther = "다른 스택의 소비자가 감지되어 백업 계획 제공 불가."
	msgPlanSharedNone    = "다른 스택 공유: 없음"
	msgPlanSharedSome    = "다른 스택 공유: %s (백업을 진행하지 않음)"
	msgPlanBindOwnership = "연결 폴더의 xattr·ACL은 보존하지 않으며 일부 플랫폼에서는 소유권 복원이 제한됨."
)

// Exported user-facing text for the registration unit.
var (
	MsgTitle           = msgTitle
	MsgSummary         = msgSummary
	MsgUsage           = msgUsage
	MsgNoBackend       = msgNoBackend
	MsgNoBackendAction = msgNoBackendAction
)

const (
	msgWizardOutputDefault  = "./dcraft-backups"
	msgWizardRecheck        = "실행 직전에 볼륨·연결 폴더·이미지·소비자·서비스 상태를 다시 확인. 선택이 바뀌면 백업하지 않음."
	msgWizardImagePrefix    = "이미지 "
	msgWizardImageNoStop    = "서비스 중지 없음"
	msgWizardImageBuildOnly = " · 이미지 없음 (up 또는 build 후 다시)"
)
