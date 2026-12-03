# 릴리스 노트

릴리스 본문은 태그별 파일 `docs/releases/<태그>.md`로 둡니다. 예를 들어 `v0.1.0-rc.1` 태그의
노트는 `docs/releases/v0.1.0-rc.1.md`입니다.

`.github/workflows/release.yml`은 `v*` 태그 push에서 이 파일이 있으면 `gh release create
--notes-file`로 그 내용을 릴리스 본문으로 쓰고, 없으면 `--generate-notes`의 자동 생성 노트로
대체합니다. 노트 파일은 태그가 가리키는 커밋에 포함되어 있어야 합니다.

태그에 `v` 뒤 하이픈이 있으면(예: `v0.1.0-rc.1`) 사전 릴리스로 게시됩니다. 사전 릴리스는 최신 정식
릴리스가 아니며 `releases/latest` 조회에 잡히지 않습니다.

릴리스 노트에는 실제로 실행한 검증만 적고 실행하지 않은 플랫폼을 통과로 표시하지 않습니다. 버전별
산출물과 검증 결과의 기준은 [배포 산출물 빌드와 플랫폼 검증](../distribution.md)을 따릅니다.
