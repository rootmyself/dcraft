package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func fileHash(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func TestArchiveHostDirPreservesContentModesLinksAndDotfiles(t *testing.T) {
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, ".hidden"), []byte("dot"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(source, "sub"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "sub", "file.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "run.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(source, "sub", "file.txt"), filepath.Join(source, "hard")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("sub/file.txt", filepath.Join(source, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc/hosts", filepath.Join(source, "abs-link")); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), DataFile)
	if err := ArchiveHostDir(context.Background(), source, dest); err != nil {
		t.Fatalf("ArchiveHostDir: %v", err)
	}
	got, err := InspectArchive(dest)
	if err != nil {
		t.Fatalf("InspectArchive: %v", err)
	}
	byPath := map[string]Entry{}
	for _, entry := range got.Entries {
		byPath[entry.Path] = entry
	}
	for _, want := range []string{".", "./.hidden", "./sub", "./sub/file.txt", "./run.sh", "./hard", "./link", "./abs-link"} {
		if _, ok := byPath[want]; !ok {
			t.Fatalf("archive missing %q: %+v", want, got.Entries)
		}
	}
	if entry := byPath["./.hidden"]; entry.Mode != "0600" || entry.SHA256 != fileHash(t, filepath.Join(source, ".hidden")) {
		t.Fatalf(".hidden entry = %+v", entry)
	}
	if entry := byPath["./run.sh"]; entry.Mode != "0755" {
		t.Fatalf("run.sh entry = %+v", entry)
	}
	if entry := byPath["./hard"]; entry.Type != EntryHardlink || entry.LinkTarget != "./sub/file.txt" {
		if other := byPath["./sub/file.txt"]; other.Type != EntryHardlink || other.LinkTarget != "./hard" {
			t.Fatalf("hardlink entries = %+v / %+v", entry, other)
		}
	}
	if entry := byPath["./link"]; entry.Type != EntrySymlink || entry.LinkTarget != "sub/file.txt" {
		t.Fatalf("symlink entry = %+v", entry)
	}
	if entry := byPath["./abs-link"]; entry.Type != EntrySymlink || entry.LinkTarget != "/etc/hosts" {
		t.Fatalf("absolute symlink entry = %+v", entry)
	}
	if entry := byPath["./sub/file.txt"]; entry.Type == EntryFile && (entry.UID != os.Getuid() || entry.GID != os.Getgid()) {
		t.Fatalf("file ownership = %+v, want %d:%d", entry, os.Getuid(), os.Getgid())
	}
	if got.Totals.Files != 3 || got.Totals.Symlinks != 2 || got.Totals.Hardlinks != 1 || got.Totals.Dirs != 2 {
		t.Fatalf("totals = %+v", got.Totals)
	}
}

func TestArchiveHostDirFailsClearlyOnAnUnreadableSubdirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read a mode-000 folder")
	}
	source := t.TempDir()
	locked := filepath.Join(source, "locked")
	if err := os.Mkdir(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(locked, "secret"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })

	err := ArchiveHostDir(context.Background(), source, filepath.Join(t.TempDir(), DataFile))
	if err == nil {
		t.Fatal("unreadable subdirectory was archived silently")
	}
	if !errors.Is(err, ErrBindInvalid) || !strings.Contains(err.Error(), "locked") {
		t.Fatalf("error = %v", err)
	}
}

func TestArchiveHostDirRefusesAPreexistingDestinationSymlink(t *testing.T) {
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "file.txt"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), DataFile)
	if err := os.Symlink(outside, dest); err != nil {
		t.Fatal(err)
	}

	if err := ArchiveHostDir(context.Background(), source, dest); err == nil {
		t.Fatal("pre-existing destination symlink was followed")
	}
	raw, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "keep" {
		t.Fatalf("outside file changed: %q", raw)
	}
}

func TestArchiveHostDirStopsOnCancellation(t *testing.T) {
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "file.txt"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ArchiveHostDir(ctx, source, filepath.Join(t.TempDir(), DataFile)); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestArchiveHostDirRefusesNamesV1CannotStore(t *testing.T) {
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, `bad\name`), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := ArchiveHostDir(context.Background(), source, filepath.Join(t.TempDir(), DataFile))
	if !errors.Is(err, ErrBindInvalid) || !strings.Contains(err.Error(), "backup format v1") {
		t.Fatalf("error = %v", err)
	}
}

type swapContext struct {
	context.Context
	at      int
	calls   int
	swapped bool
	swap    func() error
	swapErr error
}

func (c *swapContext) Err() error {
	c.calls++
	if !c.swapped && c.calls == c.at {
		c.swapped = true
		c.swapErr = c.swap()
	}
	return c.Context.Err()
}

type rawArchiveEntry struct {
	name     string
	typeflag byte
	data     []byte
}

func contentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func readRawTar(r io.Reader) ([]rawArchiveEntry, error) {
	tr := tar.NewReader(r)
	var entries []rawArchiveEntry
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return entries, nil
		}
		if err != nil {
			return entries, err
		}
		entry := rawArchiveEntry{name: hdr.Name, typeflag: hdr.Typeflag}
		if hdr.Typeflag == tar.TypeReg || hdr.Typeflag == tar.TypeRegA {
			data, readErr := io.ReadAll(tr)
			entry.data = data
			entries = append(entries, entry)
			if readErr != nil {
				return entries, readErr
			}
			continue
		}
		entries = append(entries, entry)
	}
}

func readRawArchive(t *testing.T, path string) ([]rawArchiveEntry, error) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	return readRawTar(gz)
}

func TestArchiveHostDirNeverArchivesSwappedSubdirContent(t *testing.T) {
	const payloadSize = 64
	original := []byte("original-" + strings.Repeat("a", payloadSize-len("original-")))
	originalHash := contentHash(original)
	cases := []struct {
		name      string
		forbidden []byte
		marker    string
		underSub  bool
		prepare   func(t *testing.T, base, source string, forbidden []byte) string
	}{
		{
			name:      "outside",
			forbidden: []byte("OUTSIDE-" + strings.Repeat("z", payloadSize-len("OUTSIDE-"))),
			marker:    "OUTSIDE-",
			prepare: func(t *testing.T, base, source string, forbidden []byte) string {
				t.Helper()
				outside := filepath.Join(base, "outside")
				if err := os.MkdirAll(outside, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(outside, "file.txt"), forbidden, 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(outside, "extra.txt"), []byte("extra"), 0o644); err != nil {
					t.Fatal(err)
				}
				return outside
			},
		},
		{
			name:      "inside",
			forbidden: []byte("INSIDE-" + strings.Repeat("z", payloadSize-len("INSIDE-"))),
			marker:    "INSIDE-",
			underSub:  true,
			prepare: func(t *testing.T, base, source string, forbidden []byte) string {
				t.Helper()
				other := filepath.Join(source, "other")
				if err := os.MkdirAll(other, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(other, "file.txt"), forbidden, 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(other, "extra.txt"), []byte("extra"), 0o644); err != nil {
					t.Fatal(err)
				}
				return "other"
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			forbiddenHash := contentHash(tc.forbidden)
			sawSwapAfterEnteringSub := false
			for n := 1; n <= 100; n++ {
				base := t.TempDir()
				source := filepath.Join(base, "source")
				if err := os.MkdirAll(filepath.Join(source, "sub"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(source, "sub", "file.txt"), original, 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(source, "a-before.txt"), []byte("before"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(source, "z-after.txt"), []byte("after"), 0o644); err != nil {
					t.Fatal(err)
				}
				target := tc.prepare(t, base, source, tc.forbidden)
				dest := filepath.Join(base, DataFile)
				ctx := &swapContext{
					Context: context.Background(),
					at:      n,
					swap: func() error {
						if err := os.Rename(filepath.Join(source, "sub"), filepath.Join(base, "moved")); err != nil {
							return err
						}
						return os.Symlink(target, filepath.Join(source, "sub"))
					},
				}
				err := ArchiveHostDir(ctx, source, dest)
				if ctx.swapErr != nil {
					t.Fatalf("N=%d: swap: %v", n, ctx.swapErr)
				}
				if err != nil && !errors.Is(err, ErrBindInvalid) {
					t.Fatalf("N=%d: error = %v, want nil or ErrBindInvalid", n, err)
				}
				entries, readErr := readRawArchive(t, dest)
				if err == nil && readErr != nil {
					t.Fatalf("N=%d: archive succeeded but reading it failed: %v", n, readErr)
				}
				for _, entry := range entries {
					if tc.underSub && !strings.HasPrefix(entry.name, "./sub/") {
						continue
					}
					if filepath.Base(entry.name) == "extra.txt" {
						t.Fatalf("N=%d: forbidden extra file archived as %q (archive err=%v)", n, entry.name, err)
					}
					if entry.typeflag == tar.TypeReg || entry.typeflag == tar.TypeRegA {
						if contentHash(entry.data) == forbiddenHash || bytes.Contains(entry.data, []byte(tc.marker)) {
							t.Fatalf("N=%d: forbidden file content archived as %q (archive err=%v)", n, entry.name, err)
						}
					}
				}
				enteredSub := false
				for _, entry := range entries {
					if entry.name == "./sub" && entry.typeflag == tar.TypeDir {
						enteredSub = true
					}
				}
				if ctx.swapped && enteredSub {
					sawSwapAfterEnteringSub = true
				}
				if !ctx.swapped {
					if err != nil {
						t.Fatalf("N=%d: no swap fired but ArchiveHostDir failed: %v", n, err)
					}
					foundOriginal := false
					for _, entry := range entries {
						if entry.name == "./sub/file.txt" && contentHash(entry.data) == originalHash {
							foundOriginal = true
						}
					}
					if !foundOriginal {
						t.Fatalf("N=%d: unswapped run did not archive the original ./sub/file.txt", n)
					}
					break
				}
				if n == 100 {
					t.Fatal("swap kept firing for 100 context call positions")
				}
			}
			if !sawSwapAfterEnteringSub {
				t.Fatal("test never exercised a swap after the walk entered sub")
			}
		})
	}
}

func assertTarExcludes(t *testing.T, data []byte, forbidden []byte, marker string, forbiddenEntries ...string) {
	t.Helper()
	forbiddenHash := contentHash(forbidden)
	if bytes.Contains(data, forbidden) || bytes.Contains(data, []byte(marker)) {
		t.Fatalf("replacement content appeared in tar output")
	}
	entries, _ := readRawTar(bytes.NewReader(data))
	for _, entry := range entries {
		for _, name := range forbiddenEntries {
			if entry.name == name || filepath.Base(entry.name) == name {
				t.Fatalf("replacement entry %q appeared in tar output", entry.name)
			}
		}
		if entry.typeflag == tar.TypeReg || entry.typeflag == tar.TypeRegA {
			if contentHash(entry.data) == forbiddenHash {
				t.Fatalf("replacement content archived as %q", entry.name)
			}
		}
	}
}

func TestWalkHostSubdirRejectsSwapAfterLstat(t *testing.T) {
	const payloadSize = 64
	replacement := []byte("REPLACED-" + strings.Repeat("z", payloadSize-len("REPLACED-")))
	base := t.TempDir()
	source := filepath.Join(base, "source")
	if err := os.MkdirAll(filepath.Join(source, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "sub", "file.txt"), []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(source, "other")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "file.txt"), replacement, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "extra.txt"), []byte("extra"), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(source)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	stale, err := root.Lstat("sub")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(source, "sub"), filepath.Join(base, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other", filepath.Join(source, "sub")); err != nil {
		t.Fatal(err)
	}
	dirPath := filepath.Join(source, "sub")
	buf := &bytes.Buffer{}
	tw := tar.NewWriter(buf)
	err = walkHostSubdir(context.Background(), tw, root, "sub", dirPath, "sub", stale, map[hostFileKey]string{})
	_ = tw.Close()
	if !errors.Is(err, ErrBindInvalid) {
		t.Fatalf("error = %v, want ErrBindInvalid", err)
	}
	if !strings.Contains(err.Error(), dirPath) {
		t.Fatalf("error = %q, want path %q", err, dirPath)
	}
	assertTarExcludes(t, buf.Bytes(), replacement, "REPLACED-", "extra.txt")
}

func TestWriteHostFileRejectsSwapAfterLstat(t *testing.T) {
	const payloadSize = 64
	original := []byte("original-" + strings.Repeat("a", payloadSize-len("original-")))
	replacement := []byte("REPLACED-" + strings.Repeat("z", payloadSize-len("REPLACED-")))
	base := t.TempDir()
	source := filepath.Join(base, "source")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	filePath := filepath.Join(source, "file.txt")
	if err := os.WriteFile(filePath, original, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "other.txt"), replacement, 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(source)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	stale, err := root.Lstat("file.txt")
	if err != nil {
		t.Fatal(err)
	}
	hdr, err := hostHeader(root, stale, filePath, "file.txt", "./file.txt", map[hostFileKey]string{})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filePath, filepath.Join(base, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other.txt", filePath); err != nil {
		t.Fatal(err)
	}
	buf := &bytes.Buffer{}
	tw := tar.NewWriter(buf)
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	err = writeHostFile(context.Background(), tw, root, "file.txt", filePath, stale, hdr)
	_ = tw.Close()
	if !errors.Is(err, ErrBindInvalid) {
		t.Fatalf("error = %v, want ErrBindInvalid", err)
	}
	if !strings.Contains(err.Error(), filePath) {
		t.Fatalf("error = %q, want path %q", err, filePath)
	}
	assertTarExcludes(t, buf.Bytes(), replacement, "REPLACED-")
}

func runBounded(fn func() error, timeout time.Duration) (error, bool) {
	done := make(chan error, 1)
	go func() {
		done <- fn()
	}()
	select {
	case err := <-done:
		return err, true
	case <-time.After(timeout):
		return nil, false
	}
}

func isFIFOUnsupported(err error) bool {
	return errors.Is(err, syscall.ENOTSUP) || errors.Is(err, syscall.EOPNOTSUPP) ||
		errors.Is(err, syscall.ENOSYS) || errors.Is(err, syscall.EPERM)
}

func TestHostArchiveHelpersRejectFIFOSwapAfterLstat(t *testing.T) {
	const timeout = 2 * time.Second
	for _, helper := range []string{"walkHostSubdir", "writeHostFile"} {
		for _, replacement := range []string{"direct", "symlink"} {
			t.Run(helper+"/"+replacement, func(t *testing.T) {
				source := t.TempDir()
				victim := filepath.Join(source, "victim")
				if helper == "walkHostSubdir" {
					if err := os.Mkdir(victim, 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(victim, "old.txt"), []byte("old"), 0o644); err != nil {
						t.Fatal(err)
					}
				} else {
					if err := os.WriteFile(victim, []byte("original"), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				root, err := os.OpenRoot(source)
				if err != nil {
					t.Fatal(err)
				}
				stale, err := root.Lstat("victim")
				if err != nil {
					_ = root.Close()
					t.Fatal(err)
				}
				var hdr *tar.Header
				if helper == "writeHostFile" {
					hdr, err = hostHeader(root, stale, victim, "victim", "./victim", map[hostFileKey]string{})
					if err != nil {
						_ = root.Close()
						t.Fatal(err)
					}
				}
				if err := os.RemoveAll(victim); err != nil {
					_ = root.Close()
					t.Fatal(err)
				}
				if replacement == "direct" {
					if err := syscall.Mkfifo(victim, 0o600); err != nil {
						_ = root.Close()
						if isFIFOUnsupported(err) {
							t.Skipf("mkfifo is unavailable: %v", err)
						}
						t.Fatalf("mkfifo %s: %v", victim, err)
					}
				} else {
					fifo := filepath.Join(source, "fifo")
					if err := syscall.Mkfifo(fifo, 0o600); err != nil {
						_ = root.Close()
						if isFIFOUnsupported(err) {
							t.Skipf("mkfifo is unavailable: %v", err)
						}
						t.Fatalf("mkfifo %s: %v", fifo, err)
					}
					if err := os.Symlink("fifo", victim); err != nil {
						_ = root.Close()
						t.Fatal(err)
					}
				}
				buf := &bytes.Buffer{}
				tw := tar.NewWriter(buf)
				if helper == "writeHostFile" {
					if err := tw.WriteHeader(hdr); err != nil {
						_ = root.Close()
						t.Fatal(err)
					}
				}
				run := func() error {
					if helper == "walkHostSubdir" {
						return walkHostSubdir(context.Background(), tw, root, "victim", victim, "victim", stale, map[hostFileKey]string{})
					}
					return writeHostFile(context.Background(), tw, root, "victim", victim, stale, hdr)
				}
				err, finished := runBounded(run, timeout)
				if !finished {
					t.Fatalf("%s blocked for more than %v on %s FIFO", helper, timeout, replacement)
				}
				_ = tw.Close()
				_ = root.Close()
				if !errors.Is(err, ErrBindInvalid) {
					t.Fatalf("error = %v, want ErrBindInvalid", err)
				}
				if !strings.Contains(err.Error(), victim) {
					t.Fatalf("error = %q, want path %q", err, victim)
				}
			})
		}
	}
}

func TestArchiveHostDirChecksCancellationOnEmptySource(t *testing.T) {
	source := t.TempDir()
	baseCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx := &swapContext{
		Context: baseCtx,
		at:      2,
		swap: func() error {
			cancel()
			return nil
		},
	}
	err := ArchiveHostDir(ctx, source, filepath.Join(t.TempDir(), DataFile))
	if !ctx.swapped {
		t.Fatal("test did not cancel after the initial context check")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestArchiveHostDirRefusesSymlinkSourceRoot(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "target")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "file.txt"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	err := ArchiveHostDir(context.Background(), link, filepath.Join(base, DataFile))
	if !errors.Is(err, ErrBindInvalid) {
		t.Fatalf("error = %v, want ErrBindInvalid", err)
	}
}

func TestArchiveHostDirRecordsSpecialFilesAsOther(t *testing.T) {
	source := t.TempDir()
	fifo := filepath.Join(source, "pipe")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("mkfifo is unavailable: %v", err)
	}
	dest := filepath.Join(t.TempDir(), DataFile)
	if err := ArchiveHostDir(context.Background(), source, dest); err != nil {
		t.Fatalf("ArchiveHostDir: %v", err)
	}
	got, err := InspectArchive(dest)
	if err != nil {
		t.Fatalf("InspectArchive: %v", err)
	}
	for _, entry := range got.Entries {
		if entry.Path == "./pipe" {
			if entry.Type != EntryOther {
				t.Fatalf("fifo entry = %+v", entry)
			}
			return
		}
	}
	t.Fatalf("fifo entry missing: %+v", got.Entries)
}
