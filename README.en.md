[한국어](README.md) | English

# dcraft

dcraft is a single-binary tool that inspects, runs, stops, updates and backs up the Docker Compose stack in the current folder.
Run it without a command to open the interactive screen (TUI); with a command it prints only the result.

> **In development.** This does not mean the product is complete or a stable general release.
> Releases are published from `v*` tags and may be prereleases.

## Install and upgrade

Download the install script, inspect it, then run it.

```sh
curl -fsSL https://raw.githubusercontent.com/rootmyself/dcraft/main/scripts/install.sh -o dcraft-install.sh
less dcraft-install.sh   # inspect the downloaded script
sh dcraft-install.sh
```

macOS (Apple Silicon, Intel), Linux (x86_64, arm64) and WSL2 are supported. Native Windows is not
supported. For install locations and the direct download for restricted networks, see
[Install and get started](docs/install.en.md).

An upgrade replaces only the executable and leaves the state folder, settings and rollback records
in place.

```sh
dcraft upgrade --check                              # Check for a change; no file is changed
dcraft upgrade --approve tool_upgrade               # Replace with the latest stable release
dcraft upgrade --to <tag> --approve tool_upgrade    # Switch to or roll back to a specific version
```

## Features

| Area | Commands | What they do |
|---|---|---|
| Inspect | `status`, `logs`, `exec` | Show service state and connection details, read logs, run a command in a running instance |
| Operate | `up`, `stop`, `restart`, `down` | Start, stop, restart and remove the stack |
| Update | `update`, `rollback` | Build and fetch images and apply only changed containers; return to the last good update |
| Data | `backup`, `restore` | Back up volumes, bind folders and images; restore from a verified backup |
| Settings | `init`, `environments`, `secrets`, `hooks` | Create a Compose file, environment aliases, secret source references, scripts around up/update |
| Script generation | `generate-git-hook`, `generate-s3-hook` | Generate reviewable Git and S3 deployment scripts |
| Tools | `install-compose`, `language`, `upgrade` | Install a missing Docker Compose; show and change the interface language; upgrade the dcraft executable itself |

Installing Compose, trusting a script, returning to a previous version, restoring data, overwriting files and upgrading the tool need explicit approval (`--approve`).

## Usage

Run dcraft in a project folder that has a Compose file.

```sh
cd ~/my-stack
dcraft                 # Interactive screen (TUI)
dcraft status          # Print the state once
dcraft status --json   # Machine-readable JSON
dcraft --help          # All commands and flags
```

Exit codes: 0 success, 1 run failure, 2 usage error, 130 interrupted.

## Requirements

- macOS (Apple Silicon, Intel), Linux (x86_64, arm64) or WSL2. Native Windows is not supported.
- Docker and Docker Compose. Only a local Docker Engine is supported.
- AWS CLI v2, only for AWS Secrets Manager sources or S3 deployment scripts.

## Language

dcraft speaks Korean and English. It applies the `--lang` flag, then the `DCRAFT_LANG` environment variable, then the stored setting, then the system locale.

```sh
dcraft --lang en status    # English for this run only
dcraft language            # Show the active language and why it won
dcraft language --set ko   # Store Korean
```

## Documentation

- [Install and get started](docs/install.en.md): install script, first run, tool upgrade, troubleshooting
- [Secret references](docs/secrets.en.md): environment variable, file and AWS Secrets Manager sources
- [Release note rules](docs/releases/README.md): note file names and the prerelease rule

## Development

Requires Go 1.27.4 or later.

```sh
go build ./cmd/dcraft            # Binary for the current platform
go test ./...                    # All tests, including process-level tests
scripts/tui-golden.sh -check     # Check that the TUI snapshots are current
```

Use `scripts/build.sh` for release builds. See [Distribution builds](docs/distribution.md) (Korean).

Design documents:

- [Architecture and feature contract](docs/architecture.md)
- [Internationalization contract](docs/i18n.md)
- [Host-script generator contract](docs/host-script-generators.md)
- [Copy tone guide](docs/copy-tone.en.md)

## Release

Releases are published as public GitHub Releases from `v*` tags. The maintainer prepares the
release notes and pushes the tag; the workflow then runs verification and publishing in order.
See [Distribution builds](docs/distribution.md) for the full procedure and
[release note rules](docs/releases/README.md) (Korean) for the note format.

1. Prepare the release notes at `docs/releases/<tag>.md`. The file must be part of the commit the tag
   points to. Without it, generated notes are used instead.
2. Pushing a `v*` tag runs `.github/workflows/release.yml`. The `test` job checks gofmt, then runs
   `go vet ./...`, `go build ./...`, `go test ./internal/...`, `scripts/tui-golden.sh -check` and
   `go test ./test/dist`.
3. The `build` job runs `scripts/build.sh` with `VERSION=<tag>` and `COPY_UNVERSIONED=1`, then
   uploads `dist/` as a workflow artifact.
4. The `macos-verify` job runs each architecture's binary on `macos-15` (arm64) and
   `macos-15-intel` (amd64). It executes `--version`, `--help` and an empty-folder `status --json`
   with the `no_configuration` diagnostic. Both runs must pass before the next step.
5. The `release` job publishes a public GitHub Release with `gh release create`. It has ten assets:
   four versioned binaries `dcraft_<tag>_<os>_<arch>`, four byte-identical unversioned copies
   `dcraft_<os>_<arch>`, `SHA256SUMS` (checksums of the four versioned binaries) and
   `build-info.json`.
6. A failure in any step means no release is created. On branch pushes and pull requests,
   `.github/workflows/test.yml` runs the same tests.

A hyphen after the `v` in the tag (for example `v0.1.0-rc.1`) publishes a prerelease that is not
returned by `releases/latest`. `dcraft upgrade` targets the latest stable release by default; name a
prerelease or an older version only with `--to <tag>`. Publishing uses only the repository's default
`GITHUB_TOKEN` (`contents: write`), with no custom secret and no third-party release action.
Creating tags, pushing them and publishing releases happen only after the maintainer approves them
explicitly.

## License

No license has been chosen yet.
