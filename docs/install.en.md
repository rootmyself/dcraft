[한국어](install.md) | English

# Installing and running dcraft

This document is the minimum guidance for installing dcraft and running it for the first time.
It is not a full user manual.
This distribution is a development-stage artifact that verified the status inspection flow, and it
does not mean the whole product is complete or formally released.

## 1. Install

Download the install script, inspect it, then run it. These two steps are the default install path.

```sh
curl -fsSL https://raw.githubusercontent.com/rootmyself/dcraft/main/scripts/install.sh -o dcraft-install.sh
less dcraft-install.sh   # inspect the downloaded script
sh dcraft-install.sh
```

If `curl` is unavailable, use
`wget -qO dcraft-install.sh https://raw.githubusercontent.com/rootmyself/dcraft/main/scripts/install.sh`.
You can inspect the script with an editor or `cat` instead of `less`.

The script works in this order.

1. It downloads `SHA256SUMS` and finds the checksum for this platform.
2. It downloads the versionless executable `dcraft_<os>_<arch>` and compares it with the checksum.
3. It copies the download to a temporary file in the install folder, checks that file with
   `--version`, and then replaces an existing `dcraft` in place atomically. A failed check removes
   only the temporary file and leaves the existing install untouched.

Checksum verification is mandatory. If `SHA256SUMS` is missing, has no entry for this platform, or
has a different value, the script installs nothing and stops.

### Install location and options

- The script does not use `sudo`. It installs to `/usr/local/bin` when that directory is writable,
  otherwise to `~/.local/bin`.
- Change the install folder with `--dir <path>` or `DCRAFT_INSTALL_DIR`.
- Select a specific release with `--version <tag>` or `DCRAFT_INSTALL_VERSION`. The default is the
  latest stable release.
- Change the system directory tried first with `DCRAFT_INSTALL_SYSTEM_DIR`.
- `sh dcraft-install.sh --help` lists the same options and environment variables.

If the install folder is not on `PATH`, the script prints the line to add to your shell profile. Add
it to `~/.zshrc`, `~/.bashrc` or `~/.profile`, open a new terminal, then check `dcraft --version`.

### Supported platforms

| Environment | Executable |
|---|---|
| macOS Apple Silicon (M1 or later) | `dcraft_darwin_arm64` |
| macOS Intel | `dcraft_darwin_amd64` |
| Linux x86_64 | `dcraft_linux_amd64` |
| Linux arm64 | `dcraft_linux_arm64` |
| WSL2 | `dcraft_linux_amd64` or `dcraft_linux_arm64` inside WSL2 |

Native Windows execution is not supported. The script selects the platform with `uname`, so you do
not need to choose the file name yourself. The names in this table are the versionless assets the
install script selects; a manual download uses the versioned `dcraft_<tag>_<os>_<arch>`.

### Restricted networks

If you cannot download the install script, you can download the release asset directly. Replace `tag`,
`os` and `arch` with the release tag and platform (for example `v0.2.0`, `darwin`, `arm64`).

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

`curl` does not set the macOS quarantine attribute. If you downloaded the file from the release page
in a browser, verify the checksum first, then use the following only when macOS blocks it. This
distribution is not code-signed or notarized.

```sh
xattr -d com.apple.quarantine ./dcraft_<tag>_<os>_<arch>
```

If the checksum does not match, do not run the file; download it again.

## 2. Upgrade

`dcraft upgrade` replaces the running dcraft with a new release. It replaces only the executable and
leaves the state folder, settings and rollback records in place.

To check whether a change is available, run the following. `--check` runs without approval and reads
only the checksum list. It does not download or change the executable.

```sh
dcraft upgrade --check
dcraft upgrade --check --json   # Machine-readable
```

To upgrade to the latest stable release, pass the executable-replacement approval.

```sh
dcraft upgrade --approve tool_upgrade
```

To switch to a specific release or roll the tool itself back, name the tag with `--to`. Replace
`<tag>` with a release tag such as `v0.2.0`.

```sh
dcraft upgrade --to <tag> --approve tool_upgrade
```

In the TUI, run `dcraft` without a command, choose `Tool upgrade`, review the plan and approve it.

dcraft does not update itself in the background. An upgrade happens only when you run the command
above.

## 3. Start and check status

Go to the project folder that holds the Compose file.

```sh
cd ~/my-stack
dcraft          # Interactive screen (TUI). q quit, r refresh
dcraft status   # Print the same status once
dcraft status --json
dcraft --help
```

When run with no command in a place without an interactive terminal, such as a pipe or CI, dcraft
does not open the TUI and fails.
Name a command such as `dcraft status` instead. Exit codes: 0 success, 1 run failure, 2 usage error,
130 interrupted.

## 4. External requirements

- **Docker and Compose are required.** `docker --version` and `docker compose version` must succeed.
  Only `--help` and `--version` work without Docker.
- **Only a local Docker Engine is supported.** `tcp://`, `ssh://` and `http(s)://` remote endpoints
  are refused.
  Docker Desktop's local VM socket counts as local.
- **An AWS Secrets Manager source needs AWS CLI v2 and existing AWS authentication.**
  `aws secretsmanager get-secret-value` must work, and dcraft does not store credentials or run
  `aws configure` for you.
  Without an AWS source, the AWS CLI is not required. Git is needed for `generate-git-hook` (host Git
  script generation), and generating an S3 deployment script (`generate-s3-hook`) needs AWS CLI v2 and
  existing AWS authentication when the generated script runs.
- dcraft does not install Docker. Run tool upgrades yourself with `dcraft upgrade`; there is no
  background auto-update.
- Helper state is stored under `DCRAFT_STATE_DIR` or, by default, macOS
  `~/Library/Application Support/dcraft` and Linux `~/.config/dcraft`. Status inspection does not
  modify the project's Compose files.

## 5. When an error occurs

Install-script errors:

| On-screen message | Next action |
|---|---|
| `install: missing required tools: ...` | Install the missing curl/wget, sha256sum/shasum or install tool with your package manager, then run again |
| `install: unsupported operating system: ...` | Run on macOS or Linux. On Windows, run inside WSL2 |
| `install: unsupported CPU architecture: ...` | Run on x86_64/amd64 or arm64/aarch64 |
| `install: could not download the checksum list: ...` | Check that `SHA256SUMS` is published and that the network works. Nothing is installed without the list |
| `install: SHA256SUMS has no ... entry` | Check that the release has an asset for this platform. Nothing is installed |
| `install: SHA-256 checksum mismatch for ...` | Do not trust the downloaded file; run again. If it continues, check the release assets |
| `install: the staged binary failed to run: ...` | The copy in the install folder did not run. The existing install is unchanged. Check disk and permissions, then run again |
| `install: cannot write to ...` | Choose a writable path with `--dir`. No sudo is used |

Upgrade errors:

| On-screen message | Next action |
|---|---|
| `Could not read the release information.` | Check the network and release address, then run `dcraft upgrade --check` again. The existing executable is not changed |
| `Cannot write to the install location: ...` | Check write permission on the install folder. dcraft does not request administrator rights for you |
| `The downloaded file checksum does not match the published value.` | Download again, or republish the release asset. Nothing is replaced |
| `The new executable did not pass the --version check, so it was not installed.` | Check the release asset and run the same command again. The existing executable stays |
| `The new executable replaced the old one but did not pass the --version check.` | Check the current state with `dcraft --version`. Reinstall the previous tag with `--to` if needed |

Runtime errors:

| On-screen message | Next action |
|---|---|
| `Docker CLI not found.` | Install Docker Desktop (macOS) or Docker Engine (Linux), then check `docker --version` in a new terminal. On WSL2, turn on Docker Desktop's WSL integration |
| `Cannot connect to the Docker Engine.` | Start Docker Desktop or the Docker service, then check `docker info`. Unset a remote `DOCKER_HOST` |
| `No permission to access the Docker Engine.` | On Linux, check the docker group and `/var/run/docker.sock` permission. dcraft does not raise privileges for you |
| `Docker Compose is unavailable.` | Install the Compose plugin or update Docker Desktop, then check `docker compose version` |
| `Remote Docker Engines are not supported.` | Select the local context with `docker context use` and unset `DOCKER_HOST` |
| `No Compose settings were found in the target folder.` | Add `compose.yaml`/`docker-compose.yml` to the folder or pass `--path`. dcraft does not search parent folders |
| `no interactive terminal` | Name a command such as `dcraft status`; add `--json` for machine-readable output |

## 6. Scope of this verification

The install-script contract tests use a fake release to check platform selection, download, checksum
and install for the darwin/amd64, darwin/arm64, linux/amd64 and linux/arm64 combinations, plus the
main error paths. That does not mean a real dcraft executable was run on every one of those
platforms.

Real execution of the executable follows the
[distribution build and platform verification](distribution.md#검증-매트릭스) (Korean). In this
repository's local verification, darwin/arm64, linux/amd64 and linux/arm64 were run for real;
darwin/amd64 received only a cross build and format/metadata checks. The tag release workflow is
configured to run darwin/arm64 on `macos-15` (Apple Silicon) and darwin/amd64 on `macos-15-intel`
(Intel), but this verification did not push a tag, so that execution was not observed (ticket #48).
WSL2 was not run in this verification. Native Windows is not supported.

The Linux container verification assumed Docker Engine outside the container. Docker was not
installed in or connected from the container. This verification does not mean the whole product is
complete or a formally released product.
