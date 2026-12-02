package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rootmyself/dcraft/internal/data"
)

// CompareInspect checks a fully inspected archive against a manifest. Verify
// uses the same rule for the incoming artifact; restore uses it to compare a
// re-read archive with the manifest it already validated.
func CompareInspect(m Manifest, got InspectResult) error {
	if err := compareEntries(m.Entries, got.Entries); err != nil {
		return err
	}
	if m.Totals != got.Totals {
		return fmt.Errorf("%w: totals do not match the archive", ErrIntegrity)
	}
	return nil
}

// BuildArtifact turns an already-written data.tar.gz into a complete v2
// artifact. The caller creates dir (normally a ".partial" directory) and writes
// DataFile there. BuildArtifact inspects the archive, writes the completion
// marker last and runs Verify. It is the published helper for safety backups
// created outside the `dcraft backup` wizard (restore #18/#19).
func BuildArtifact(dir string, source Source, stack StackState, tool Tool, createdAt time.Time) (Manifest, error) {
	dataPath := filepath.Join(dir, DataFile)
	inspected, err := InspectArchive(dataPath)
	if err != nil {
		return Manifest{}, err
	}
	size, sum, err := fileSHA256(dataPath)
	if err != nil {
		return Manifest{}, fmt.Errorf("%w: %v", ErrIntegrity, err)
	}
	m := Manifest{
		Schema:        Schema,
		FormatVersion: FormatVersion,
		Complete:      false,
		CreatedAt:     createdAt.UTC(),
		Tool:          tool,
		Source:        source,
		Stack:         stack,
		Data: ArchiveInfo{
			File: DataFile, Format: DataFormatTarGz, SizeBytes: size, SHA256: sum,
		},
		Entries:       inspected.Entries,
		Totals:        inspected.Totals,
		Sensitive:     true,
		OwnershipNote: ownershipNoteFor(source.Kind),
	}
	return publishArtifact(dir, m)
}

// BuildImageArtifact turns an already-written image.tar (an uncompressed
// `docker save` stream) into a complete v2 image artifact. The payload is not
// parsed: size and SHA-256 are recorded, and Verify compares them. Image
// entries are intentionally empty because the artifact is not a directory tree.
func BuildImageArtifact(dir string, source Source, stack StackState, tool Tool, createdAt time.Time) (Manifest, error) {
	if source.Kind != data.KindImage {
		return Manifest{}, fmt.Errorf("%w: image artifact needs an image source, got %q", ErrUnsupported, source.Kind)
	}
	if strings.TrimSpace(source.ImageID) == "" {
		return Manifest{}, fmt.Errorf("%w: image artifact needs an image ID", ErrUnsupported)
	}
	dataPath := filepath.Join(dir, ImageFile)
	size, sum, err := fileSHA256(dataPath)
	if err != nil {
		return Manifest{}, fmt.Errorf("%w: %v", ErrIntegrity, err)
	}
	m := Manifest{
		Schema:        Schema,
		FormatVersion: FormatVersion,
		Complete:      false,
		CreatedAt:     createdAt.UTC(),
		Tool:          tool,
		Source:        source,
		Stack:         stack,
		Data: ArchiveInfo{
			File: ImageFile, Format: DataFormatImage, SizeBytes: size, SHA256: sum,
		},
		Entries:       []Entry{},
		Totals:        Totals{},
		Sensitive:     true,
		OwnershipNote: text(msgImageOwnershipNote),
	}
	return publishArtifact(dir, m)
}

// publishArtifact writes the incomplete manifest, then the completion marker,
// verifies the result and syncs the directory. Both builders share it so the
// "complete is written last" rule cannot drift between kinds.
func publishArtifact(dir string, m Manifest) (Manifest, error) {
	if err := WriteManifest(dir, m); err != nil {
		return Manifest{}, err
	}
	m.Complete = true
	if err := WriteManifest(dir, m); err != nil {
		return Manifest{}, err
	}
	if _, err := Verify(dir); err != nil {
		return Manifest{}, err
	}
	if err := syncDir(dir); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// ownershipNoteFor records the fidelity limit of the storage kind. Safety
// backups use the same BuildArtifact helper for volumes and bind folders, so
// the note must describe the source rather than always claiming a volume.
func ownershipNoteFor(kind data.Kind) string {
	if kind == data.KindBind {
		return text(msgBindOwnershipNote)
	}
	if kind == data.KindImage {
		return text(msgImageOwnershipNote)
	}
	return text(msgOwnershipNote)
}

// EnsureEmptyDir creates dir (0700) when missing and refuses a non-empty one.
// It protects safety-backup and scratch locations from accidental reuse.
func EnsureEmptyDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("directory %s is not empty", dir)
	}
	return nil
}
