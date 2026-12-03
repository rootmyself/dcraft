한국어 | [English](install.en.md)

# dcraft 설치와 시작

이 문서는 dcraft를 설치하고 처음 실행하는 데 필요한 최소 안내입니다. 전체 사용 설명서가 아닙니다.
이 배포물은 상태 조회 흐름을 검증한 개발 단계 산출물이며 전체 제품 완료나 정식 출시를 뜻하지 않습니다.

## 1. 설치

설치 스크립트를 내려받아 내용을 확인한 뒤 실행합니다. 이 두 단계가 기본 설치 경로입니다.

```sh
curl -fsSL https://raw.githubusercontent.com/rootmyself/dcraft/main/scripts/install.sh -o dcraft-install.sh
less dcraft-install.sh   # 내려받은 스크립트 내용 확인
sh dcraft-install.sh
```

`curl`이 없으면 `wget -qO dcraft-install.sh https://raw.githubusercontent.com/rootmyself/dcraft/main/scripts/install.sh`를
쓰고, 내용 확인은 `less` 대신 편집기나 `cat`으로 해도 됩니다.

스크립트는 다음 순서로 동작합니다.

1. `SHA256SUMS`를 받아 이 플랫폼의 체크섬을 찾습니다.
2. 버전 없는 실행 파일 `dcraft_<os>_<arch>`를 받아 체크섬과 대조합니다.
3. 설치 폴더에 임시 파일로 복사한 뒤 그 파일이 `--version`으로 실행되는지 확인하고, 통과하면 기존
   `dcraft`를 제자리에서 원자적으로 교체합니다. 확인에 실패하면 임시 파일만 지우고 기존 설치는
   그대로 둡니다.

체크섬 확인은 필수입니다. `SHA256SUMS`가 없거나 이 플랫폼의 항목이 없거나 값이 다르면 스크립트는
아무것도 설치하지 않고 중단합니다.

### 설치 위치와 옵션

- `sudo`를 쓰지 않습니다. `/usr/local/bin`에 쓸 수 있으면 그곳에, 아니면 `~/.local/bin`에 설치합니다.
- 설치 폴더는 `--dir <path>` 또는 `DCRAFT_INSTALL_DIR`로 바꿀 수 있습니다.
- 특정 릴리스는 `--version <tag>` 또는 `DCRAFT_INSTALL_VERSION`으로 지정합니다. 기본값은 최신 정식
  릴리스입니다.
- 먼저 시도할 시스템 디렉터리는 `DCRAFT_INSTALL_SYSTEM_DIR`로 바꿀 수 있습니다.
- `sh dcraft-install.sh --help`에서 같은 옵션과 환경 변수를 확인할 수 있습니다.

설치 폴더가 `PATH`에 없으면 스크립트가 셸 프로필에 추가할 줄을 출력합니다. 안내된 줄을
`~/.zshrc`, `~/.bashrc` 또는 `~/.profile`에 넣고 새 터미널을 연 뒤 `dcraft --version`으로 확인하세요.

### 지원 플랫폼

| 환경 | 실행 파일 |
|---|---|
| macOS Apple Silicon (M1 이상) | `dcraft_darwin_arm64` |
| macOS Intel | `dcraft_darwin_amd64` |
| Linux x86_64 | `dcraft_linux_amd64` |
| Linux arm64 | `dcraft_linux_arm64` |
| WSL2 | WSL2 안에서 `dcraft_linux_amd64` 또는 `dcraft_linux_arm64` |

Windows 네이티브 실행은 지원하지 않습니다. 스크립트가 `uname`으로 플랫폼을 고르므로 파일 이름을
직접 선택할 필요는 없습니다. 표의 이름은 설치 스크립트가 고르는 버전 없는 자산 이름이며, 직접
내려받을 때는 버전이 붙은 `dcraft_<tag>_<os>_<arch>`를 씁니다.

### 네트워크가 제한된 환경

설치 스크립트를 내려받을 수 없어도 릴리스 자산을 직접 받아 실행할 수 있습니다. `tag`, `os`, `arch`를
내려받을 릴리스 태그와 플랫폼으로 바꿉니다(예: `v0.2.0`, `darwin`, `arm64`).

```sh
tag=v0.2.0
os=darwin
arch=arm64
base="https://github.com/rootmyself/dcraft/releases/download/$tag"
curl -fL -O "$base/dcraft_${tag}_${os}_${arch}"
curl -fL -O "$base/SHA256SUMS"
awk -v name="dcraft_${tag}_${os}_${arch}" '$2 == name' SHA256SUMS > dcraft.sha256
shasum -a 256 -c dcraft.sha256   # Linux: sha256sum -c dcraft.sha256
chmod +x "dcraft_${tag}_${os}_${arch}"
./dcraft_${tag}_${os}_${arch} --version
```

`curl`로 받은 파일에는 macOS 격리 속성이 붙지 않습니다. 릴리스 페이지에서 브라우저로 내려받았다면
체크섬을 먼저 확인하고, macOS가 실행을 막을 때만 다음을 실행합니다. 이 배포물은 코드 서명과 공증을
하지 않았기 때문입니다.

```sh
xattr -d com.apple.quarantine ./dcraft_<tag>_<os>_<arch>
```

체크섬이 맞지 않으면 실행하지 말고 다시 내려받습니다.

## 2. 갱신

`dcraft upgrade`는 실행 중인 dcraft를 새 릴리스로 바꿉니다. 갱신은 실행 파일만 교체하며 상태 폴더,
설정, 롤백 기록은 그대로 둡니다.

변경 여부만 확인하려면 다음을 실행합니다. `--check`는 승인 없이 실행되며 체크섬 목록만 읽습니다.
실행 파일을 내려받거나 바꾸지 않습니다.

```sh
dcraft upgrade --check
dcraft upgrade --check --json   # 기계 판독용
```

최신 정식 릴리스로 갱신하려면 실행 파일 교체 승인을 함께 넘깁니다.

```sh
dcraft upgrade --approve tool_upgrade
```

특정 릴리스로 전환하거나 도구 자체를 이전 버전으로 되돌리려면 `--to`에 태그를 지정합니다. `<tag>`
자리에 `v0.2.0` 같은 릴리스 태그를 넣습니다.

```sh
dcraft upgrade --to <tag> --approve tool_upgrade
```

TUI에서는 명령 없이 `dcraft`를 실행한 뒤 `도구 갱신`을 고르고 계획 화면에서 승인하면 됩니다.

dcraft는 백그라운드에서 스스로 갱신하지 않습니다. 갱신은 위 명령을 실행할 때만 일어납니다.

## 3. 시작과 상태 확인

Compose 파일이 있는 프로젝트 폴더로 이동합니다.

```sh
cd ~/my-stack
dcraft          # 대화형 화면(TUI). q 종료, r 새로고침
dcraft status   # 같은 상태를 한 번만 출력
dcraft status --json
dcraft --help
```

파이프나 CI처럼 대화형 터미널이 아닌 곳에서 명령 없이 실행하면 TUI를 열지 않고 실패합니다.
그때는 `dcraft status`처럼 명령을 지정하세요. 종료 코드는 성공 0, 실행 실패 1, 사용법 오류 2, 중단
130입니다.

## 4. 외부 전제

- **Docker와 Compose가 필요합니다.** `docker --version`, `docker compose version`이 성공해야 합니다.
  `--help`와 `--version`만은 Docker 없이 동작합니다.
- **로컬 Docker Engine만 지원합니다.** `tcp://`, `ssh://`, `http(s)://` 원격 엔드포인트는 거부합니다.
  Docker Desktop의 로컬 VM 소켓은 로컬로 취급합니다.
- **AWS Secrets Manager 원본을 쓰려면 AWS CLI v2와 기존 AWS 인증이 필요합니다.** `aws secretsmanager
  get-secret-value`가 동작해야 하며 dcraft는 자격 증명을 저장하거나 `aws configure`를 대신 실행하지
  않습니다. AWS 원본을 쓰지 않으면 AWS CLI는 필요하지 않습니다. Git은 `generate-git-hook`(호스트 Git
  스크립트 생성)에 필요하고 S3 배포 스크립트 생성(`generate-s3-hook`)은 생성된 스크립트를 실행할 때
  AWS CLI v2와 기존 AWS 인증이 필요합니다.
- dcraft는 Docker를 자동 설치하지 않습니다. 도구 갱신은 `dcraft upgrade`로 직접 실행하며 백그라운드
  자동 갱신은 없습니다.
- 도우미 상태는 `DCRAFT_STATE_DIR` 또는 macOS `~/Library/Application Support/dcraft`,
  Linux `~/.config/dcraft` 아래에 저장됩니다. 상태 조회는 프로젝트의 Compose 파일을 수정하지 않습니다.

## 5. 오류가 났을 때

설치 스크립트 오류:

| 화면의 메시지 | 다음 행동 |
|---|---|
| `install: missing required tools: ...` | curl/wget, sha256sum/shasum, install 중 빠진 도구를 패키지 관리자로 설치한 뒤 다시 실행 |
| `install: unsupported operating system: ...` | macOS 또는 Linux에서 실행. Windows는 WSL2 안에서 실행 |
| `install: unsupported CPU architecture: ...` | x86_64/amd64 또는 arm64/aarch64 환경에서 실행 |
| `install: could not download the checksum list: ...` | `SHA256SUMS` 게시 상태와 네트워크 확인. 목록 없이 설치하지 않음 |
| `install: SHA256SUMS has no ... entry` | 릴리스에 이 플랫폼의 자산이 있는지 확인. 설치하지 않음 |
| `install: SHA-256 checksum mismatch for ...` | 내려받은 파일을 신뢰하지 말고 다시 실행. 계속되면 릴리스 자산 확인 |
| `install: the staged binary failed to run: ...` | 설치 폴더에 복사한 파일이 실행되지 않음. 기존 설치는 그대로 유지됨. 디스크·권한 확인 후 다시 실행 |
| `install: cannot write to ...` | 쓰기 가능한 경로를 `--dir`로 지정. sudo는 쓰지 않음 |

갱신 오류:

| 화면의 메시지 | 다음 행동 |
|---|---|
| `릴리스 정보를 확인할 수 없음.` | 네트워크와 릴리스 주소 확인 후 `dcraft upgrade --check` 다시 실행. 기존 실행 파일은 변경되지 않음 |
| `설치 위치에 쓸 수 없음: ...` | 설치 폴더의 쓰기 권한 확인. dcraft는 관리자 권한을 대신 요청하지 않음 |
| `내려받은 파일의 체크섬이 게시된 값과 다름.` | 다시 내려받아 확인하거나 릴리스 자산을 다시 게시. 교체하지 않음 |
| `새 실행 파일이 --version 확인을 통과하지 못해 교체하지 않음.` | 릴리스 자산 확인 후 같은 명령 다시 실행. 기존 실행 파일 유지 |
| `새 실행 파일로 교체했지만 --version 확인을 통과하지 못함.` | `dcraft --version`으로 현재 상태 확인. 필요하면 `--to`로 이전 태그 재설치 |

실행 오류:

| 화면의 메시지 | 다음 행동 |
|---|---|
| `Docker CLI를 찾을 수 없습니다.` | Docker Desktop(macOS) 또는 Docker Engine(Linux) 설치 후 새 터미널에서 `docker --version` 확인. WSL2는 Docker Desktop의 WSL 통합을 켜기 |
| `Docker Engine에 연결할 수 없습니다.` | Docker Desktop/서비스 시작 후 `docker info` 확인. 원격용 `DOCKER_HOST`가 있으면 해제 |
| `Docker Engine에 접근할 권한이 없습니다.` | Linux에서 docker 그룹과 `/var/run/docker.sock` 권한 확인. dcraft는 권한 상승을 대신하지 않음 |
| `Docker Compose를 사용할 수 없습니다.` | Compose 플러그인 설치 또는 Docker Desktop 업데이트 후 `docker compose version` 확인 |
| `원격 Docker Engine은 지원하지 않습니다.` | `docker context use`로 로컬 컨텍스트 선택, `DOCKER_HOST` 해제 |
| `대상 폴더에서 Compose 설정을 찾지 못했습니다.` | 폴더에 `compose.yaml`/`docker-compose.yml` 추가 또는 `--path` 지정. 상위 폴더는 자동 탐색하지 않음 |
| `대화형 터미널이 아니어서` | `dcraft status`처럼 명령 지정, 기계 판독은 `--json` 추가 |

## 6. 이번 검증 범위

설치 스크립트의 계약 테스트는 가짜 릴리스에서 darwin/amd64, darwin/arm64, linux/amd64, linux/arm64
조합의 플랫폼 선택·내려받기·체크섬·설치와 주요 오류 경로를 검사합니다. 이는 각 플랫폼에서 실제
dcraft 실행 파일을 실행했다는 뜻이 아닙니다.

실행 파일의 실제 실행 검증은 [배포 산출물 빌드와 플랫폼 검증](distribution.md#검증-매트릭스)을
따릅니다. 이 저장소의 로컬 검증에서는 darwin/arm64, linux/amd64, linux/arm64를 실제 실행했고
darwin/amd64는 교차 빌드와 형식·메타데이터 검사만 했습니다. 태그 릴리스 워크플로에서는
darwin/arm64를 `macos-15`(Apple Silicon)에서, darwin/amd64를 `macos-15-intel`(Intel)에서 실제
실행해 확인했습니다. 정식 `v0.1.0` 릴리스 실측은 macOS arm64에서 설치·갱신·되돌리기까지 수행했고,
Linux는 기존 컨테이너 검증 범위를 따릅니다. WSL2는 이번 검증에서 실제 실행하지 않았습니다. Windows
네이티브는 지원하지 않습니다.

Linux 컨테이너 검증은 Docker Engine이 컨테이너 밖에 있다는 전제로 수행했습니다. 컨테이너 안에 Docker를
설치하거나 연결하지 않았습니다. 이 검증은 전체 제품 완성이나 정식 출시를 뜻하지 않습니다.
