// Package upgrade owns dcraft's self-upgrade behavior: it resolves the target
// release from the published checksum list, downloads the versionless asset,
// verifies it, replaces the running executable atomically and checks that the
// installed file runs. The registration unit and its text live in
// internal/features/upgrade, so CLI and TUI expose the same rules.
package upgrade

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"github.com/rootmyself/dcraft/internal/artifacts"
	"github.com/rootmyself/dcraft/internal/buildinfo"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/execx"
	"github.com/rootmyself/dcraft/internal/i18n"
)

const (
	// DefaultReleaseBaseURL is the public release host. It is a fixed address:
	// the feature never calls the GitHub API.
	DefaultReleaseBaseURL = "https://github.com/rootmyself/dcraft"
	binaryMode            = 0o755
	// tempPrefix keeps the temporary directory local to the executable so the
	// final replacement is a same-directory rename.
	tempPrefix = ".dcraft-upgrade-"
)

// tagRe is the accepted --to shape. It mirrors the build script's version
// character set and keeps the value safe for a URL path.
var tagRe = regexp.MustCompile(`^[A-Za-z0-9._+-]+$`)

// Config is the feature's dependency set. Production wires the shared services;
// a test replaces each seam with a deterministic fake.
type Config struct {
	Downloader artifacts.Downloader
	Installer  artifacts.Installer
	Runner     execx.Runner
	// ReleaseBaseURL overrides the public release host. It is a test seam;
	// production uses DefaultReleaseBaseURL and never reads an environment
	// variable for it. The dcraft_e2e build may pass an override for process
	// tests, but that tag is never part of a release build.
	ReleaseBaseURL string
	GOOS           string
	GOARCH         string
	// CurrentVersion is the running build identification. Empty uses
	// buildinfo.Version.
	CurrentVersion string
	// Executable resolves the file to replace, including symlink resolution.
	Executable func() (string, error)
}

// Feature is the self-upgrade behavior.
type Feature struct {
	downloader     artifacts.Downloader
	installer      artifacts.Installer
	runner         execx.Runner
	baseURL        string
	goos           string
	goarch         string
	currentVersion string
	executable     func() (string, error)

	// planned pins the release the last Plan showed. Run consumes it once so
	// the confirmation and the replacement name the same tag even when a newer
	// release is published while the confirmation screen is open.
	plannedMu sync.Mutex
	planned   *plannedDecision
}

// plannedDecision is the one-shot state a plan hands to its matching run.
// latest records whether the plan was for the latest channel (no --to) or an
// explicit tag, because the two have different change semantics.
type plannedDecision struct {
	tag    string
	latest bool
}

// New builds the behavior with production defaults for anything the caller left
// unset.
func New(cfg Config) *Feature {
	if cfg.Downloader == nil {
		cfg.Downloader = artifacts.HTTPDownloader{}
	}
	if cfg.Installer == nil {
		cfg.Installer = artifacts.OSInstaller{}
	}
	if cfg.Runner == nil {
		cfg.Runner = execx.NewOSRunner()
	}
	cfg.ReleaseBaseURL = strings.TrimRight(strings.TrimSpace(cfg.ReleaseBaseURL), "/")
	if cfg.ReleaseBaseURL == "" {
		cfg.ReleaseBaseURL = DefaultReleaseBaseURL
	}
	if cfg.GOOS == "" {
		cfg.GOOS = runtime.GOOS
	}
	if cfg.GOARCH == "" {
		cfg.GOARCH = runtime.GOARCH
	}
	if cfg.CurrentVersion == "" {
		cfg.CurrentVersion = buildinfo.Version
	}
	if cfg.Executable == nil {
		cfg.Executable = executablePath
	}
	return &Feature{
		downloader:     cfg.Downloader,
		installer:      cfg.Installer,
		runner:         cfg.Runner,
		baseURL:        cfg.ReleaseBaseURL,
		goos:           cfg.GOOS,
		goarch:         cfg.GOARCH,
		currentVersion: cfg.CurrentVersion,
		executable:     cfg.Executable,
	}
}

// Info is the machine payload of one upgrade decision or result.
type Info struct {
	Changed          bool   `json:"changed"`
	Check            bool   `json:"check"`
	CurrentVersion   string `json:"current_version"`
	TargetVersion    string `json:"target_version"`
	Destination      string `json:"destination"`
	ChecksumVerified bool   `json:"checksum_verified"`
	VersionOutput    string `json:"version_output"`
}

// Payload is the data of a successful result, published as data.upgrade.
type Payload struct {
	Upgrade Info `json:"upgrade"`
}

// solved is one resolved upgrade decision: what the published release says and
// whether this run should replace anything. It is produced without writing.
type resolved struct {
	info     Info
	assetURL string
	checksum string
	tag      string
}

// Run implements core.Feature. It resolves first; --check and an already-latest
// release stop there without downloading or writing. Any failure before replace
// leaves the original executable untouched.
func (f *Feature) Run(ctx context.Context, in core.Invocation) (any, error) {
	decision, err := f.resolve(ctx, in, f.takePlan())
	if err != nil {
		return nil, err
	}
	if decision.info.Check || !decision.info.Changed {
		return Payload{Upgrade: decision.info}, nil
	}
	return f.apply(ctx, in, decision)
}

// Plan implements core.Planner: the preview resolves the same release and
// target without downloading the binary or writing. It is the screen the CLI
// and TUI show before the tool_upgrade approval.
func (f *Feature) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	decision, err := f.resolve(ctx, in, nil)
	if err != nil {
		return core.Plan{}, err
	}
	f.rememberPlan(plannedDecision{
		tag:    decision.tag,
		latest: strings.TrimSpace(in.Option("to")) == "",
	})
	return core.Plan{Text: i18n.Raw(planText(in.Catalog, decision))}, nil
}

// rememberPlan stores the decision the next Run must use. A later plan replaces
// an earlier one; a direct run without a plan never sees this state.
func (f *Feature) rememberPlan(decision plannedDecision) {
	f.plannedMu.Lock()
	defer f.plannedMu.Unlock()
	f.planned = &decision
}

// takePlan consumes the one-shot plan decision. It returns nil for a direct
// JSON or scripted run that never displayed a plan.
func (f *Feature) takePlan() *plannedDecision {
	f.plannedMu.Lock()
	defer f.plannedMu.Unlock()
	decision := f.planned
	f.planned = nil
	return decision
}

// resolve validates --to, fetches the checksum list, derives the target tag and
// compares it with the running version. It never writes. A pinned decision
// resolves the exact tag the plan showed through the fixed tag path; the pin
// also carries the change semantics the plan used.
func (f *Feature) resolve(ctx context.Context, in core.Invocation, pin *plannedDecision) (resolved, error) {
	cat := in.Catalog
	requested, err := requestedTag(cat, in)
	if err != nil {
		return resolved{}, err
	}
	latest := requested == ""
	tag := requested
	if pin != nil {
		latest = pin.latest
		tag = pin.tag
	}
	// A pinned tag comes from remote checksum metadata rather than --to, so it
	// must not be able to escape the fixed release path.
	if tag != "" && !tagRe.MatchString(tag) {
		return resolved{}, integrityUnavailable(cat, fmt.Errorf("release tag is not a safe URL path: %q", tag))
	}
	destination, err := f.executablePath()
	if err != nil {
		return resolved{}, failure(cat, msgFailed, errDetail(err), failedActions(cat))
	}
	releasePath := f.releasePath(tag)
	checksumsURL := f.baseURL + releasePath + "/SHA256SUMS"
	assetURL := f.baseURL + releasePath + "/dcraft_" + f.goos + "_" + f.goarch

	var target, checksum string
	err = core.RunStage(in.Reporter, "resolve", text(cat, msgStageResolve), func() error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if f.downloader == nil {
			return releaseUnavailable(cat, errors.New("downloader is not configured"))
		}
		listing, err := f.downloader.Get(ctx, checksumsURL)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return releaseUnavailable(cat, err)
		}
		target, checksum, err = findChecksum(listing, tag, f.goos, f.goarch)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return integrityUnavailable(cat, err)
		}
		return nil
	})
	if err != nil {
		return resolved{}, err
	}

	check := in.BoolOption("check")
	changed := !sameTag(f.currentVersion, target)
	if latest {
		changed = newerThan(f.currentVersion, target)
	}
	return resolved{
		info: Info{
			Changed:        changed,
			Check:          check,
			CurrentVersion: f.currentVersion,
			TargetVersion:  target,
			Destination:    destination,
		},
		assetURL: assetURL,
		checksum: checksum,
		tag:      target,
	}, nil
}

// apply downloads, verifies, replaces and rechecks. The temporary directory sits
// next to the executable, so creating it is also the write-permission check and
// the installation is one same-directory rename.
func (f *Feature) apply(ctx context.Context, in core.Invocation, decision resolved) (any, error) {
	cat := in.Catalog
	dir := filepath.Dir(decision.info.Destination)
	var tmpDir, assetPath string
	defer func() {
		if tmpDir != "" {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	err := core.RunStage(in.Reporter, "download", text(cat, msgStageDownload), func() error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		tmp, err := os.MkdirTemp(dir, tempPrefix+"*")
		if err != nil {
			return installLocationFailure(cat, err, dir)
		}
		tmpDir = tmp
		assetPath = filepath.Join(tmp, "dcraft")
		if f.downloader == nil {
			return downloadFailure(cat, errors.New("downloader is not configured"))
		}
		if err := f.downloader.Download(ctx, decision.assetURL, assetPath); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return downloadFailure(cat, err)
		}
		info, err := os.Stat(assetPath)
		if err != nil {
			return downloadFailure(cat, err)
		}
		if info.Size() == 0 {
			return downloadFailure(cat, errors.New("downloaded file is empty"))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	err = core.RunStage(in.Reporter, "verify", text(cat, msgStageVerify), func() error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		sum, err := sha256File(assetPath)
		if err != nil {
			return integrityUnavailable(cat, err)
		}
		if !strings.EqualFold(sum, decision.checksum) {
			return integrityMismatch(cat, fmt.Errorf("sha256 %s does not match published %s", sum, decision.checksum))
		}
		if err := os.Chmod(assetPath, binaryMode); err != nil {
			return installLocationFailure(cat, err, dir)
		}
		output, err := f.runVersion(ctx, assetPath)
		if err != nil || !versionMatches(output, decision.info.TargetVersion) {
			return verifyPendingFailure(cat, versionDetail(output, err, decision.info.TargetVersion))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	err = core.RunStage(in.Reporter, "replace", text(cat, msgStageReplace), func() error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if f.installer == nil {
			return failure(cat, msgFailed, "installer is not configured", failedActions(cat))
		}
		if err := f.installer.ReplaceAtomic(assetPath, decision.info.Destination, binaryMode); err != nil {
			return installLocationFailure(cat, err, dir)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var output string
	err = core.RunStage(in.Reporter, "recheck", text(cat, msgStageRecheck), func() error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		out, err := f.runVersion(ctx, decision.info.Destination)
		if err != nil || !versionMatches(out, decision.info.TargetVersion) {
			return verifyInstalledFailure(cat, versionDetail(out, err, decision.info.TargetVersion))
		}
		output = out
		return nil
	})
	if err != nil {
		return nil, err
	}

	info := decision.info
	info.ChecksumVerified = true
	info.VersionOutput = output
	return Payload{Upgrade: info}, nil
}

// executablePath resolves the running file and follows symlinks, so replacing a
// link target never writes a shared `dcraft -> versions/...` layout into a
// different location than the one that runs.
func executablePath() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(resolved) == "" {
		return "", errors.New("executable path is empty")
	}
	return resolved, nil
}

func (f *Feature) executablePath() (string, error) {
	path, err := f.executable()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(path) == "" {
		return "", errors.New("executable path is empty")
	}
	return path, nil
}

// releasePath is the fixed release address for the latest release or an
// explicit tag. The latest path never carries a tag: GitHub's `latest` rule is
// what excludes prereleases and drafts from automatic upgrades.
func (f *Feature) releasePath(tag string) string {
	if tag == "" {
		return "/releases/latest/download"
	}
	return "/releases/download/" + tag
}

// requestedTag validates --to. Empty means the latest stable release.
func requestedTag(cat *i18n.Catalog, in core.Invocation) (string, error) {
	tag := strings.TrimSpace(in.Option("to"))
	if tag == "" {
		return "", nil
	}
	if !tagRe.MatchString(tag) {
		return "", core.Fail(core.Diagnostic{
			Category:    core.CategoryInvalidOption,
			Severity:    core.SeverityError,
			Message:     text(cat, msgInvalidTo, tag),
			Detail:      tag,
			NextActions: []string{text(cat, msgInvalidToNext)},
		})
	}
	return tag, nil
}

// findChecksum reads the published SHA256SUMS. An explicit tag names its exact
// versioned entry; the latest mode finds the one versioned entry for this
// platform and derives the tag from its name. The binary itself is always the
// versionless copy, verified with the versioned entry's checksum.
func findChecksum(listing []byte, tag, goos, goarch string) (string, string, error) {
	suffix := "_" + goos + "_" + goarch
	wantName := ""
	if tag != "" {
		wantName = "dcraft_" + tag + suffix
	}
	matches := map[string]string{}
	for _, line := range strings.Split(string(listing), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(fields[0])
		name := fields[1]
		if !strings.HasPrefix(name, "dcraft_") || !strings.HasSuffix(name, suffix) {
			continue
		}
		rest := strings.TrimPrefix(name, "dcraft_")
		entryTag := strings.TrimSuffix(rest, suffix)
		if entryTag == rest || entryTag == "" {
			// The versionless copy is never listed by the build; skip it if a
			// listing built with a glob includes it rather than treating its
			// platform suffix as a tag.
			continue
		}
		if tag != "" && name != wantName {
			continue
		}
		if !isSHA256(sum) {
			return "", "", fmt.Errorf("checksum for %s is not a SHA-256 hex value", name)
		}
		if _, exists := matches[entryTag]; exists {
			return "", "", fmt.Errorf("checksum list has more than one entry for %s/%s", goos, goarch)
		}
		matches[entryTag] = sum
	}
	if len(matches) == 0 {
		return "", "", fmt.Errorf("checksum list has no dcraft_%s entry for %s/%s", tagOrAny(tag), goos, goarch)
	}
	if len(matches) > 1 {
		return "", "", fmt.Errorf("checksum list is ambiguous for %s/%s: %d entries", goos, goarch, len(matches))
	}
	for entryTag, sum := range matches {
		return entryTag, sum, nil
	}
	return "", "", errors.New("checksum list has no usable entry")
}

func tagOrAny(tag string) string {
	if tag == "" {
		return "<tag>"
	}
	return tag
}

func isSHA256(value string) bool {
	if len(value) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func sha256File(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// runVersion executes the candidate or installed file and returns its trimmed
// --version text. A non-zero exit is an error even though the runner reports it
// in the result.
func (f *Feature) runVersion(ctx context.Context, path string) (string, error) {
	if f.runner == nil {
		return "", errors.New("runner is not configured")
	}
	result, err := f.runner.Run(ctx, execx.Command{Name: path, Args: []string{"--version"}})
	if err != nil {
		return "", err
	}
	output := strings.TrimSpace(string(result.Stdout))
	if output == "" {
		output = strings.TrimSpace(result.Combined())
	}
	if !result.Succeeded() {
		return output, fmt.Errorf("--version exited %d: %s", result.ExitCode, output)
	}
	return output, nil
}

// versionMatches requires the second field of the version line to equal the
// target tag, so a mislabeled asset or a wrapper that prints another version is
// never installed.
func versionMatches(output, target string) bool {
	fields := strings.Fields(output)
	if len(fields) < 2 {
		return false
	}
	return fields[1] == target
}

func versionDetail(output string, err error, target string) string {
	switch {
	case err != nil:
		return errDetail(err)
	case strings.TrimSpace(output) == "":
		return "no --version output"
	default:
		return fmt.Sprintf("version output %q does not name %s", output, target)
	}
}

func errDetail(err error) string {
	if err == nil {
		return ""
	}
	const max = 500
	text := err.Error()
	if len(text) > max {
		return text[:max] + "…"
	}
	return text
}

// Diagnostic builders keep each failure category, message and next actions in
// one place. The original executable is untouched before the replace stage, so
// every pre-replace failure can say that plainly.
func failure(cat *i18n.Catalog, id i18n.MsgID, detail string, actions []string) error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryUpgradeFailed,
		Severity:    core.SeverityError,
		Message:     text(cat, id),
		Detail:      detail,
		NextActions: actions,
	})
}

func failedActions(cat *i18n.Catalog) []string {
	return []string{text(cat, msgFailedNextCheck), text(cat, msgFailedNextRetry)}
}

func releaseUnavailable(cat *i18n.Catalog, cause error) error {
	return core.FailCause(cause, core.Diagnostic{
		Category:    core.CategoryUpgradeReleaseUnavailable,
		Severity:    core.SeverityError,
		Message:     text(cat, msgReleaseUnavail),
		Detail:      errDetail(cause),
		NextActions: []string{text(cat, msgReleaseNextNet), text(cat, msgReleaseNextRetry), text(cat, msgNoChangeNext)},
	})
}

func downloadFailure(cat *i18n.Catalog, cause error) error {
	return core.FailCause(cause, core.Diagnostic{
		Category:    core.CategoryUpgradeDownloadFailed,
		Severity:    core.SeverityError,
		Message:     text(cat, msgDownloadFailed),
		Detail:      errDetail(cause),
		NextActions: []string{text(cat, msgDownloadNext), text(cat, msgNoChangeNext)},
	})
}

func integrityUnavailable(cat *i18n.Catalog, cause error) error {
	return core.FailCause(cause, core.Diagnostic{
		Category:    core.CategoryUpgradeIntegrityUnavail,
		Severity:    core.SeverityError,
		Message:     text(cat, msgIntegrityMissing),
		Detail:      errDetail(cause),
		NextActions: []string{text(cat, msgIntegrityNext), text(cat, msgNoChangeNext)},
	})
}

func integrityMismatch(cat *i18n.Catalog, cause error) error {
	return core.FailCause(cause, core.Diagnostic{
		Category:    core.CategoryUpgradeIntegrityMismatch,
		Severity:    core.SeverityError,
		Message:     text(cat, msgIntegrityMismatch),
		Detail:      errDetail(cause),
		NextActions: []string{text(cat, msgIntegrityRetry), text(cat, msgNoChangeNext)},
	})
}

func installLocationFailure(cat *i18n.Catalog, cause error, dir string) error {
	if !artifacts.IsPermissionError(cause) && !errors.Is(cause, fs.ErrPermission) {
		return failure(cat, msgFailed, errDetail(cause), failedActions(cat))
	}
	return core.FailCause(cause, core.Diagnostic{
		Category:    core.CategoryUpgradePermission,
		Severity:    core.SeverityError,
		Message:     text(cat, msgPermission, dir),
		Detail:      errDetail(cause),
		NextActions: []string{text(cat, msgPermissionNextOne), text(cat, msgPermissionNextTwo), text(cat, msgPermissionNextNo)},
	})
}

func verifyPendingFailure(cat *i18n.Catalog, detail string) error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryUpgradeVerifyFailed,
		Severity:    core.SeverityError,
		Message:     text(cat, msgVerifyPending),
		Detail:      detail,
		NextActions: []string{text(cat, msgVerifyPendingNext), text(cat, msgVerifyRetry)},
	})
}

func verifyInstalledFailure(cat *i18n.Catalog, detail string) error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryUpgradeVerifyFailed,
		Severity:    core.SeverityError,
		Message:     text(cat, msgVerifyInstalled),
		Detail:      detail,
		NextActions: []string{text(cat, msgVerifyManual), text(cat, msgVerifyRetry)},
	})
}

// planText is the read-only preview. It states the same target and effect the
// run will use and never claims the check downloaded or changed anything.
func planText(cat *i18n.Catalog, decision resolved) string {
	header := MsgPlanHeader
	if decision.info.Check {
		header = MsgPlanHeaderCheck
	}
	lines := []string{
		text(cat, header),
		text(cat, MsgPlanSource, decision.assetURL),
		text(cat, MsgPlanCurrent, decision.info.CurrentVersion),
		text(cat, MsgPlanTarget, decision.info.TargetVersion),
		text(cat, MsgPlanDestination, decision.info.Destination),
		text(cat, MsgPlanPermission, filepath.Dir(decision.info.Destination)),
	}
	if decision.info.Check {
		if decision.info.Changed {
			lines = append(lines, text(cat, MsgPlanCheckChange))
		} else {
			lines = append(lines, text(cat, MsgPlanCheckSame))
		}
		lines = append(lines, text(cat, MsgPlanCheckEffect))
		return strings.Join(lines, "\n")
	}
	if decision.info.Changed {
		lines = append(lines, text(cat, MsgPlanChange), text(cat, MsgPlanEffect))
	} else {
		lines = append(lines, text(cat, MsgPlanNoChange))
	}
	return strings.Join(lines, "\n")
}
