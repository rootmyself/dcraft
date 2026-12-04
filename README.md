한국어 | [English](README.en.md)

# dcraft

dcraft는 현재 폴더의 Docker Compose 스택을 조회하고 실행·중지·갱신·백업하는 단일 실행 파일 도구입니다.
명령 없이 실행하면 대화형 화면(TUI)을 열고, 명령을 지정하면 결과만 출력합니다.

> **개발 단계입니다.** 정식 출시나 전체 기능 완료를 뜻하지 않습니다. 릴리스는 `v*` 태그 기준으로
> 공개되며 사전 릴리스일 수 있습니다.

## 설치와 갱신

설치 스크립트를 내려받아 내용을 확인한 뒤 실행합니다.

```sh
curl -fsSL https://raw.githubusercontent.com/rootmyself/dcraft/main/scripts/install.sh -o dcraft-install.sh
less dcraft-install.sh   # 내려받은 스크립트 내용 확인
sh dcraft-install.sh
```

macOS(Apple Silicon·Intel), Linux(x86_64·arm64), WSL2를 지원합니다. Windows 네이티브 실행은
지원하지 않습니다. 설치 위치와 네트워크 제한 환경의 직접 내려받기는 [설치와 시작](docs/install.md)을
참고하세요.

갱신은 실행 파일만 교체하며 상태 폴더·설정·롤백 기록은 그대로 둡니다.

```sh
dcraft upgrade --check                              # 변경 여부만 확인, 파일 변경 없음
dcraft upgrade --approve tool_upgrade               # 최신 정식 릴리스로 교체
dcraft upgrade --to <tag> --approve tool_upgrade    # 특정 버전으로 전환·되돌리기
```

## 주요 기능

| 분류 | 명령 | 하는 일 |
|---|---|---|
| 조회 | `status`, `logs`, `exec` | 서비스 상태와 연결 정보 확인, 로그 보기, 실행 중인 인스턴스에서 명령 실행 |
| 운영 | `up`, `stop`, `restart`, `down` | 스택 시작·중지·재시작·제거 |
| 갱신 | `update`, `rollback` | 이미지 빌드·취득 후 바뀐 컨테이너만 적용, 직전 정상 갱신으로 되돌리기 |
| 데이터 | `backup`, `restore` | 볼륨·연결 폴더·이미지 백업, 검증한 백업으로 복원 |
| 설정 | `init`, `environments`, `secrets`, `hooks` | Compose 파일 생성, 실행환경 별칭, 비밀값 원본 참조, up/update 전후 스크립트 등록 |
| 스크립트 생성 | `generate-git-hook`, `generate-s3-hook` | 검토할 수 있는 Git·S3 배포 스크립트 생성 |
| 도구 | `install-compose`, `language`, `upgrade` | 누락된 Docker Compose 설치, 화면 언어 확인·변경, dcraft 실행 파일 자체 갱신 |

Compose 설치, 스크립트 신뢰, 이전 버전 복귀, 데이터 복원, 파일 덮어쓰기, 도구 갱신은 명시적으로 승인해야 진행합니다(`--approve`).

## 사용 예시

Compose 파일이 있는 프로젝트 폴더에서 실행합니다.

```sh
cd ~/my-stack
dcraft                 # 대화형 화면(TUI)
dcraft status          # 상태를 한 번 출력
dcraft status --json   # 기계 판독용 JSON
dcraft --help          # 전체 명령과 플래그
```

종료 코드는 성공 0, 실행 실패 1, 사용법 오류 2, 중단 130입니다.

## 필요 환경

- macOS(Apple Silicon·Intel), Linux(x86_64·arm64), WSL2. Windows에서 직접 실행하는 것은 지원하지 않습니다.
- Docker와 Docker Compose. 로컬 Docker Engine만 지원합니다.
- AWS Secrets Manager 원본이나 S3 배포 스크립트를 쓸 때만 AWS CLI v2가 필요합니다.

## 언어

한국어와 영어를 지원합니다. `--lang` 플래그, `DCRAFT_LANG` 환경 변수, 저장된 설정, 시스템 로케일 순으로 적용합니다.

```sh
dcraft --lang en status    # 이번 실행만 영어로
dcraft language            # 적용 중인 언어와 그 근거 확인
dcraft language --set ko   # 한국어로 저장
```

## 문서

- [설치와 시작](docs/install.md): 설치 스크립트, 첫 실행, 도구 갱신, 오류 대처
- [비밀값 연결](docs/secrets.md): 환경변수·파일·AWS Secrets Manager 원본 참조
- [릴리스 노트 규칙](docs/releases/README.md): 태그별 노트 파일 이름과 사전 릴리스 규칙

## 개발

Go 1.27.4 이상이 필요합니다.

```sh
go build ./cmd/dcraft            # 현재 플랫폼용 실행 파일
go test ./...                    # 전체 테스트(프로세스 수준 테스트 포함)
scripts/tui-golden.sh -check     # TUI 스냅샷이 최신인지 확인
```

배포용 빌드는 `scripts/build.sh`를 사용합니다. 자세한 내용은 [배포 산출물 빌드](docs/distribution.md)를 참고하세요.

설계 문서:

- [아키텍처와 기능 계약](docs/architecture.md)
- [다국어 계약](docs/i18n.md)
- [호스트 스크립트 생성기 계약](docs/host-script-generators.md)
- [문구 톤 가이드](docs/copy-tone.md)

## 릴리스

릴리스는 `v*` 태그를 기준으로 공개 GitHub Release로 게시합니다. 관리자가 릴리스 노트를 준비하고 태그를
push하면 워크플로가 검증과 게시를 순서대로 실행합니다. 상세한 절차는
[배포 산출물 빌드](docs/distribution.md), 릴리스 본문 작성 규칙은
[릴리스 노트 규칙](docs/releases/README.md)에 있습니다.

1. 릴리스 노트를 `docs/releases/<태그>.md`로 준비합니다. 이 파일은 태그가 가리키는 커밋에 포함되어야
   하며, 없으면 자동 생성 노트로 대체됩니다.
2. `v*` 태그를 push하면 `.github/workflows/release.yml`이 실행됩니다. `test` job은 gofmt 검사,
   `go vet ./...`, `go build ./...`, `go test ./internal/...`, `scripts/tui-golden.sh -check`,
   `go test ./test/dist`를 실행합니다.
3. `build` job은 `VERSION=<태그>`, `COPY_UNVERSIONED=1`로 `scripts/build.sh`를 실행하고 `dist/`를
   워크플로 아티팩트로 업로드합니다.
4. `macos-verify` job은 `macos-15`(arm64)와 `macos-15-intel`(amd64) 러너에서 각 아키텍처 실행 파일을
   실제로 실행해 `--version`, `--help`, 빈 폴더 `status --json`의 `no_configuration` 진단을 확인합니다.
   두 실행이 모두 성공해야 다음 단계로 갑니다.
5. `release` job은 `gh release create`로 공개 GitHub Release를 게시합니다. 자산은 열 개입니다: 버전 포함
   산출물 4개 `dcraft_<태그>_<os>_<arch>`, 같은 바이트의 버전 없는 복사본 4개 `dcraft_<os>_<arch>`,
   `SHA256SUMS`(버전 포함 4개의 체크섬), `build-info.json`.
6. 어느 단계든 실패하면 릴리스가 만들어지지 않습니다. 브랜치 push와 PR에서는
   `.github/workflows/test.yml`이 같은 테스트를 실행합니다.

태그의 `v` 뒤에 하이픈이 있으면(예: `v0.1.0-rc.1`) 사전 릴리스로 게시되어 `releases/latest`에 잡히지
않습니다. `dcraft upgrade`의 자동 대상은 최신 정식 릴리스이고, 사전 릴리스나 이전 버전은
`--to <태그>`로만 지정합니다. 게시 권한은 저장소 기본 `GITHUB_TOKEN`(`contents: write`)뿐이며 별도
비밀값이나 서드파티 릴리스 액션은 쓰지 않습니다. 태그 생성, push, 릴리스 게시는 관리자가 명시적으로
승인한 뒤에만 합니다.

## 라이선스

라이선스는 아직 정하지 않았습니다.
