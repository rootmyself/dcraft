package logs

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.logs.title")
	msgSummary = i18n.Msg("feature.logs.summary")
	msgUsage   = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft logs -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> [-i <"},
			{Arg: core.UsageArgInstance},
			{Literal: ">] [--no-follow] [--tail <"},
			{Arg: core.UsageArgLines},
			{Literal: ">] [--since <"},
			{Arg: core.UsageArgTime},
			{Literal: ">] [--timestamps]\n"},
		},
		Note: i18n.Msg("feature.logs.usage.note"),
	}
	msgFlagNoFollow   = i18n.Msg("feature.logs.flag.no_follow.usage")
	msgFlagTail       = i18n.Msg("feature.logs.flag.tail.usage")
	msgFlagSince      = i18n.Msg("feature.logs.flag.since.usage")
	msgFlagTimestamps = i18n.Msg("feature.logs.flag.timestamps.usage")
	msgFlagIndex      = i18n.Msg("feature.logs.flag.index.usage")
)

// Korean user-facing text owned by the logs feature.
const (
	msgStageSelect = "인스턴스 선택"
	msgStageStream = "로그 스트림"

	msgServiceRequired          = "로그를 볼 서비스 하나 이상 선택 필요."
	msgServiceRequiredActionOne = "dcraft logs -s <서비스> [-s <서비스> ...]"
	msgServiceRequiredActionTwo = "서비스 이름은 dcraft status에서 확인."

	msgNoBackend       = "스택 조회 또는 로그 스트림 연결이 준비되지 않았음."
	msgNoBackendAction = "dcraft를 다시 설치하거나 빌드한 뒤 실행."
	msgNoPayload       = "로그 결과 표시 불가."

	msgInvalidIndex          = "인스턴스 인덱스가 올바르지 않음: %s"
	msgInvalidIndexActionOne = "인스턴스 인덱스는 0부터 시작하는 정수. 예: -i 0"
	msgInvalidIndexActionTwo = "dcraft status로 현재 인스턴스 목록 확인."

	msgStreamDetached    = "로그 스트림 분리. 서비스는 계속 실행 중."
	msgCanceled          = "로그 따라보기 중단. 로그 스트림만 분리되었고 서비스는 계속 실행 중."
	msgCanceledActionOne = "dcraft status로 서비스가 계속 실행 중인지 확인."
	msgCanceledActionTwo = "다시 보려면 dcraft logs를 실행."

	msgFailure          = "로그 읽지 못함."
	msgFailureActionOne = "dcraft status로 서비스와 컨테이너 상태 확인."
	msgFailureActionTwo = "서비스가 시작된 뒤 dcraft logs를 다시 실행."

	msgFinished     = "로그 읽기 완료. 서비스는 계속 실행 중."
	msgWholeStack   = "스택 전체"
	msgTargetLabel  = "대상"
	msgNoFollowDone = "--no-follow: 지금까지의 로그만 읽었음."
)
