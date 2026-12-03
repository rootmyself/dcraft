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

## 라이선스

라이선스는 아직 정하지 않았습니다.
