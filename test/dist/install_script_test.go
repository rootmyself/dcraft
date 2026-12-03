package dist_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

const (
	installScriptPath = "scripts/install.sh"
	installLatestTag  = "v1.2.3"
	installOldTag     = "v0.9.0"
)

type installPlatform struct {
	goos   string
	goarch string
}

var installPlatforms = []installPlatform{
	{"darwin", "amd64"},
	{"darwin", "arm64"},
	{"linux", "amd64"},
	{"linux", "arm64"},
}

// installRelease is a fake GitHub release endpoint. It serves the versionless
// assets under /latest/download and /download/<tag> and generates SHA256SUMS
// from the versioned asset names, mirroring the real release layout.
type installRelease struct {
	mu          sync.Mutex
	latest      string
	assets      map[string]map[string][]byte
	missingSums bool
	tampered    map[string]bool
	requests    []string
}

func newInstallRelease(t *testing.T, tags ...string) *installRelease {
	t.Helper()
	if len(tags) == 0 {
		t.Fatal("newInstallRelease needs at least one tag")
	}
	r := &installRelease{
		latest:   tags[0],
		assets:   make(map[string]map[string][]byte, len(tags)),
		tampered: make(map[string]bool),
	}
	for _, tag := range tags {
		r.assets[tag] = installAssets(tag)
	}
	return r
}

func installAssets(tag string) map[string][]byte {
	assets := make(map[string][]byte, len(installPlatforms))
	for _, p := range installPlatforms {
		line := "dcraft " + tag + " (fake " + p.goos + "/" + p.goarch + ")"
		body := "#!/bin/sh\nprintf '%s\\n' '" + line + "'\n"
		assets["dcraft_"+p.goos+"_"+p.goarch] = []byte(body)
	}
	return assets
}

func (r *installRelease) checksums(tag string) []byte {
	var b strings.Builder
	for _, p := range installPlatforms {
		versionless := "dcraft_" + p.goos + "_" + p.goarch
		body, ok := r.assets[tag][versionless]
		if !ok {
			continue
		}
		versioned := "dcraft_" + tag + "_" + p.goos + "_" + p.goarch
		sum := sha256.Sum256(body)
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(sum[:]), versioned)
	}
	return []byte(b.String())
}

func (r *installRelease) start(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(r.serve))
	t.Cleanup(srv.Close)
	return srv
}

func (r *installRelease) serve(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.requests = append(r.requests, req.URL.Path)
	latest := r.latest
	r.mu.Unlock()

	tag, asset, ok := r.lookup(req.URL.Path, latest)
	if !ok {
		http.NotFound(w, req)
		return
	}
	if asset == "SHA256SUMS" {
		if r.missingSums {
			http.NotFound(w, req)
			return
		}
		w.Write(r.checksums(tag))
		return
	}
	body, ok := r.assets[tag][asset]
	if !ok {
		http.NotFound(w, req)
		return
	}
	if r.tampered[asset] {
		body = append(append([]byte(nil), body...), []byte("# tampered\n")...)
	}
	w.Write(body)
}

func (r *installRelease) lookup(path, latest string) (tag, asset string, ok bool) {
	const latestPrefix = "/latest/download/"
	const versionedPrefix = "/download/"
	if strings.HasPrefix(path, latestPrefix) {
		asset = strings.TrimPrefix(path, latestPrefix)
		if asset == "" {
			return "", "", false
		}
		return latest, asset, true
	}
	if strings.HasPrefix(path, versionedPrefix) {
		rest := strings.TrimPrefix(path, versionedPrefix)
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return "", "", false
		}
		return parts[0], parts[1], true
	}
	return "", "", false
}

func (r *installRelease) setLatest(tag string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.latest = tag
}

func (r *installRelease) wasRequested(path string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, got := range r.requests {
		if got == path {
			return true
		}
	}
	return false
}

func (r *installRelease) requestCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.requests)
}

type installEnv map[string]string

func (e installEnv) list() []string {
	keys := make([]string, 0, len(e))
	for key := range e {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(e))
	for _, key := range keys {
		out = append(out, key+"="+e[key])
	}
	return out
}

type installFixture struct {
	env       installEnv
	home      string
	systemDir string
}

// newInstallFixture isolates every path the script can touch: HOME, TMPDIR,
// the default system directory, and PATH. The fake uname sits first in PATH so
// platform tests exercise the real detection branch.
func newInstallFixture(t *testing.T, releaseURL string) *installFixture {
	t.Helper()
	home := t.TempDir()
	tmpDir := t.TempDir()
	toolsDir := t.TempDir()
	systemDir := filepath.Join(t.TempDir(), "system-bin")
	if err := os.Mkdir(systemDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFakeUname(t, toolsDir)

	path := os.Getenv("PATH")
	if path == "" {
		path = "/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"
	}
	return &installFixture{
		env: installEnv{
			"PATH":                      toolsDir + ":" + path,
			"HOME":                      home,
			"TMPDIR":                    tmpDir,
			"LC_ALL":                    "C",
			"DCRAFT_INSTALL_BASE_URL":   releaseURL,
			"DCRAFT_INSTALL_OS":         "darwin",
			"DCRAFT_INSTALL_ARCH":       "arm64",
			"DCRAFT_INSTALL_SYSTEM_DIR": systemDir,
			"FAKE_UNAME_S":              "Darwin",
			"FAKE_UNAME_M":              "arm64",
		},
		home:      home,
		systemDir: systemDir,
	}
}

func writeFakeUname(t *testing.T, dir string) {
	t.Helper()
	body := "#!/bin/sh\n" +
		"case \"${1:-}\" in\n" +
		"  -s) printf '%s\\n' \"${FAKE_UNAME_S:-Darwin}\" ;;\n" +
		"  -m) printf '%s\\n' \"${FAKE_UNAME_M:-arm64}\" ;;\n" +
		"  *) exit 1 ;;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(dir, "uname"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func runInstall(t *testing.T, f *installFixture, args ...string) processResult {
	t.Helper()
	script := filepath.Join(moduleRoot(t), installScriptPath)
	return runProcess(t, "sh", t.TempDir(), f.env.list(), nil, append([]string{script}, args...)...)
}

func installedBinary(dir string) string {
	return filepath.Join(dir, "dcraft")
}

func readInstalled(t *testing.T, dir string) []byte {
	t.Helper()
	data, err := os.ReadFile(installedBinary(dir))
	if err != nil {
		t.Fatalf("read installed binary: %v", err)
	}
	return data
}

func assertNoInstallArtifacts(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	for _, entry := range entries {
		if entry.Name() == "dcraft" {
			t.Errorf("unexpected install artifact left behind: %s", filepath.Join(dir, entry.Name()))
		}
	}
	assertNoStagedArtifacts(t, dir)
}

func assertNoStagedArtifacts(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".dcraft-install.") {
			t.Errorf("unexpected staged install file left behind: %s", filepath.Join(dir, entry.Name()))
		}
	}
}

func requireSuccess(t *testing.T, res processResult) {
	t.Helper()
	if res.code != 0 {
		t.Fatalf("install script failed with exit %d\nstdout:\n%s\nstderr:\n%s", res.code, res.stdout, res.stderr)
	}
}

func requireFailure(t *testing.T, res processResult) {
	t.Helper()
	if res.code == 0 {
		t.Fatalf("install script succeeded unexpectedly\nstdout:\n%s\nstderr:\n%s", res.stdout, res.stderr)
	}
}

func requireText(t *testing.T, got, want string, field string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Errorf("%s does not contain %q\n%s", field, want, got)
	}
}

func TestInstallScriptSyntax(t *testing.T) {
	script := filepath.Join(moduleRoot(t), installScriptPath)
	info, err := os.Stat(script)
	if err != nil {
		t.Fatalf("stat %s: %v", script, err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Errorf("%s is not executable", script)
	}
	data, err := os.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("#!/bin/sh\n")) {
		t.Errorf("%s does not start with #!/bin/sh", script)
	}
	shells := []string{"sh"}
	if dash, err := exec.LookPath("dash"); err == nil {
		shells = append(shells, dash)
	}
	for _, shell := range shells {
		out, err := exec.Command(shell, "-n", script).CombinedOutput()
		if err != nil {
			t.Errorf("%s -n %s: %v\n%s", shell, script, err, out)
		}
	}
}

func TestInstallScriptDetectsPlatforms(t *testing.T) {
	cases := []struct {
		unameS string
		unameM string
		goos   string
		goarch string
	}{
		{"Darwin", "x86_64", "darwin", "amd64"},
		{"Darwin", "arm64", "darwin", "arm64"},
		{"Linux", "x86_64", "linux", "amd64"},
		{"Linux", "aarch64", "linux", "arm64"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.goos+"_"+tc.goarch, func(t *testing.T) {
			release := newInstallRelease(t, installLatestTag)
			srv := release.start(t)
			f := newInstallFixture(t, srv.URL)
			delete(f.env, "DCRAFT_INSTALL_OS")
			delete(f.env, "DCRAFT_INSTALL_ARCH")
			f.env["FAKE_UNAME_S"] = tc.unameS
			f.env["FAKE_UNAME_M"] = tc.unameM
			dir := filepath.Join(f.home, "installed")

			res := runInstall(t, f, "--dir", dir)
			requireSuccess(t, res)

			wantAsset := "dcraft_" + tc.goos + "_" + tc.goarch
			if !release.wasRequested("/latest/download/" + wantAsset) {
				t.Errorf("release server did not receive /latest/download/%s", wantAsset)
			}
			if got, want := readInstalled(t, dir), release.assets[installLatestTag][wantAsset]; !bytes.Equal(got, want) {
				t.Errorf("installed binary differs from %s asset", wantAsset)
			}
			requireText(t, res.stdout, "fake "+tc.goos+"/"+tc.goarch, "stdout")
		})
	}
}

func TestInstallScriptRejectsUnsupportedPlatform(t *testing.T) {
	cases := []struct {
		name   string
		unameS string
		unameM string
		want   []string
	}{
		{
			name:   "windows-native",
			unameS: "MINGW64_NT-10.0-19045",
			unameM: "x86_64",
			want:   []string{"unsupported operating system", "MINGW64_NT-10.0-19045", "WSL2"},
		},
		{
			name:   "freebsd",
			unameS: "FreeBSD",
			unameM: "amd64",
			want:   []string{"unsupported operating system", "FreeBSD"},
		},
		{
			name:   "unknown-arch",
			unameS: "Darwin",
			unameM: "i686",
			want:   []string{"unsupported CPU architecture", "i686", "amd64", "arm64"},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			release := newInstallRelease(t, installLatestTag)
			srv := release.start(t)
			f := newInstallFixture(t, srv.URL)
			delete(f.env, "DCRAFT_INSTALL_OS")
			delete(f.env, "DCRAFT_INSTALL_ARCH")
			f.env["FAKE_UNAME_S"] = tc.unameS
			f.env["FAKE_UNAME_M"] = tc.unameM
			dir := filepath.Join(f.home, "installed")

			res := runInstall(t, f, "--dir", dir)
			requireFailure(t, res)
			for _, want := range tc.want {
				requireText(t, res.stderr, want, "stderr")
			}
			if count := release.requestCount(); count != 0 {
				t.Errorf("release server received %d requests before the platform check", count)
			}
			assertNoInstallArtifacts(t, dir)
		})
	}
}

func TestInstallScriptRejectsMissingChecksumList(t *testing.T) {
	release := newInstallRelease(t, installLatestTag)
	release.missingSums = true
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	dir := filepath.Join(f.home, "installed")

	res := runInstall(t, f, "--dir", dir)
	requireFailure(t, res)
	requireText(t, res.stderr, "SHA256SUMS", "stderr")
	assertNoInstallArtifacts(t, dir)
}

func TestInstallScriptRejectsTamperedBinary(t *testing.T) {
	release := newInstallRelease(t, installLatestTag)
	release.tampered["dcraft_darwin_arm64"] = true
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	dir := filepath.Join(f.home, "installed")

	res := runInstall(t, f, "--dir", dir)
	requireFailure(t, res)
	requireText(t, res.stderr, "checksum mismatch", "stderr")
	assertNoInstallArtifacts(t, dir)
}

func TestInstallScriptRejectsChecksumListWithoutPlatform(t *testing.T) {
	release := newInstallRelease(t, installLatestTag)
	delete(release.assets[installLatestTag], "dcraft_darwin_arm64")
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	dir := filepath.Join(f.home, "installed")

	res := runInstall(t, f, "--dir", dir)
	requireFailure(t, res)
	requireText(t, res.stderr, "dcraft_*_darwin_arm64", "stderr")
	assertNoInstallArtifacts(t, dir)
}

func TestInstallScriptRerunReplacesInPlace(t *testing.T) {
	release := newInstallRelease(t, installLatestTag)
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	dir := filepath.Join(f.home, "nested", "bin")

	f.env["DCRAFT_INSTALL_DIR"] = dir
	first := runInstall(t, f)
	requireSuccess(t, first)
	firstData := readInstalled(t, dir)

	second := runInstall(t, f, "--dir", dir)
	requireSuccess(t, second)
	if got := readInstalled(t, dir); !bytes.Equal(got, firstData) {
		t.Error("re-running the installer changed the installed bytes")
	}
	if count := release.requestCount(); count != 4 {
		t.Errorf("release requests = %d, want 4 (sums and binary twice)", count)
	}
	info, err := os.Stat(installedBinary(dir))
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o755 {
		t.Errorf("installed mode = %o, want 755", got)
	}
	assertNoStagedArtifacts(t, dir)
}

func TestInstallScriptExplicitDirectoryAndVersion(t *testing.T) {
	release := newInstallRelease(t, installLatestTag, installOldTag)
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	dir := filepath.Join(f.home, "custom", "bin")

	latest := runInstall(t, f, "--dir", dir)
	requireSuccess(t, latest)
	if got, want := readInstalled(t, dir), release.assets[installLatestTag]["dcraft_darwin_arm64"]; !bytes.Equal(got, want) {
		t.Error("latest install did not contain the latest release asset")
	}

	old := runInstall(t, f, "--dir", dir, "--version", installOldTag)
	requireSuccess(t, old)
	if got, want := readInstalled(t, dir), release.assets[installOldTag]["dcraft_darwin_arm64"]; !bytes.Equal(got, want) {
		t.Error("--version install did not replace the binary with the requested release")
	}
	if !release.wasRequested("/download/" + installOldTag + "/SHA256SUMS") {
		t.Errorf("release server did not receive the %s checksum list", installOldTag)
	}
	if !release.wasRequested("/download/" + installOldTag + "/dcraft_darwin_arm64") {
		t.Errorf("release server did not receive the %s binary", installOldTag)
	}
	requireText(t, old.stdout, "dcraft "+installOldTag+" (fake darwin/arm64)", "stdout")
	info, err := os.Stat(installedBinary(dir))
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o755 {
		t.Errorf("installed mode = %o, want 755", got)
	}
}

func TestInstallScriptRejectsUnsafeVersion(t *testing.T) {
	release := newInstallRelease(t, installLatestTag)
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	dir := filepath.Join(f.home, "installed")

	res := runInstall(t, f, "--dir", dir, "--version", "../../etc")
	requireFailure(t, res)
	requireText(t, res.stderr, "invalid version tag", "stderr")
	if count := release.requestCount(); count != 0 {
		t.Errorf("release server received %d requests for an invalid version", count)
	}
	assertNoInstallArtifacts(t, dir)
}

func TestInstallScriptDefaultsToSystemDirectory(t *testing.T) {
	release := newInstallRelease(t, installLatestTag)
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)

	res := runInstall(t, f)
	requireSuccess(t, res)
	if got, want := readInstalled(t, f.systemDir), release.assets[installLatestTag]["dcraft_darwin_arm64"]; !bytes.Equal(got, want) {
		t.Error("default install did not use the writable system directory")
	}
	if _, err := os.Stat(filepath.Join(f.home, ".local", "bin", "dcraft")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("home fallback unexpectedly exists: %v", err)
	}
}

func TestInstallScriptFallsBackToHome(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write to a read-only directory")
	}
	release := newInstallRelease(t, installLatestTag)
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	if err := os.Chmod(f.systemDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(f.systemDir, 0o755) })

	res := runInstall(t, f)
	requireSuccess(t, res)
	homeDir := filepath.Join(f.home, ".local", "bin")
	if got, want := readInstalled(t, homeDir), release.assets[installLatestTag]["dcraft_darwin_arm64"]; !bytes.Equal(got, want) {
		t.Error("home fallback did not receive the binary")
	}
	if _, err := os.Stat(installedBinary(f.systemDir)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("system directory unexpectedly contains dcraft: %v", err)
	}
}

func TestInstallScriptFailsWhenDirectoryIsNotWritable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write to a read-only directory")
	}
	release := newInstallRelease(t, installLatestTag)
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	dir := filepath.Join(f.home, "readonly")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	res := runInstall(t, f, "--dir", dir)
	requireFailure(t, res)
	requireText(t, res.stderr, "cannot write", "stderr")
	requireText(t, res.stderr, "--dir", "stderr")
	assertNoInstallArtifacts(t, dir)
}

func TestInstallScriptPrintsPathGuidance(t *testing.T) {
	release := newInstallRelease(t, installLatestTag)
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	dir := filepath.Join(f.home, "bin")

	res := runInstall(t, f, "--dir", dir)
	requireSuccess(t, res)
	requireText(t, res.stdout, `export PATH="`+dir+`:$PATH"`, "stdout")
	requireText(t, res.stdout, "shell profile", "stdout")

	f.env["PATH"] = dir + ":" + f.env["PATH"]
	inPath := runInstall(t, f, "--dir", dir)
	requireSuccess(t, inPath)
	if strings.Contains(inPath.stdout, "export PATH=") {
		t.Errorf("PATH guidance was printed even though %s is in PATH:\n%s", dir, inPath.stdout)
	}
}

func TestInstallScriptReportsMissingTools(t *testing.T) {
	release := newInstallRelease(t, installLatestTag)
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	f.env["PATH"] = t.TempDir()

	res := runInstall(t, f, "--dir", filepath.Join(f.home, "bin"))
	requireFailure(t, res)
	for _, want := range []string{"curl or wget", "sha256sum or shasum", "install"} {
		requireText(t, res.stderr, want, "stderr")
	}
	if count := release.requestCount(); count != 0 {
		t.Errorf("release server received %d requests despite missing tools", count)
	}
}

func TestInstallScriptKeepsTheExistingBinaryWhenTheStagedCheckFails(t *testing.T) {
	release := newInstallRelease(t, installLatestTag)
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	dir := filepath.Join(f.home, "installed")

	first := runInstall(t, f, "--dir", dir)
	requireSuccess(t, first)
	before := readInstalled(t, dir)

	// The pre-install check of $tmp/dcraft passes; only the staged copy in the
	// install directory fails. A failed re-install must keep the old binary.
	release.assets[installLatestTag]["dcraft_darwin_arm64"] = []byte(
		"#!/bin/sh\n" +
			"case \"$0\" in\n" +
			"  */.dcraft-install.*) exit 7 ;;\n" +
			"esac\n" +
			"printf '%s\\n' 'dcraft " + installLatestTag + " (fake darwin/arm64)'\n",
	)

	res := runInstall(t, f, "--dir", dir)
	requireFailure(t, res)
	requireText(t, res.stderr, "existing install was not changed", "stderr")
	if strings.Contains(res.stderr, "removed") {
		t.Errorf("the install script removed the installed binary:\n%s", res.stderr)
	}
	if got := readInstalled(t, dir); !bytes.Equal(got, before) {
		t.Error("a failed staged check changed the installed binary")
	}
	assertNoStagedArtifacts(t, dir)
}

func TestInstallScriptHelp(t *testing.T) {
	release := newInstallRelease(t, installLatestTag)
	srv := release.start(t)
	f := newInstallFixture(t, srv.URL)
	f.env["PATH"] = t.TempDir()

	res := runInstall(t, f, "--help")
	if res.code != 0 {
		t.Fatalf("--help exited %d\nstderr:\n%s", res.code, res.stderr)
	}
	for _, want := range []string{"--dir", "--version", "DCRAFT_INSTALL_DIR", "sudo"} {
		requireText(t, res.stdout, want, "stdout")
	}
	if count := release.requestCount(); count != 0 {
		t.Errorf("release server received %d requests for --help", count)
	}
}
