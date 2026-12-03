package upgrade

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/rootmyself/dcraft/internal/artifacts"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/execx"
)

type downloadCall struct {
	URL  string
	Dest string
}

// fakeDownloader is the narrow network seam: metadata is served by URL and a
// download writes the configured bytes to the requested file, like the real
// downloader's exclusive create.
type fakeDownloader struct {
	metadata      map[string][]byte
	getErr        error
	getCalls      []string
	downloadBody  []byte
	downloadErr   error
	downloadCalls []downloadCall
}

func (f *fakeDownloader) Get(ctx context.Context, url string) ([]byte, error) {
	f.getCalls = append(f.getCalls, url)
	if f.getErr != nil {
		return nil, f.getErr
	}
	body, ok := f.metadata[url]
	if !ok {
		return nil, fmt.Errorf("GET %s: not found", url)
	}
	return body, nil
}

func (f *fakeDownloader) Download(ctx context.Context, url, dest string) error {
	f.downloadCalls = append(f.downloadCalls, downloadCall{URL: url, Dest: dest})
	if f.downloadErr != nil {
		return f.downloadErr
	}
	file, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.Write(f.downloadBody); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

// fakeInstaller records replacement attempts. It performs the copy so a test
// can prove the installed file really changed.
type fakeInstaller struct {
	replaceErr error
	replaced   []replaceCall
}

type replaceCall struct {
	Src  string
	Dest string
	Mode fs.FileMode
}

func (f *fakeInstaller) Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (f *fakeInstaller) InstallAtomic(src, dest string, mode fs.FileMode) error {
	return artifacts.ErrExists
}

func (f *fakeInstaller) ReplaceAtomic(src, dest string, mode fs.FileMode) error {
	f.replaced = append(f.replaced, replaceCall{Src: src, Dest: dest, Mode: mode})
	if f.replaceErr != nil {
		return f.replaceErr
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, mode)
}

// versionRunner answers --version for the downloaded and installed paths. The
// handler receives the zero-based call index and the executed path, so a test
// can distinguish the pre-replace check from the installed recheck without
// knowing the temporary file name.
type versionRunner struct {
	output func(call int, path string) string
	calls  []string
}

func (r *versionRunner) LookPath(file string) (string, error) { return file, nil }

func (r *versionRunner) Run(ctx context.Context, cmd execx.Command) (execx.Result, error) {
	call := len(r.calls)
	r.calls = append(r.calls, cmd.Name)
	if r.output == nil {
		return execx.Result{ExitCode: 1, Stderr: []byte("not runnable")}, nil
	}
	return execx.Result{Stdout: []byte(r.output(call, cmd.Name) + "\n")}, nil
}

// targetRunner reports target for both the temporary and the installed file.
func targetRunner(target string) *versionRunner {
	return &versionRunner{output: func(int, string) string { return versionOutput(target) }}
}

// stageRecorder captures the stages the feature publishes.
type stageRecorder struct {
	names []string
}

func (r *stageRecorder) Begin(name, title string) { r.names = append(r.names, name) }

func (r *stageRecorder) End(name string, status core.StageStatus, detail string) {}

// checksums renders the SHA256SUMS shape build.sh publishes: one
// "<sha>  <name>" line per artifact.
func checksums(assets map[string][]byte) []byte {
	names := make([]string, 0, len(assets))
	for name := range assets {
		names = append(names, name)
	}
	// A deterministic order keeps failures readable.
	for i := 1; i < len(names); i++ {
		for j := i; j > 0 && names[j] < names[j-1]; j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	var body []byte
	for _, name := range names {
		sum := sha256.Sum256(assets[name])
		body = append(body, []byte(hex.EncodeToString(sum[:])+"  "+name+"\n")...)
	}
	return body
}

func versionOutput(tag string) string {
	return "dcraft " + tag + " (commit none, built unknown, darwin/arm64, go1.27.4)"
}

// newTestFeature builds the behavior over fakes. The executable file exists so
// the destination is a real path in a temp directory.
func newTestFeature(t *testing.T, base, current, executable string, downloader artifacts.Downloader, installer artifacts.Installer, runner execx.Runner) *Feature {
	t.Helper()
	return New(Config{
		Downloader:     downloader,
		Installer:      installer,
		Runner:         runner,
		ReleaseBaseURL: base,
		GOOS:           "darwin",
		GOARCH:         "arm64",
		CurrentVersion: current,
		Executable:     func() (string, error) { return executable, nil },
	})
}

// tempExecutable creates an existing executable-shaped file to be replaced.
func tempExecutable(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dcraft")
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
