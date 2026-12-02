package data

import "context"

// VolumeUsage is the observed content summary of one named volume. Bytes is
// the allocated content size as reported by the helper (KiB rounded up to
// bytes); Entries is the number of paths below the volume root.
type VolumeUsage struct {
	Bytes   int64
	Entries int64
}

// VolumeRestoreBackend is the complete named-volume restore capability: the
// read-only data plane plus the destructive/exact restore operations.
type VolumeRestoreBackend interface {
	Backend
	VolumeRestorer
}

// VolumeRestorer is the published named-volume half of the safe-replace
// contract introduced by ticket #18 for bind-folder restore (#19). It adds
// only the destructive/exact operations that ArchiveVolume does not provide.
// The backup format and the surrounding safety sequence are shared; a bind
// destination (#19) implements the equivalent host-folder operations and the
// same restore.Executor orchestration.
type VolumeRestorer interface {
	// VolumeExists reports whether the named engine volume exists.
	VolumeExists(ctx context.Context, volumeName string) (bool, error)
	// VolumeUsage summarizes the current volume content read-only.
	VolumeUsage(ctx context.Context, volumeName string) (VolumeUsage, error)
	// EmptyVolume removes every entry below /data, including dotfiles and
	// hidden directories, and never removes the mount root.
	EmptyVolume(ctx context.Context, volumeName string) (OpResult, error)
	// ExtractVolume extracts the artifact data file into /data as root so
	// uid/gid, modes and hardlinks are preserved. The destination must have
	// been emptied first; extraction is a replace, not a merge.
	ExtractVolume(ctx context.Context, volumeName, artifactDir string) (OpResult, error)
	// VerifyVolume runs a generated verification script against the restored
	// volume read-only and returns non-zero output on the first mismatch.
	VerifyVolume(ctx context.Context, volumeName, scriptPath string) (OpResult, error)
}

// ImageRestoreBackend is the complete image restore capability consumed by the
// image restore path (#64). Loading an image never touches a volume.
type ImageRestoreBackend interface {
	Backend
	ImageRestorer
}

// RestoreBackend is everything the restore feature consumes: the volume/bind
// safe-replace capabilities and the image load capability. internal/compose is
// the only production implementation.
type RestoreBackend interface {
	VolumeRestoreBackend
	ImageRestorer
}

// ImageRestorer is the published image half of the safe-replace contract. It
// is deliberately small: the format verification and the tag/ID policy live in
// the caller, so the data plane only reports facts and performs the load.
type ImageRestorer interface {
	// ImageExists reports whether an exact image ID is present locally.
	ImageExists(ctx context.Context, imageID string) (bool, error)
	// ImageRefID resolves a repository reference to the image ID it points at.
	// A missing image is reported with Found=false rather than an error so the
	// caller can distinguish "no conflict" from "engine failed".
	ImageRefID(ctx context.Context, ref string) (id string, found bool, err error)
	// LoadImage writes the artifact image.tar into the local image store. It
	// returns the IDs the stream reported; the caller verifies the expected ID
	// is among them, and never deletes an image.
	LoadImage(ctx context.Context, artifactDir string) (ImageLoadResult, error)
	// TagImage points one repository reference at an exact local image ID and
	// verifies the tag resolves to it. It is how a restore puts back the tags a
	// docker-save stream lost. internal/compose already implements it for the
	// update retention tags, so one tag rule serves both.
	TagImage(ctx context.Context, imageID, ref string) error
}

// ImageLoadResult is the observable output of one docker load.
type ImageLoadResult struct {
	IDs    []string
	Output string
}
