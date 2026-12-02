package restore

// User-facing text owned by the image restore path (#64). The same tone rules
// as the rest of the feature apply: fragments, no formal sentence endings.
const (
	msgImageStageSelect = "이미지 확인"
	msgImageStageLoad   = "이미지 load"
	msgImageStageTag    = "태그 적용"
	msgImageStageVerify = "이미지 검증"

	msgImageConflict       = "같은 태그가 다른 이미지 ID를 가리켜 복원하지 않았음."
	msgImageConflictTags   = "같은 태그가 다른 이미지 ID를 가리킴: %s → %s. --replace-image 없이는 복원하지 않음."
	msgImageConflictAction = "의도한 교체면 --replace-image를 함께 지정. dcraft는 다른 이미지를 자동으로 덮어쓰지 않음."

	msgImageFlagVolume       = "이미지 백업에는 --volume을 사용할 수 없음."
	msgImageFlagBind         = "이미지 백업에는 --bind를 사용할 수 없음."
	msgImageFlagReplaceImage = "--replace-image는 이미지 백업 복원에만 사용 가능."
	msgImageFlagPathMismatch = "이미지 백업에는 --allow-path-mismatch를 사용할 수 없음."
	msgImageFlagAction       = "백업 종류에 맞는 플래그만 지정한 뒤 다시 실행."

	msgImageLoadFailed       = "이미지 load 완료 실패."
	msgImageLoadFailedAction = "이미지 저장소 상태와 남은 공간 확인. load가 일부만 반영됐을 수 있으며 dcraft는 이미지를 삭제하지 않음."

	msgImageTagFailed        = "load한 이미지에 태그를 적용하지 못했음."
	msgImageTagFailedAction  = "docker image tag로 같은 태그를 직접 지정한 뒤 확인. 이미지 자체는 load되어 있음."
	msgImageLoadedTagMissing = "이미지는 load·검증됨. 태그만 적용되지 않아 다음 up이 아직 이 이미지를 찾지 못할 수 있음."

	msgCanceledImageLoaded = "이미지 복원이 중단되었음. %s, %s, load한 이미지 ID: %s. 이미지는 로컬 저장소에 있으며 안전 백업은 만들지 않음. 다음 up이 이 이미지를 사용."
	msgCanceledImageNoLoad = "이미지 복원이 중단되었음. %s, %s. 이미지 저장소는 변경되지 않았을 수 있으며 안전 백업은 만들지 않음."

	msgImageVerifyFailed       = "load한 이미지 ID가 백업과 일치하지 않음."
	msgImageVerifyFailedAction = "이미지 저장소를 확인하고 같은 백업으로 다시 실행. dcraft는 이 상태를 복원 성공으로 표시하지 않음."

	msgImageInspectFailed       = "이미지 저장소를 읽지 못해 복원하지 않았음."
	msgImageInspectFailedAction = "docker image inspect로 엔진 상태 확인 후 다시 실행."

	msgImageNoSafety      = "이미지 복원은 볼륨·폴더 데이터를 건드리지 않아 안전 백업·대상 폴더 단계를 건너뜀."
	msgImageNoStop        = "서비스 중지 없음. load는 실행 중 컨테이너를 변경하지 않음."
	msgImageNoAutoUp      = "다음 dcraft up이 load한 이미지를 사용. dcraft는 compose 파일을 수정하거나 자동으로 up하지 않음."
	msgImageNoDelete      = "이미지를 자동으로 삭제하지 않음. 정리는 직접 수행."
	msgImageRegistryLimit = "레지스트리 push·pull은 하지 않음. 이 컴퓨터의 로컬 이미지 저장소에만 반영."

	msgImagePreviewHeader    = "이미지 복원 계획"
	msgImagePreviewIdentity  = "이미지 ID: %s"
	msgImagePreviewRefs      = "태그: %s"
	msgImagePreviewSize      = "크기: %s"
	msgImagePreviewSource    = "출처: 프로젝트 %s · 실행환경 %s"
	msgImagePreviewReplaces  = "--replace-image로 태그 교체: %s → %s"
	msgImagePreviewCrossProj = "다른 프로젝트의 이미지. 태그는 호스트 전역이라 경고 후 허용."
	msgImagePreviewExisting  = "같은 ID가 이미 로컬에 있음 (load는 같은 내용을 다시 확인)"
	msgImagePreviewMissing   = "로컬에 없음. load로 추가."
	msgImagePreviewSteps     = "이미지 검증 → docker load → ID 검증 → 기록된 태그 적용 → 태그 해석 검증"

	msgImageDoneHeader  = "이미지 복원 완료"
	msgImageDoneLoaded  = "load한 이미지 ID: %s"
	msgImageDoneTags    = "적용한 태그: %s"
	msgImageDoneService = "사용 서비스: %s"
	msgImageDoneNext    = "다음 up에서 이 이미지를 사용. 지금 적용하려면 dcraft up 실행."
)
