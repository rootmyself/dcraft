[한국어](install.md) | English

# Installing and running dcraft

This document is the minimum guidance for running the executable you received for
the first time. It is not a full user manual.
This distribution is a development-stage artifact that verified the status
inspection flow, and it does not mean the whole product is complete or formally
released.

## 1. Choose the file for your computer

| Environment | File to download |
|---|---|
| macOS Apple Silicon (M1 or later) | `dcraft_<version>_darwin_arm64` |
| macOS Intel | `dcraft_<version>_darwin_amd64` |
| Linux x86_64 | `dcraft_<version>_linux_amd64` |
| Linux arm64 | `dcraft_<version>_linux_arm64` |
| WSL2 | Use the Linux file above inside WSL2 |

Native Windows execution is not supported. WSL2 is a supported path, but this
verification environment did not run it in practice. Check `<version>` from the
received file name and the `version` value in `build-info.json`.

## 2. Verify integrity

Download the executable, `SHA256SUMS` and `build-info.json` into the same folder.

macOS:

```sh
shasum -a 256 dcraft_<version>_darwin_arm64
# Compare the printed hash with the hash of the same file name in SHA256SUMS
```

Linux:

```sh
sha256sum -c SHA256SUMS --ignore-missing
```

`build-info.json` holds the version, commit, build time, Go tool version, target
platform and a SHA-256 for each file.
This check reports only whether a file is damaged; there is no signature
verification yet.

## 3. Prepare to run

```sh
mv dcraft_<version>_darwin_arm64 dcraft   # Match the name to the file you received
chmod +x dcraft
./dcraft --version
```

`--version` prints one line: `dcraft <version> (commit ..., built ..., <os>/<arch>, <go version>)`.
Python, Node.js and Go runtimes are not required; one executable is enough.

On macOS, if an "unidentified developer" warning blocks it, verify the hash
yourself and only then run the following.

```sh
xattr -d com.apple.quarantine ./dcraft
```

## 4. Start and check status

Go to the project folder that holds the Compose file.

```sh
cd ~/my-stack
./dcraft          # Interactive screen (TUI). q quit, r refresh
./dcraft status   # Print the same status once
./dcraft status --json
./dcraft --help
```

When run with no command in a place without an interactive terminal, such as a
pipe or CI, dcraft does not open the TUI and fails.
Name a command such as `dcraft status` instead. Exit codes: 0 success, 1 run
failure, 2 usage error, 130 interrupted.

## 5. External requirements

- **Docker and Compose are required.** `docker --version` and
  `docker compose version` must succeed.
  Only `--help` and `--version` work without Docker.
- **Only a local Docker Engine is supported.** `tcp://`, `ssh://` and
  `http(s)://` remote endpoints are refused.
  Docker Desktop's local VM socket counts as local.
- **An AWS Secrets Manager source needs AWS CLI v2 and existing AWS
  authentication.** `aws secretsmanager get-secret-value` must work, and dcraft
  does not store credentials or run `aws configure` for you.
  Without an AWS source, the AWS CLI is not required. Git is needed for
  `generate-git-hook` (host Git script generation), and generating an S3
  deployment script (`generate-s3-hook`) needs AWS CLI v2 and existing AWS
  authentication when the generated script runs.
- dcraft does not install Docker and does not update itself. Download and replace
  new files yourself.
- Helper state is stored under `DCRAFT_STATE_DIR` or, by default, macOS
  `~/Library/Application Support/dcraft` and Linux `~/.config/dcraft`. Status
  inspection does not modify the project's Compose files.

## 6. When an error occurs

| On-screen message | Next action |
|---|---|
| `Docker CLI not found.` | Install Docker Desktop (macOS) or Docker Engine (Linux), then check `docker --version` in a new terminal. On WSL2, turn on Docker Desktop's WSL integration |
| `Cannot connect to the Docker Engine.` | Start Docker Desktop or the Docker service, then check `docker info`. Unset a remote `DOCKER_HOST` |
| `No permission to access the Docker Engine.` | On Linux, check the docker group and `/var/run/docker.sock` permission. dcraft does not raise privileges for you |
| `Docker Compose is unavailable.` | Install the Compose plugin or update Docker Desktop, then check `docker compose version` |
| `Remote Docker Engines are not supported.` | Select the local context with `docker context use` and unset `DOCKER_HOST` |
| `No Compose settings were found in the target folder.` | Add `compose.yaml`/`docker-compose.yml` to the folder or pass `--path`. dcraft does not search parent folders |
| `no interactive terminal` | Name a command such as `dcraft status`; add `--json` for machine-readable output |

## 7. Scope of this verification

| Target | Verification method |
|---|---|
| darwin/arm64 | Real run: `--help`, `--version`, `status` in an empty folder, failure with no command in a non-interactive terminal, open and close the TUI |
| linux/amd64 | Real run: the same commands and `status` in a Docker `alpine:3` container (no Python/Node/Go) |
| linux/arm64 | Real run: the same container verification as linux/amd64 |
| darwin/amd64 | Cross build and format/metadata checks only; not run for real |
| WSL2 | Guidance as a supported path only; not run in this verification |
| Native Windows | Not supported |

The Linux container verification assumed Docker Engine outside the container.
Docker was not installed in or connected from the container. Full product
features and a formal release are outside this ticket's scope.
