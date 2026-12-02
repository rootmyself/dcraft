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

// TestSaveImageWritesTheStreamIntoTheArtifact proves the payload name and that
// no compose stop/start is involved: docker save is read-only.
func TestSaveImageWritesTheStreamIntoTheArtifact(t *testing.T) {
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		line := cmd.Name + " " + strings.Join(cmd.Args, " ")
		if line != "docker save sha256:abc" {
			return execx.Result{Stderr: []byte("unexpected: " + line), ExitCode: 1}, nil
		}
		return execx.Result{Stdout: []byte("save-stream")}, nil
	})
	c := New(runner, nil)
	dir := t.TempDir()
	if _, err := c.SaveImage(context.Background(), dataTarget("/project"), "sha256:abc", dir); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, data.ArchiveImageFile))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "save-stream" {
		t.Fatalf("payload = %q", raw)
	}
	for _, line := range runner.CallLines() {
		if strings.Contains(line, " compose ") && strings.Contains(line, " stop") {
			t.Fatalf("image backup stopped a service: %q", line)
		}
	}
}

func TestSaveImageFailsWhenTheEngineWritesNoPayload(t *testing.T) {
	runner := imageRunner(t, func(cmd execx.Command) (execx.Result, error) {
		return execx.Result{}, nil
	})
	c := New(runner, nil)
	if _, err := c.SaveImage(context.Background(), dataTarget("/project"), "sha256:abc", t.TempDir()); err == nil {
		t.Fatal("an empty save stream was accepted as an image")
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
