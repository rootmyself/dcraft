package compose

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/execx"
)

// ImageSources implements data.Backend. It resolves one selectable image per
// Compose service, preferring the running container's exact image ID so a
// locally built image is saved by content identity rather than by a tag that
// another image may move. The service's configured reference is only a
// fallback for services that have no container.
//
// A service with a build definition and no container is reported with
// BuildOnly set: dcraft never builds during a backup, so the caller must ask
// the user to run up/build first.
func (c *Compose) ImageSources(ctx context.Context, t core.Target) ([]data.DataSource, error) {
	model, err := c.UpdateModel(ctx, t)
	if err != nil {
		return nil, err
	}
	containers, err := c.Containers(ctx, t)
	if err != nil {
		return nil, err
	}
	// Containers are sorted by service then ID; keep the newest per service by
	// preferring a running container, then any container with an image ID.
	byService := map[string]struct {
		id  string
		ref string
	}{}
	for _, ct := range containers {
		if ct.Service == "" || strings.TrimSpace(ct.ImageID) == "" {
			continue
		}
		prev, ok := byService[ct.Service]
		if ok && prev.id != "" && !ct.Running {
			continue
		}
		byService[ct.Service] = struct {
			id  string
			ref string
		}{id: ct.ImageID, ref: ct.ImageRef}
	}

	sources := make([]data.DataSource, 0, len(model.Services))
	for _, svc := range model.Services {
		src := data.DataSource{
			Kind:     data.KindImage,
			Key:      svc.Name,
			Name:     svc.Name,
			Services: []string{svc.Name},
		}
		if got, ok := byService[svc.Name]; ok {
			src.ImageID = got.id
			if got.ref != "" {
				src.ImageRefs = []string{got.ref}
			} else if svc.Image != "" {
				src.ImageRefs = []string{svc.Image}
			}
			if info, err := c.InspectImage(ctx, got.id); err == nil {
				src.ImageBytes = info.Bytes
				src.ImageRefs = mergeRefs(src.ImageRefs, info.Refs)
			}
		} else if svc.Image != "" {
			// No container: resolve the configured reference when it exists
			// locally. A missing image is not an error here; it becomes a
			// build-only source that the caller reports explicitly.
			if info, err := c.InspectImage(ctx, svc.Image); err == nil {
				src.ImageID = info.ID
				src.ImageRefs = mergeRefs([]string{svc.Image}, info.Refs)
				src.ImageBytes = info.Bytes
			} else {
				src.BuildOnly = svc.Build
			}
		} else {
			src.BuildOnly = svc.Build
		}
		sources = append(sources, src)
	}
	sort.Slice(sources, func(i, j int) bool { return sources[i].Key < sources[j].Key })
	return dedupeImageSources(sources), nil
}

// dedupeImageSources keeps one entry per resolved image ID so two services on
// the same image do not produce two identical artifacts. Entries without an ID
// (build-only) stay separate because they cannot be archived anyway.
func dedupeImageSources(sources []data.DataSource) []data.DataSource {
	out := make([]data.DataSource, 0, len(sources))
	byID := map[string]int{}
	for _, src := range sources {
		if src.ImageID == "" {
			out = append(out, src)
			continue
		}
		if idx, ok := byID[src.ImageID]; ok {
			out[idx].Services = appendUnique(out[idx].Services, src.Key)
			out[idx].ImageRefs = mergeRefs(out[idx].ImageRefs, src.ImageRefs)
			continue
		}
		byID[src.ImageID] = len(out)
		out = append(out, src)
	}
	return out
}

func mergeRefs(existing []string, extra []string) []string {
	out := append([]string{}, existing...)
	for _, ref := range extra {
		out = appendUnique(out, ref)
	}
	sort.Strings(out)
	return out
}

// imageInspectDoc is the subset of `docker image inspect` that dcraft uses.
// Size is the uncompressed content size reported by the engine.
type imageInspectDoc struct {
	ID       string   `json:"Id"`
	RepoTags []string `json:"RepoTags"`
	Size     int64    `json:"Size"`
}

// InspectImage implements data.Backend. It accepts an exact image ID or a
// locally resolvable reference and returns the engine ID, tags and size. It is
// read-only.
func (c *Compose) InspectImage(ctx context.Context, ref string) (data.ImageInfo, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return data.ImageInfo{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryBackupFailed,
			Severity:    core.SeverityError,
			Message:     resolveText(msgImageRefRequired),
			NextActions: []string{resolveText(msgImageRefRequiredAction)},
		})
	}
	res, err := c.run(ctx, execx.Command{Name: "docker", Args: []string{"image", "inspect", ref}})
	if ctxErr := ctx.Err(); ctxErr != nil {
		return data.ImageInfo{}, ctxErr
	}
	if err != nil {
		return data.ImageInfo{}, core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryDockerMissing,
			Severity:    core.SeverityError,
			Message:     resolveText(msgDockerNotExecutable),
			Detail:      err.Error(),
			NextActions: []string{resolveText(msgDockerMissingActionTwo)},
		})
	}
	if !res.Succeeded() {
		return data.ImageInfo{}, core.FailCause(nil, core.Diagnostic{
			Category:    core.CategoryBackupFailed,
			Severity:    core.SeverityError,
			Message:     resolveText(msgImageInspectFailed),
			Detail:      summarize(res.Combined()),
			NextActions: []string{resolveText(msgImageInspectFailedAction)},
		})
	}
	var docs []imageInspectDoc
	if err := json.Unmarshal(res.Stdout, &docs); err != nil || len(docs) == 0 {
		return data.ImageInfo{}, core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     resolveText(msgImageInspectFailed),
			Detail:      summarize(string(res.Stdout)),
			NextActions: []string{resolveText(msgImageInspectFailedAction)},
		})
	}
	doc := docs[0]
	id := strings.TrimSpace(doc.ID)
	if id == "" {
		return data.ImageInfo{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     resolveText(msgImageInspectFailed),
			Detail:      resolveText(msgImageNoID),
			NextActions: []string{resolveText(msgImageInspectFailedAction)},
		})
	}
	refs := make([]string, 0, len(doc.RepoTags))
	for _, tag := range doc.RepoTags {
		if tag = strings.TrimSpace(tag); tag != "" && tag != "<none>:<none>" {
			refs = append(refs, tag)
		}
	}
	sort.Strings(refs)
	return data.ImageInfo{ID: id, Refs: refs, Bytes: doc.Size}, nil
}

// SaveImage implements data.Backend. docker save writes hostDir/image.tar
// directly through --output so dcraft never buffers the payload, and the file
// is removed on every failure path. It is read-only for the stack: docker save
// does not touch a container, so no service needs to stop.
func (c *Compose) SaveImage(ctx context.Context, t core.Target, ref, hostDir string) (data.OpResult, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return data.OpResult{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryBackupFailed,
			Severity:    core.SeverityError,
			Message:     resolveText(msgImageRefRequired),
			NextActions: []string{resolveText(msgImageRefRequiredAction)},
		})
	}
	// The command runs in the project directory, so a relative hostDir must be
	// anchored to the caller's working directory before docker sees it.
	absDir, err := filepath.Abs(hostDir)
	if err != nil {
		return data.OpResult{}, fmt.Errorf("resolve image artifact directory: %w", err)
	}
	path := filepath.Join(absDir, data.ArchiveImageFile)
	removePartial := func() {
		_ = os.Remove(path)
	}
	res, runErr := c.run(ctx, execx.Command{
		Name: "docker",
		Args: []string{"save", "--output", path, ref},
		Dir:  t.ProjectDir,
	})
	output := c.Redact(ctx, t, summarize(string(res.Stderr)))
	if ctxErr := ctx.Err(); ctxErr != nil {
		removePartial()
		return data.OpResult{Output: output}, ctxErr
	}
	if runErr != nil {
		removePartial()
		return data.OpResult{Output: output}, runErr
	}
	if !res.Succeeded() {
		removePartial()
		return data.OpResult{Output: output}, fmt.Errorf("docker save exited with status %d", res.ExitCode)
	}
	info, statErr := os.Stat(path)
	if statErr != nil {
		removePartial()
		return data.OpResult{Output: output}, fmt.Errorf("docker save wrote no image payload: %w", statErr)
	}
	if info.Size() == 0 {
		removePartial()
		return data.OpResult{Output: output}, fmt.Errorf("docker save wrote no image payload")
	}
	if err := os.Chmod(path, 0o600); err != nil {
		removePartial()
		return data.OpResult{Output: output}, fmt.Errorf("set image payload mode: %w", err)
	}
	return data.OpResult{Output: output}, nil
}

// ImageExists implements data.ImageRestorer.
func (c *Compose) ImageExists(ctx context.Context, imageID string) (bool, error) {
	imageID = strings.TrimSpace(imageID)
	if imageID == "" {
		return false, nil
	}
	res, err := c.run(ctx, execx.Command{Name: "docker", Args: []string{"image", "inspect", imageID, "--format", "{{.Id}}"}})
	if ctxErr := ctx.Err(); ctxErr != nil {
		return false, ctxErr
	}
	if err != nil {
		return false, err
	}
	if !res.Succeeded() {
		return false, nil
	}
	return strings.TrimSpace(string(res.Stdout)) == imageID, nil
}

// ImageRefID implements data.ImageRestorer. A missing reference is reported as
// found=false: that is not a failure, it only means there is no conflict.
func (c *Compose) ImageRefID(ctx context.Context, ref string) (string, bool, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", false, nil
	}
	res, err := c.run(ctx, execx.Command{Name: "docker", Args: []string{"image", "inspect", ref, "--format", "{{.Id}}"}})
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", false, ctxErr
	}
	if err != nil {
		return "", false, err
	}
	if !res.Succeeded() {
		return "", false, nil
	}
	id := strings.TrimSpace(string(res.Stdout))
	if id == "" || !strings.HasPrefix(id, "sha256:") {
		return "", false, nil
	}
	return id, true, nil
}

// LoadImage implements data.ImageRestorer. The payload is a docker-save stream;
// docker load is the only operation, and dcraft never deletes an image.
func (c *Compose) LoadImage(ctx context.Context, artifactDir string) (data.ImageLoadResult, error) {
	path := filepath.Join(artifactDir, data.ArchiveImageFile)
	if _, err := os.Stat(path); err != nil {
		return data.ImageLoadResult{}, fmt.Errorf("read image payload: %w", err)
	}
	res, runErr := c.run(ctx, execx.Command{
		Name: "docker",
		Args: []string{"load", "--input", path},
	})
	output := summarize(res.Combined())
	if ctxErr := ctx.Err(); ctxErr != nil {
		return data.ImageLoadResult{Output: output}, ctxErr
	}
	if runErr != nil {
		return data.ImageLoadResult{Output: output}, runErr
	}
	if !res.Succeeded() {
		return data.ImageLoadResult{Output: output}, fmt.Errorf("docker load exited with status %d", res.ExitCode)
	}
	return data.ImageLoadResult{
		IDs:    parseLoadedIDs(string(res.Combined())),
		Output: output,
	}, nil
}

// parseLoadedIDs reads the "Loaded image ID: sha256:..." and "Loaded image:
// ref" lines docker load prints. Only full IDs are returned; a bare reference
// cannot be verified without another inspect call.
func parseLoadedIDs(output string) []string {
	var ids []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		const prefix = "Loaded image ID:"
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		id := strings.TrimSpace(strings.TrimPrefix(line, prefix))
		ids = appendUnique(ids, id)
	}
	sort.Strings(ids)
	return ids
}
