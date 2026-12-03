package e2e

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rootmyself/dcraft/internal/core"
)

// upgradeResultJSON is the published data.upgrade payload.
type upgradeResultJSON struct {
	Action           string            `json:"action"`
	Outcome          core.Outcome      `json:"outcome"`
	RequiredApproval core.ApprovalKind `json:"required_approval"`
	Diagnostics      []core.Diagnostic `json:"diagnostics"`
	Data             struct {
		Upgrade struct {
			Changed          bool   `json:"changed"`
			Check            bool   `json:"check"`
			CurrentVersion   string `json:"current_version"`
			TargetVersion    string `json:"target_version"`
			Destination      string `json:"destination"`
			ChecksumVerified bool   `json:"checksum_verified"`
			VersionOutput    string `json:"version_output"`
		} `json:"upgrade"`
	} `json:"data"`
}

type fakeRelease struct {
	server *httptest.Server
	mu     sync.Mutex
	paths  []string
	asset  []byte
	tag    string
	goos   string
	goarch string
}

func newFakeRelease(t *testing.T, tag string) *fakeRelease {
	t.Helper()
	release := &fakeRelease{
		tag:    tag,
		goos:   runtime.GOOS,
		goarch: runtime.GOARCH,
		asset:  []byte("#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then\n  echo \"dcraft " + tag + " (commit fake, built unknown, " + runtime.GOOS + "/" + runtime.GOARCH + ", go1.27.4)\"\n  exit 0\nfi\nexit 0\n"),
	}
	sum := sha256.Sum256(release.asset)
	release.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		release.mu.Lock()
		release.paths = append(release.paths, r.URL.Path)
		release.mu.Unlock()
		switch r.URL.Path {
		case "/releases/latest/download/SHA256SUMS":
			fmt.Fprintf(w, "%s  dcraft_%s_%s_%s\n", hex.EncodeToString(sum[:]), tag, runtime.GOOS, runtime.GOARCH)
		case "/releases/latest/download/dcraft_" + runtime.GOOS + "_" + runtime.GOARCH:
			_, _ = w.Write(release.asset)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(release.server.Close)
	return release
}

func (r *fakeRelease) requested(prefix string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, path := range r.paths {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// copyExecutable makes a private copy of the shared test binary so an upgrade
// can never replace the file every other e2e test runs.
func copyExecutable(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(binaryPath)
	if err != nil {
		t.Fatalf("read test binary: %v", err)
	}
	path := filepath.Join(t.TempDir(), "dcraft")
	if err := os.WriteFile(path, data, 0o755); err != nil {
		t.Fatalf("write test binary copy: %v", err)
	}
	return path
}

func runCopied(t *testing.T, binary, dir string, env []string, args ...string) processResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = dir
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			code = exitErr.ExitCode()
		} else {
			t.Fatalf("run %v: %v", args, err)
		}
	}
	return processResult{stdout: stdout.String(), stderr: stderr.String(), code: code}
}

func parseUpgradeResult(t *testing.T, out string) upgradeResultJSON {
	t.Helper()
	var result upgradeResultJSON
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("parse upgrade JSON: %v\n%s", err, out)
	}
	return result
}

func upgradeEnv(t *testing.T, baseURL string) []string {
	return buildEnv(map[string]string{
		"PATH":                    "/usr/bin:/bin",
		"DCRAFT_STATE_DIR":        t.TempDir(),
		"DCRAFT_RELEASE_BASE_URL": baseURL,
		"DCRAFT_LANG":             "ko",
	})
}

func TestUpgradeCheckChangesNothing(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("process upgrade test supports darwin and linux only")
	}
	release := newFakeRelease(t, "v9.9.9")
	binary := copyExecutable(t)
	before, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(binary)
	if err != nil {
		t.Fatal(err)
	}

	res := runCopied(t, binary, t.TempDir(), upgradeEnv(t, release.server.URL), "upgrade", "--check", "--json")
	if res.code != 0 {
		t.Fatalf("exit = %d, stderr=%q", res.code, res.stderr)
	}
	parsed := parseUpgradeResult(t, res.stdout)
	if parsed.Outcome != core.OutcomeSuccess || !parsed.Data.Upgrade.Check || !parsed.Data.Upgrade.Changed {
		t.Fatalf("result = %+v", parsed)
	}
	if parsed.Data.Upgrade.TargetVersion != "v9.9.9" || parsed.Data.Upgrade.ChecksumVerified {
		t.Fatalf("check payload = %+v", parsed.Data.Upgrade)
	}
	if release.requested("/releases/latest/download/dcraft_") {
		t.Fatal("--check downloaded the binary")
	}
	after, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	afterInfo, err := os.Stat(binary)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) || !info.ModTime().Equal(afterInfo.ModTime()) {
		t.Fatal("--check changed the executable")
	}
}

func TestUpgradeWithoutApprovalExitsTwoAndChangesNothing(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("process upgrade test supports darwin and linux only")
	}
	release := newFakeRelease(t, "v9.9.9")
	binary := copyExecutable(t)
	before, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}

	res := runCopied(t, binary, t.TempDir(), upgradeEnv(t, release.server.URL), "upgrade", "--json")
	if res.code != 2 {
		t.Fatalf("exit = %d, want 2 (stderr=%q)", res.code, res.stderr)
	}
	if res.stderr != "" {
		t.Fatalf("JSON mode wrote stderr: %q", res.stderr)
	}
	parsed := parseUpgradeResult(t, res.stdout)
	if parsed.Outcome != core.OutcomeFailure || parsed.RequiredApproval != core.ApprovalToolUpgrade {
		t.Fatalf("result = %+v", parsed)
	}
	if len(parsed.Diagnostics) == 0 || parsed.Diagnostics[0].Category != core.CategoryApprovalRequired {
		t.Fatalf("diagnostics = %+v", parsed.Diagnostics)
	}
	if release.requested("/releases/") {
		t.Fatalf("unapproved run reached the release server: %v", release.paths)
	}
	after, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("unapproved upgrade changed the executable")
	}
}

func TestUpgradeWithApprovalReplacesTheExecutable(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("process upgrade test supports darwin and linux only")
	}
	release := newFakeRelease(t, "v9.9.9")
	binary := copyExecutable(t)
	stateDir := t.TempDir()
	workDir := t.TempDir()
	env := buildEnv(map[string]string{
		"PATH":                    "/usr/bin:/bin",
		"DCRAFT_STATE_DIR":        stateDir,
		"DCRAFT_RELEASE_BASE_URL": release.server.URL,
		"DCRAFT_LANG":             "ko",
	})

	// Ticket #46: the upgrade replaces only the executable. A sentinel in the
	// state folder and a project config must survive byte for byte.
	sentinelPath := filepath.Join(stateDir, "sentinel.txt")
	sentinel := []byte("state sentinel\n")
	if err := os.WriteFile(sentinelPath, sentinel, 0o600); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(workDir, ".dcraft.yaml")
	config := []byte("# keep this file\nenvironment: local\n")
	if err := os.WriteFile(configPath, config, 0o644); err != nil {
		t.Fatal(err)
	}

	res := runCopied(t, binary, workDir, env, "upgrade", "--approve", "tool_upgrade", "--json")
	if res.code != 0 {
		t.Fatalf("exit = %d, stderr=%q stdout=%q", res.code, res.stderr, res.stdout)
	}
	parsed := parseUpgradeResult(t, res.stdout)
	if parsed.Outcome != core.OutcomeSuccess || !parsed.Data.Upgrade.Changed || !parsed.Data.Upgrade.ChecksumVerified {
		t.Fatalf("result = %+v", parsed)
	}
	if parsed.Data.Upgrade.TargetVersion != "v9.9.9" || parsed.Data.Upgrade.CurrentVersion != "dev" {
		t.Fatalf("versions = %+v", parsed.Data.Upgrade)
	}
	if !strings.Contains(parsed.Data.Upgrade.VersionOutput, "v9.9.9") {
		t.Fatalf("version output = %q", parsed.Data.Upgrade.VersionOutput)
	}

	version := runCopied(t, binary, t.TempDir(), buildEnv(nil), "--version")
	if version.code != 0 || !strings.Contains(version.stdout, "v9.9.9") {
		t.Fatalf("installed --version = code %d, %q", version.code, version.stdout)
	}

	assertFileBytes(t, sentinelPath, sentinel)
	assertFileBytes(t, configPath, config)
}

func assertFileBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s changed: got %q, want %q", path, got, want)
	}
}
