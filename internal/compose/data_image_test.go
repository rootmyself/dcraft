package compose

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/execx"
	"github.com/rootmyself/dcraft/internal/execx/execxtest"
)

const imageConfigJSON = `{
  "name": "proj",
  "services": {
    "app": {"image": "ghcr.io/acme/app:staging"},
    "worker": {"image": "acme/worker:local"},
    "builder": {"build": {"context": "."}}
  }
}`

func imageRunner(t *testing.T, handler func(cmd execx.Command) (execx.Result, error)) *execxtest.Runner {
	t.Helper()
	return &execxtest.Runner{Handler: handler}
}

// TestInspectImageUsesTheEngineIDAndDropsTheEmptyTag covers the identity rule:
// the engine ID is authoritative, and a dangling <none>:<none> tag is not a
// usable reference.
func TestInspectImageUsesTheEngineIDAndDropsTheEmptyTag(t *testing.T) {
	id := "sha256:" + strings.Repeat("11", 32)
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		line := cmd.Name + " " + strings.Join(cmd.Args, " ")
		if !strings.Contains(line, "image inspect acme/app:local") {
			return execx.Result{Stderr: []byte("unexpected: " + line), ExitCode: 1}, nil
		}
		payload := `[{"Id":"` + id + `","RepoTags":["acme/app:local","<none>:<none>"],"Size":12345}]`
		return execx.Result{Stdout: []byte(payload)}, nil
	})
	c := New(runner, nil)
	info, err := c.InspectImage(context.Background(), "acme/app:local")
	if err != nil {
		t.Fatalf("InspectImage: %v", err)
	}
	if info.ID != id {
		t.Fatalf("id = %q", info.ID)
	}
	if len(info.Refs) != 1 || info.Refs[0] != "acme/app:local" {
		t.Fatalf("refs = %v", info.Refs)
	}
	if info.Bytes != 12345 {
		t.Fatalf("bytes = %d", info.Bytes)
	}
}

func TestInspectImageFailsCleanlyWhenTheImageIsMissing(t *testing.T) {
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		return execx.Result{Stderr: []byte("Error: No such image: acme/app:gone"), ExitCode: 1}, nil
	})
	c := New(runner, nil)
	_, err := c.InspectImage(context.Background(), "acme/app:gone")
	if err == nil {
		t.Fatal("missing image was accepted")
	}
	// The engine text must survive into the diagnostic detail; the category is
	// what automation branches on.
	var failure *core.Error
	if !errors.As(err, &failure) || len(failure.Diagnostics) == 0 {
		t.Fatalf("missing image was not a classified failure: %v", err)
	}
	if !strings.Contains(failure.Diagnostics[0].Detail, "No such image") {
		t.Fatalf("detail = %q", failure.Diagnostics[0].Detail)
	}
	if failure.Diagnostics[0].Category != core.CategoryBackupFailed {
		t.Fatalf("category = %s", failure.Diagnostics[0].Category)
	}
}

// saveOutputArg checks the docker save --output form and returns the path.
func saveOutputArg(t *testing.T, cmd execx.Command) string {
	t.Helper()
	if cmd.Name != "docker" || len(cmd.Args) != 4 ||
		cmd.Args[0] != "save" || cmd.Args[1] != "--output" {
		t.Fatalf("unexpected command: %s %v", cmd.Name, cmd.Args)
	}
	return cmd.Args[2]
}

// TestSaveImageWritesTheStreamIntoTheArtifact proves docker writes the payload
// directly with --output (no stdout buffering), the mode is forced to 0600, the
// output text comes from stderr only, and no compose stop/start is involved.
func TestSaveImageWritesTheStreamIntoTheArtifact(t *testing.T) {
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		path := saveOutputArg(t, cmd)
		if cmd.Args[3] != "sha256:abc" {
			t.Fatalf("ref arg = %q", cmd.Args[3])
		}
		if cmd.Dir != "/project" {
			t.Fatalf("dir = %q, want the project dir", cmd.Dir)
		}
		want := filepath.Join(filepath.Dir(path), data.ArchiveImageFile)
		if path != want || !filepath.IsAbs(path) {
			t.Fatalf("output path = %q, want absolute %q", path, want)
		}
		// Docker creates the host-mode file itself; the backend must tighten it.
		// Chmod explicitly so a restrictive umask cannot mask a missing chmod.
		if err := os.WriteFile(path, []byte("save-stream"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0o644); err != nil {
			t.Fatal(err)
		}
		return execx.Result{
			Stderr: []byte("stderr-note\n"),
			Stdout: []byte("stdout-noise"),
		}, nil
	})
	c := New(runner, nil)
	dir := t.TempDir()
	res, err := c.SaveImage(context.Background(), dataTarget("/project"), "sha256:abc", dir)
	if err != nil {
		t.Fatalf("SaveImage: %v", err)
	}
	if res.Output != "stderr-note" {
		t.Fatalf("output = %q, want stderr only", res.Output)
	}
	path := filepath.Join(dir, data.ArchiveImageFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "save-stream" {
		t.Fatalf("payload = %q", raw)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 600", info.Mode().Perm())
	}
	for _, line := range runner.CallLines() {
		if strings.Contains(line, " compose ") && strings.Contains(line, " stop") {
			t.Fatalf("image backup stopped a service: %q", line)
		}
	}
}

// TestSaveImagePassesAnAbsoluteOutputPath covers a relative hostDir: the
// command runs in the project directory, so the --output path must not resolve
// against the project dir.
func TestSaveImagePassesAnAbsoluteOutputPath(t *testing.T) {
	tmp := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(cwd, tmp)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.IsAbs(rel) {
		t.Fatalf("test setup: %q is still absolute", rel)
	}
	var gotPath string
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		gotPath = saveOutputArg(t, cmd)
		if !filepath.IsAbs(gotPath) {
			t.Fatalf("output path = %q, want absolute", gotPath)
		}
		if err := os.WriteFile(gotPath, []byte("payload"), 0o600); err != nil {
			t.Fatal(err)
		}
		return execx.Result{}, nil
	})
	c := New(runner, nil)
	if _, err := c.SaveImage(context.Background(), dataTarget("/project"), "sha256:abc", rel); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}
	want := filepath.Join(tmp, data.ArchiveImageFile)
	if gotPath != want {
		t.Fatalf("output path = %q, want %q", gotPath, want)
	}
	if raw, err := os.ReadFile(want); err != nil || string(raw) != "payload" {
		t.Fatalf("payload at resolved path = %q, err=%v", raw, err)
	}
}

// TestSaveImageLeavesNoPartialArtifact proves every failure path removes
// whatever docker wrote (including a partial file) and rejects a missing or
// empty payload.
func TestSaveImageLeavesNoPartialArtifact(t *testing.T) {
	t.Run("empty ref", func(t *testing.T) {
		runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
			t.Fatalf("empty ref ran a command: %s %v", cmd.Name, cmd.Args)
			return execx.Result{}, nil
		})
		if _, err := New(runner, nil).SaveImage(context.Background(), dataTarget("/project"), "  ", t.TempDir()); err == nil {
			t.Fatal("empty image ref was accepted")
		}
	})

	cases := []struct {
		name    string
		setup   func(t *testing.T, ctx context.Context, cancel context.CancelFunc, cmd execx.Command) (execx.Result, error)
		wantErr string
	}{
		{
			name: "missing payload",
			setup: func(t *testing.T, _ context.Context, _ context.CancelFunc, cmd execx.Command) (execx.Result, error) {
				saveOutputArg(t, cmd)
				return execx.Result{}, nil
			},
		},
		{
			name: "zero byte payload",
			setup: func(t *testing.T, _ context.Context, _ context.CancelFunc, cmd execx.Command) (execx.Result, error) {
				if err := os.WriteFile(saveOutputArg(t, cmd), nil, 0o600); err != nil {
					t.Fatal(err)
				}
				return execx.Result{}, nil
			},
		},
		{
			name: "non-zero exit",
			setup: func(t *testing.T, _ context.Context, _ context.CancelFunc, cmd execx.Command) (execx.Result, error) {
				if err := os.WriteFile(saveOutputArg(t, cmd), []byte("partial"), 0o600); err != nil {
					t.Fatal(err)
				}
				return execx.Result{Stderr: []byte("boom"), ExitCode: 1}, nil
			},
		},
		{
			name: "runner error",
			setup: func(t *testing.T, _ context.Context, _ context.CancelFunc, cmd execx.Command) (execx.Result, error) {
				if err := os.WriteFile(saveOutputArg(t, cmd), []byte("partial"), 0o600); err != nil {
					t.Fatal(err)
				}
				return execx.Result{}, errors.New("exec failed")
			},
		},
		{
			name: "canceled context",
			setup: func(t *testing.T, ctx context.Context, cancel context.CancelFunc, cmd execx.Command) (execx.Result, error) {
				if err := os.WriteFile(saveOutputArg(t, cmd), []byte("partial"), 0o600); err != nil {
					t.Fatal(err)
				}
				cancel()
				return execx.Result{}, nil
			},
			wantErr: "context canceled",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
				return tc.setup(t, ctx, cancel, cmd)
			})
			dir := t.TempDir()
			_, err := New(runner, nil).SaveImage(ctx, dataTarget("/project"), "sha256:abc", dir)
			if err == nil {
				t.Fatal("failure was accepted")
			}
			if tc.wantErr != "" && !errors.Is(err, context.Canceled) {
				t.Fatalf("err = %v, want %s", err, tc.wantErr)
			}
			entries, readErr := os.ReadDir(dir)
			if readErr != nil {
				t.Fatal(readErr)
			}
			for _, entry := range entries {
				if entry.Name() == data.ArchiveImageFile {
					t.Fatalf("partial %s remains after %s", entry.Name(), tc.name)
				}
			}
		})
	}
}

// TestImageSourcesPreferTheRunningContainerID is the core resolution rule:
// image identity comes from the container, not from a tag another build could
// move.
func TestImageSourcesPreferTheRunningContainerID(t *testing.T) {
	runningID := "sha256:" + strings.Repeat("22", 32)
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		line := cmd.Name + " " + strings.Join(cmd.Args, " ")
		switch {
		case strings.Contains(line, "config --format json"):
			return execx.Result{Stdout: []byte(imageConfigJSON)}, nil
		case strings.Contains(line, "ps -a -q"):
			return execx.Result{Stdout: []byte("cid1")}, nil
		case line == "docker inspect cid1":
			payload := `[{"Id":"cid1","Name":"/proj-app-1","Image":"` + runningID + `",` +
				`"Config":{"Image":"ghcr.io/acme/app:staging","Labels":{"com.docker.compose.service":"app"}},` +
				`"State":{"Status":"running","Running":true,"ExitCode":0}}]`
			return execx.Result{Stdout: []byte(payload)}, nil
		case strings.Contains(line, "image inspect "+runningID):
			payload := `[{"Id":"` + runningID + `","RepoTags":["ghcr.io/acme/app:staging"],"Size":999}]`
			return execx.Result{Stdout: []byte(payload)}, nil
		default:
			return execx.Result{Stderr: []byte("unexpected: " + line), ExitCode: 1}, nil
		}
	})
	c := New(runner, nil)
	sources, err := c.ImageSources(context.Background(), dataTarget("/project"))
	if err != nil {
		t.Fatalf("ImageSources: %v", err)
	}
	byKey := map[string]data.DataSource{}
	for _, src := range sources {
		byKey[src.Key] = src
	}
	app := byKey["app"]
	if app.ImageID != runningID {
		t.Fatalf("app image ID = %q, want the container image %q", app.ImageID, runningID)
	}
	if app.ImageBytes != 999 {
		t.Fatalf("app bytes = %d", app.ImageBytes)
	}
	if worker := byKey["worker"]; worker.BuildOnly {
		t.Fatalf("worker with a local image was reported build-only: %+v", worker)
	}
	if builder := byKey["builder"]; !builder.BuildOnly || builder.ImageID != "" {
		t.Fatalf("builder source = %+v", builder)
	}
}

// TestImageSourcesGroupTwoServicesOnOneImage protects the dedupe rule: one
// image ID is one artifact, and both services are recorded on it.
func TestImageSourcesGroupTwoServicesOnOneImage(t *testing.T) {
	shared := "sha256:" + strings.Repeat("33", 32)
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		line := cmd.Name + " " + strings.Join(cmd.Args, " ")
		switch {
		case strings.Contains(line, "config --format json"):
			return execx.Result{Stdout: []byte(imageConfigJSON)}, nil
		case strings.Contains(line, "ps -a -q"):
			return execx.Result{Stdout: []byte("cid1 cid2")}, nil
		case line == "docker inspect cid1 cid2":
			payload := `[{"Id":"cid1","Image":"` + shared + `",` +
				`"Config":{"Labels":{"com.docker.compose.service":"app"}},` +
				`"State":{"Status":"running","Running":true}},` +
				`{"Id":"cid2","Image":"` + shared + `",` +
				`"Config":{"Labels":{"com.docker.compose.service":"worker"}},` +
				`"State":{"Status":"running","Running":true}}]`
			return execx.Result{Stdout: []byte(payload)}, nil
		case strings.Contains(line, "image inspect "+shared):
			payload := `[{"Id":"` + shared + `","RepoTags":["acme/shared:1"],"Size":7}]`
			return execx.Result{Stdout: []byte(payload)}, nil
		default:
			return execx.Result{Stderr: []byte("unexpected: " + line), ExitCode: 1}, nil
		}
	})
	c := New(runner, nil)
	sources, err := c.ImageSources(context.Background(), dataTarget("/project"))
	if err != nil {
		t.Fatalf("ImageSources: %v", err)
	}
	var matches []data.DataSource
	for _, src := range sources {
		if src.ImageID == shared {
			matches = append(matches, src)
		}
	}
	if len(matches) != 1 {
		t.Fatalf("one image produced %d sources: %+v", len(matches), matches)
	}
	if strings.Join(matches[0].Services, ",") != "app,worker" {
		t.Fatalf("services = %v", matches[0].Services)
	}
}

func TestImageExistsAndRefIDDistinguishMissingFromFailure(t *testing.T) {
	id := "sha256:" + strings.Repeat("44", 32)
	moved := "sha256:" + strings.Repeat("55", 32)
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		line := cmd.Name + " " + strings.Join(cmd.Args, " ")
		switch {
		case strings.Contains(line, "image inspect "+id):
			return execx.Result{Stdout: []byte(id + "\n")}, nil
		case strings.Contains(line, "image inspect acme/app:moved"):
			return execx.Result{Stdout: []byte(moved + "\n")}, nil
		case strings.Contains(line, "image inspect acme/app:gone"):
			return execx.Result{Stderr: []byte("Error: No such image"), ExitCode: 1}, nil
		default:
			return execx.Result{Stderr: []byte("unexpected: " + line), ExitCode: 1}, nil
		}
	})
	c := New(runner, nil)
	if ok, err := c.ImageExists(context.Background(), id); err != nil || !ok {
		t.Fatalf("existing image: ok=%v err=%v", ok, err)
	}
	absent := "sha256:" + strings.Repeat("66", 32)
	if ok, err := c.ImageExists(context.Background(), absent); err != nil || ok {
		t.Fatalf("absent image: ok=%v err=%v", ok, err)
	}
	if got, found, err := c.ImageRefID(context.Background(), "acme/app:moved"); err != nil || !found || got != moved {
		t.Fatalf("moved tag: id=%q found=%v err=%v", got, found, err)
	}
	if _, found, err := c.ImageRefID(context.Background(), "acme/app:gone"); err != nil || found {
		t.Fatalf("missing tag: found=%v err=%v", found, err)
	}
}

func TestLoadImageReportsTheLoadedIDs(t *testing.T) {
	id := "sha256:" + strings.Repeat("77", 32)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, data.ArchiveImageFile), []byte("stream"), 0o600); err != nil {
		t.Fatal(err)
	}
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		line := cmd.Name + " " + strings.Join(cmd.Args, " ")
		if !strings.HasPrefix(line, "docker load --input ") {
			return execx.Result{Stderr: []byte("unexpected: " + line), ExitCode: 1}, nil
		}
		return execx.Result{Stdout: []byte("Loaded image ID: " + id + "\n")}, nil
	})
	c := New(runner, nil)
	res, err := c.LoadImage(context.Background(), dir)
	if err != nil {
		t.Fatalf("LoadImage: %v", err)
	}
	if len(res.IDs) != 1 || res.IDs[0] != id {
		t.Fatalf("loaded IDs = %v", res.IDs)
	}
}

// TestTagImageRestoresARecordedReference proves the tag rule a restore relies
// on: docker tag by exact ID, then the tag must resolve back to that ID.
func TestTagImageRestoresARecordedReference(t *testing.T) {
	id := "sha256:" + strings.Repeat("88", 32)
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		line := cmd.Name + " " + strings.Join(cmd.Args, " ")
		switch {
		case line == "docker tag "+id+" acme/app:local":
			return execx.Result{}, nil
		case strings.Contains(line, "image inspect acme/app:local"):
			return execx.Result{Stdout: []byte(id + "\n")}, nil
		default:
			return execx.Result{Stderr: []byte("unexpected: " + line), ExitCode: 1}, nil
		}
	})
	c := New(runner, nil)
	if err := c.TagImage(context.Background(), id, "acme/app:local"); err != nil {
		t.Fatalf("TagImage: %v", err)
	}
	for _, line := range runner.CallLines() {
		if strings.Contains(line, " push") || strings.Contains(line, " pull") || strings.Contains(line, " rmi") {
			t.Fatalf("tagging reached the network or removed an image: %q", line)
		}
	}
}

func TestTagImageRefusesATagThatResolvesElsewhere(t *testing.T) {
	id := "sha256:" + strings.Repeat("88", 32)
	other := "sha256:" + strings.Repeat("99", 32)
	c := New(imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		line := cmd.Name + " " + strings.Join(cmd.Args, " ")
		if strings.HasPrefix(line, "docker tag ") {
			return execx.Result{}, nil
		}
		return execx.Result{Stdout: []byte(other + "\n")}, nil
	}), nil)
	if err := c.TagImage(context.Background(), id, "acme/app:local"); err == nil {
		t.Fatal("a tag that resolves to another image was accepted")
	}
}

func TestLoadImageFailsWhenThePayloadIsMissing(t *testing.T) {
	c := New(imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		return execx.Result{}, nil
	}), nil)
	if _, err := c.LoadImage(context.Background(), t.TempDir()); err == nil {
		t.Fatal("a missing image.tar was accepted")
	}
}
