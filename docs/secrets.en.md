[한국어](secrets.md) | English

# Secret references (secrets)

dcraft does not store secret values themselves. It stores only the service,
phase, delivery method and source location in the `secrets:` entry of
`.dcraft.yaml`, and reads only the source each run needs.

## Supported range

- Phase: `runtime` (container run) and `build` (BuildKit secret mount).
- Source: `env` (environment variable), `file` (local file), `aws` (AWS Secrets
  Manager).
- Delivery: runtime uses `environment` (container environment) or `file`
  (`/run/secrets/<target>`). Build always uses `file` (BuildKit secret mount).

## Add, list, remove

```sh
# environment variable / local file
dcraft secrets --add -s web --delivery environment --source env --ref DB_PASSWORD
dcraft secrets --add -s worker --delivery file --source file --ref secrets/token.txt

# AWS Secrets Manager (target required)
dcraft secrets --add -s web --delivery environment --source aws \
  --ref prod/db --field database.password --region ap-northeast-2 \
  --aws-profile ops-admin --target DB_PASSWORD
dcraft secrets --add -s builder --phase build --source aws \
  --ref build/token --field token --target BUILD_TOKEN

dcraft secrets
dcraft secrets --json
dcraft secrets --remove -s web --delivery environment --target DB_PASSWORD
```

- `--ref` takes an AWS secret name or a full ARN.
- `--field` is a dot path to **one scalar value** (string, number, true/false)
  inside the JSON SecretString. A key containing `.` is not supported. Omitting
  `--field` delivers the whole SecretString.
- `--region`/`--aws-profile` are optional. When omitted, the AWS CLI settings are
  used. `--profile` is for Compose profiles only, so AWS uses `--aws-profile`.
- An AWS source requires `--target`. dcraft does not derive the target name from
  the secret name or ARN.
- A binary-only source (no SecretString), an empty value or a whitespace-only
  value fails. dcraft does not silently deliver an empty value.

On the interactive screen (`dcraft`), choose service → phase → delivery → source
type → source reference in that order. Choosing AWS adds target, field, region
and profile steps, and field, region and profile can be left empty and skipped
with Enter. Review the result before saving; cancel saves nothing.

`.dcraft.yaml` is reference configuration that can be shared with the team.
Source names, paths and targets are visible, but values and credentials are not
stored. dcraft does not modify existing Compose files or Dockerfiles. `--add`
stores only the reference and checks whether the source exists at run time. If an
existing Compose service already has an `environment:` entry with the same name
or the same `/run/secrets` target, they can conflict; check the target.

## AWS authentication and lookup

- dcraft runs the installed AWS CLI and uses its existing authentication
  (environment variables, the `~/.aws` shared config, SSO, an instance role and
  so on). dcraft does not put credentials in settings, state or generated
  scripts.
- AWS CLI v2 must be on PATH with valid credentials and a region. dcraft does not
  install the CLI or run `aws configure` for you.
- dcraft reads only what the current task actually references. Within one task,
  the same secret is read once per region/profile combination, and the value is
  not stored or compared for the next task.
- `dcraft secrets --add` and listing do not call AWS. `dcraft up` reads runtime
  references, `dcraft restart` reads only file delivery references, and
  `dcraft update` reads build-time references.
- Missing credentials, a missing region, denied permission (IAM/KMS), a missing
  source, a field mismatch, a network failure and an empty value each produce a
  different error. Errors do not print the value, credentials or the full source
  stderr.
- Real AWS API verification must run only with explicitly approved, isolated
  credentials. This version's automated tests used a controlled `aws`
  replacement executable.

## Behavior and lifetime

- Environment delivery: `dcraft up` reads the source value and passes it only in
  the Compose child process environment. A user with Docker read permission can
  read the value in the container environment, and `docker compose config` can
  print the service `environment:` values.
- File delivery: dcraft copies the value with mode 0600 into the stack's
  `secrets/` in the state folder (`DCRAFT_STATE_DIR`) and mounts it read-only at
  `/run/secrets/<target>`. The app must read that path itself; dcraft does not
  guarantee the app consumes the file.
- A file delivery value stays while the container may restart. Removing a
  reference does not delete the file immediately; dcraft cleans it up after a
  successful `dcraft up` that can recreate the service, or after `dcraft down`.
  That way a running container can restart right after removal. Running
  `dcraft up` after removing the reference recreates the service without the
  file and cleans up the old file.
- `dcraft up` and `restart` rewrite file delivery values from the current source
  every time. dcraft does not store or compare earlier values, so it does not
  decide on its own whether the source changed.
- If the source is missing, empty or unreadable, dcraft fails before changing the
  service. Values dcraft reads are hidden in tool output, diagnostics, JSON and
  history (including trailing newline variants). Values an app or user script
  prints itself are not controlled by dcraft. In `dcraft up` live streaming, a
  value split across lines or larger than the 64KB line buffer may not be hidden
  on screen immediately, but captured diagnostics always hide the same value.
- Build-time values are delivered only through a BuildKit secret mount. The
  Dockerfile must consume them with `RUN --mount=type=secret,id=<target>`, and
  dcraft does not edit the Dockerfile. A value change does not invalidate the
  build cache, so rebuild with `dcraft update --no-cache` to apply a new value.
- A diagnostic made outside the session (for example, backup helper container
  output) is hidden with `Runtime.RedactText(target, text)` for the same
  reference value. The helper reads only referenced env/file sources, returns or
  stores no value, and skips missing sources. A diagnostic alone does not
  trigger an AWS lookup. Redaction is best effort and does not cover values
  dcraft did not fetch.

## Move from existing settings

Sensitive values written directly in Compose files or `.env` are not found and
removed by dcraft. Move the value to an external source (environment variable,
file, AWS Secrets Manager) and register a reference with the commands above.
dcraft does not control Docker's own image, container storage or lookup
boundary.
