# 배포 산출물 빌드와 플랫폼 검증

이 문서는 dcraft 실행 파일을 만드는 사람과 검증하는 사람을 위한 기록입니다. 설치와 갱신 안내는
[install.md](install.md)에 있습니다. `v*` 태그를 push하면 검증을 통과한 산출물이 GitHub Release로
게시됩니다.

## 빌드

```sh
VERSION=v0.1.0 scripts/build.sh
```

| 환경 변수 | 기본값 | 의미 |
|---|---|---|
| `VERSION` | `dev` | ldflags로 주입하는 버전. 소스를 수정하지 않고 바꿀 수 있음 |
| `COMMIT` | git HEAD, 없으면 `unknown` | ldflags로 주입하는 소스 커밋 |
| `BUILD_DATE` | 커밋 시각, `SOURCE_DATE_EPOCH`, 없으면 `unknown` | ldflags로 주입하는 빌드 시각 |
| `DIST_DIR` | `<repo>/dist` | 출력 폴더. 비어 있어야 함 |
| `TARGETS` | 네 대상 전체 | 공백으로 구분한 부분 집합 |
| `GO` | `go` | 사용할 Go 도구 |
| `COPY_UNVERSIONED` | `0`(꺼짐) | `1`이면 각 산출물과 바이트가 같은 버전 없는 복사본 `dcraft_<os>_<arch>`를 추가로 만듦 |

대상은 `darwin/amd64`, `darwin/arm64`, `linux/amd64`, `linux/arm64` 네 가지입니다. Windows 네이티브 대상은
없으며 WSL2는 Linux 실행 파일을 사용하는 경로로만 지원합니다.

출력:

```
dist/
  dcraft_<버전>_darwin_amd64
  dcraft_<버전>_darwin_arm64
  dcraft_<버전>_linux_amd64
  dcraft_<버전>_linux_arm64
  SHA256SUMS        # `<sha256>  <파일 이름>` 네 줄
  build-info.json   # version, commit, build_date, go_version, 파일별 플랫폼/해시
```

`COPY_UNVERSIONED=1`로 빌드하면 같은 폴더에 버전 없는 복사본 `dcraft_darwin_amd64`,
`dcraft_darwin_arm64`, `dcraft_linux_amd64`, `dcraft_linux_arm64`가 하나씩 더 생깁니다. 복사본은 대응
산출물과 바이트가 같고, `SHA256SUMS`와 `build-info.json`에는 들어가지 않습니다.

`scripts/build.sh`는 macOS와 Linux에서 같은 방식으로 실행됩니다. Windows에서는 WSL2 안에서 실행하세요.
검증 명령과 다른 점은 없습니다.

## 재현성과 식별

모든 산출물은 다음 고정 입력으로 빌드합니다.

- `-trimpath` — 빌드 머신의 절대 경로를 넣지 않음
- `-buildvcs=false` — 작업 트리 VCS 메타데이터를 넣지 않음; 커밋은 ldflags로만 기록
- `CGO_ENABLED=0` — 정적 Go 실행 파일, 컨테이너에 libc 외 런타임 불필요
- `-ldflags "-s -w -X ...Version=<VERSION> -X ...Commit=<COMMIT> -X ...BuildDate=<BUILD_DATE>"` — 결정적 식별
- 의존성 버전은 `go.mod`/`go.sum`으로 고정
- Go 도구 버전은 `build-info.json`의 `go_version`에 기록

같은 커밋, 같은 Go 도구, 깔끔한 작업 트리에서 다시 빌드하면 같은 바이트와 같은 식별이 나옵니다.
다른 Go 도구 버전은 바이트를 바꿀 수 있으므로 `go_version`을 함께 확인하세요. 작업 트리에 커밋되지 않은
변경이 있으면 스크립트가 경고합니다. 그 빌드의 `COMMIT`은 HEAD를 가리키므로 배포용으로 쓰지 마세요.

ldflags를 주지 않은 일반 `go build`는 `dev` / `none` / `unknown`으로 식별됩니다.

## 식별 확인

```sh
./dist/dcraft_dev_darwin_arm64 --version
# dcraft dev (commit ..., built ..., darwin/arm64, go1.27.4)
```

`--version`은 `cmd/dcraft` 프로세스 진입에서 처리하며 애플리케이션, Docker, 상태 폴더를 초기화하지 않고
기능 레지스트리 명령도 추가하지 않았습니다. 기계 판독이 필요하면 `build-info.json`을 사용하세요.

무결성 확인:

```sh
cd dist
shasum -a 256 -c SHA256SUMS        # macOS
sha256sum -c SHA256SUMS            # Linux
```

`SHA256SUMS`와 `build-info.json`은 손상 여부를 확인하며 서명이나 배포자 신원을 증명하지 않습니다.

## 자동 검증

Docker 없이 실행되는 검사(네 대상 빌드, 파일 형식/아키텍처, `go version -m`, 내장 ldflags, 체크섬,
메타데이터, 네이티브 실행):

```sh
go test -count=1 ./test/dist
```

포함 내용:

- `TestBuildProducesFourArtifactsWithIntegrityMetadata` — 네 산출물, Mach-O/ELF 헤더와 CPU, `go version -m`의
  모듈/`-trimpath`/`CGO_ENABLED=0`/GOOS/GOARCH, 바이너리에 박힌 버전/커밋/날짜, `SHA256SUMS`,
  `build-info.json`, darwin/arm64 산출물의 `--help`/`--version`/빈 폴더 `status`/비대화형 무명령/TUI 실행
- `TestBuildCreatesVersionlessCopiesWhenRequested` — `COPY_UNVERSIONED=1`에서 산출물 8개, 복사본 바이트
  동일, 체크섬/메타데이터는 버전 포함 산출물 4개만 유지
- `TestRebuildProducesIdenticalArtifactsAndIdentification` — 같은 입력으로 두 번 빌드해 체크섬과 메타데이터 동일
- `TestRebuildWithVersionlessCopiesProducesIdenticalOutput` — 복사본을 켠 두 빌드의 산출물·복사본·체크섬·메타데이터 동일
- `TestPlainBuildKeepsDevelopmentDefaults` — ldflags 없는 빌드가 `dev`/`none`/`unknown`으로 식별

Docker 실행 검사(명시적으로 켜고 Docker가 있을 때만):

```sh
DCRAFT_DOCKER_TEST=1 go test -count=1 ./test/dist -run TestLinuxArtifactsExecuteInBareContainers -v
```

이미지가 없으면 검사를 건너뜁니다. 먼저 `docker pull alpine:3`을 실행하면 됩니다.

이 검사는 `alpine:3`(Python/Node/Go 없음) 컨테이너에 산출물을 읽기 전용으로 넣고 linux/amd64,
linux/arm64 각각에서 `--help`, `--version`, 빈 폴더 `status`, Compose 파일이 있지만 Docker CLI가 없는
`status`의 `docker_missing` 진단, 비대화형 무명령 실패를 실행합니다. 컨테이너는 `--rm`으로 끝나며 Compose
프로젝트나 볼륨을 만들지 않습니다. 컨테이너 안에 Docker를 설치하지 않습니다.

## 검증 매트릭스

| 플랫폼 | 이번 저장소 검증에서 실제 실행 | 교차 빌드/검사만 | 비고 |
|---|---|---|---|
| darwin/arm64 | 예 | — | macOS Apple Silicon, 위 네이티브 검사 |
| linux/amd64 | 예 | — | Docker `alpine:3`, Rosetta/에뮬레이션 여부는 호스트에 따름 |
| linux/arm64 | 예 | — | Docker `alpine:3` |
| darwin/amd64 | 아니요 | 예 | 로컬 `test/dist`는 형식·메타데이터만 확인. 태그 릴리스 워크플로의 `macos-15-intel` 러너가 실제 실행 |
| WSL2 | 아니요 | — | 지원 사용 경로, 이번 환경에서 미검증 |
| Windows 네이티브 | 아니요 | — | 지원하지 않음 |

실행하지 않은 플랫폼은 검증 통과로 표시하지 않습니다. darwin/amd64의 실제 실행은 태그 릴리스
워크플로의 `macos-15-intel` 러너에서 `v0.1.0`·`v0.1.0-rc.1` 태그로 확인했습니다.

## 릴리스 게시

`v*` 태그를 push하면 `.github/workflows/release.yml`이 공개 GitHub Release를 만듭니다. 릴리스 페이지는
<https://github.com/rootmyself/dcraft/releases>입니다. 워크플로는 다음 순서로 실행되며, 어느 단계든
실패하면 릴리스가 만들어지지 않습니다.

1. `test` — gofmt, vet, build, `go test ./internal/...`, TUI 골든 검사, `go test ./test/dist`
2. `build` — `VERSION=<태그>`, `COPY_UNVERSIONED=1`로 `scripts/build.sh`를 실행하고 `dist/`를 워크플로
   아티팩트로 올림
3. `macos-verify` — `macos-15`(Apple Silicon, arm64)와 `macos-15-intel`(Intel, amd64) 러너에서 각
   아키텍처의 darwin 산출물을 내려받아 `--version`, `--help`, 빈 폴더 `status --json`의
   `no_configuration` 진단을 실제 실행으로 확인
4. `release` — 두 `macos-verify` 실행이 모두 성공한 뒤에만 `gh release create`로 공개 릴리스 게시

게시 자산은 열 개입니다.

- 버전 포함 산출물 4개: `dcraft_<태그>_<os>_<arch>`
- 같은 바이트의 버전 없는 복사본 4개: `dcraft_<os>_<arch>`
- `SHA256SUMS`: 버전 포함 산출물 4개의 체크섬
- `build-info.json`: 버전, 커밋, 빌드 시각, Go 도구 버전, 파일별 플랫폼·해시

설치 스크립트와 `dcraft upgrade`는 버전 없는 복사본을 내려받고 `SHA256SUMS`에 있는 같은 플랫폼의
버전 포함 항목 체크섬으로 검증합니다. 버전 포함 산출물은 릴리스 페이지에서 직접 받는 경로와 식별
확인에 씁니다.

릴리스 본문은 `docs/releases/<태그>.md`가 있으면 `--notes-file`로 그 파일을 쓰고, 없으면
`--generate-notes`의 자동 생성 노트로 대체합니다. 파일 이름과 사전 릴리스 규칙은
[릴리스 노트](releases/README.md)에 있습니다.

태그에 `v` 뒤 하이픈이 있으면(예: `v0.1.0-rc.1`) `--prerelease`로 게시되어 최신 정식 릴리스 조회에
잡히지 않습니다. `dcraft upgrade`는 `--to`가 없으면 `releases/latest`를 사용하므로 사전 릴리스는
자동 대상에서 빠지고, `--to <태그>`로만 지정할 수 있습니다. 정식 릴리스가 아직 없으면 최신 조회가
실패해 `upgrade_release_unavailable` 진단으로 끝나며 실행 파일은 바뀌지 않습니다.

워크플로 전체 권한은 `contents: read`이고 릴리스 job만 `contents: write`입니다. `GH_TOKEN`에는 저장소
기본 `secrets.GITHUB_TOKEN`을 쓰며 별도 비밀값이나 서드파티 릴리스 액션을 만들지 않습니다.

`.github/workflows/test.yml`은 브랜치 push와 pull request에서 같은 테스트를 실행합니다. Docker를 쓰는
e2e 검사는 태그 워크플로에 넣지 않았습니다.
