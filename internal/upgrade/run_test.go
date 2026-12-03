package upgrade

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

const testBase = "https://releases.example/dcraft"

func latestChecksumsURL() string { return testBase + "/releases/latest/download/SHA256SUMS" }
func latestAssetURL() string     { return testBase + "/releases/latest/download/dcraft_darwin_arm64" }

func tagChecksumsURL(tag string) string {
	return testBase + "/releases/download/" + tag + "/SHA256SUMS"
}

func tagAssetURL(tag string) string {
	return testBase + "/releases/download/" + tag + "/dcraft_darwin_arm64"
}

func versionedName(tag string) string { return "dcraft_" + tag + "_darwin_arm64" }

// checksumListing publishes the versioned entry for this platform only; that is
// the entry self-upgrade reads the tag from.
func checksumListing(tag string, asset []byte) map[string][]byte {
	return map[string][]byte{versionedName(tag): asset}
}

func invocation(options map[string]string, catalog *i18n.Catalog, reporter core.Reporter) core.Invocation {
	return core.Invocation{Options: options, Catalog: catalog, Reporter: reporter}
}

func payloadInfo(t *testing.T, data any) Info {
	t.Helper()
	payload, ok := data.(Payload)
	if !ok {
		t.Fatalf("payload = %T, want upgrade.Payload", data)
	}
	return payload.Upgrade
}

func categoryOf(t *testing.T, err error) core.Category {
	t.Helper()
	var failure *core.Error
	if !errors.As(err, &failure) || len(failure.Diagnostics) == 0 {
		t.Fatalf("error = %v, want a core failure", err)
	}
	return failure.Diagnostics[0].Category
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCheckReportsLatestWithoutDownloadingOrWriting(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{metadata: map[string][]byte{
		latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset)),
	}}
	executable := tempExecutable(t, "original")
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, &fakeInstaller{}, targetRunner("v2.0.0"))
	catalog := i18n.MustNew()
	recorder := &stageRecorder{}

	payload, err := feature.Run(context.Background(), invocation(map[string]string{"check": "true"}, catalog, recorder))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	info := payloadInfo(t, payload)
	if !info.Check || !info.Changed {
		t.Fatalf("info = %+v, want check and change", info)
	}
	if info.CurrentVersion != "v1.0.0" || info.TargetVersion != "v2.0.0" {
		t.Fatalf("versions = %q -> %q", info.CurrentVersion, info.TargetVersion)
	}
	if info.Destination != executable {
		t.Fatalf("destination = %q, want %q", info.Destination, executable)
	}
	if info.ChecksumVerified || info.VersionOutput != "" {
		t.Fatalf("check verified a binary: %+v", info)
	}
	if len(downloader.getCalls) != 1 || downloader.getCalls[0] != latestChecksumsURL() {
		t.Fatalf("metadata calls = %v, want the latest checksum list only", downloader.getCalls)
	}
	if len(downloader.downloadCalls) != 0 {
		t.Fatalf("check downloaded a binary: %+v", downloader.downloadCalls)
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("check changed the executable to %q", got)
	}
	if len(recorder.names) != 1 || recorder.names[0] != "resolve" {
		t.Fatalf("stages = %v, want only resolve", recorder.names)
	}
}

func TestNewerReleaseReplacesTheExecutableAndRunsIt(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{
		metadata:     map[string][]byte{latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset))},
		downloadBody: asset,
	}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{}
	runner := targetRunner("v2.0.0")
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, installer, runner)
	recorder := &stageRecorder{}

	payload, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), recorder))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	info := payloadInfo(t, payload)
	if info.Check || !info.Changed || !info.ChecksumVerified {
		t.Fatalf("info = %+v, want a verified change", info)
	}
	if info.VersionOutput != versionOutput("v2.0.0") {
		t.Fatalf("version output = %q", info.VersionOutput)
	}
	if got := readFile(t, executable); got != string(asset) {
		t.Fatalf("installed executable = %q, want the downloaded bytes", got)
	}
	if len(downloader.downloadCalls) != 1 || downloader.downloadCalls[0].URL != latestAssetURL() {
		t.Fatalf("download calls = %+v", downloader.downloadCalls)
	}
	if len(installer.replaced) != 1 {
		t.Fatalf("replace calls = %+v, want one", installer.replaced)
	}
	if got := installer.replaced[0].Mode; got != 0o755 {
		t.Fatalf("replace mode = %v, want 0755", got)
	}
	if len(runner.calls) != 2 {
		t.Fatalf("version runs = %v, want the temporary and installed files", runner.calls)
	}
	if runner.calls[1] != executable {
		t.Fatalf("installed version run = %q, want %q", runner.calls[1], executable)
	}
	wantStages := []string{"resolve", "download", "verify", "replace", "recheck"}
	if strings.Join(recorder.names, ",") != strings.Join(wantStages, ",") {
		t.Fatalf("stages = %v, want %v", recorder.names, wantStages)
	}
}

func TestAlreadyLatestChangesNothing(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{
		metadata:     map[string][]byte{latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset))},
		downloadBody: asset,
	}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{}
	runner := targetRunner("v2.0.0")
	feature := newTestFeature(t, testBase, "v2.0.0", executable, downloader, installer, runner)

	payload, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	info := payloadInfo(t, payload)
	if info.Changed || info.Check || info.ChecksumVerified {
		t.Fatalf("info = %+v, want no change", info)
	}
	if len(downloader.downloadCalls) != 0 || len(installer.replaced) != 0 || len(runner.calls) != 0 {
		t.Fatalf("already latest did work: downloads=%v replaces=%v runs=%v", downloader.downloadCalls, installer.replaced, runner.calls)
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("already latest changed the executable to %q", got)
	}
}

func TestExplicitTagInstallsThatVersionIncludingADowngrade(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v1.5.0\n")
	tag := "v1.5.0"
	downloader := &fakeDownloader{
		metadata:     map[string][]byte{tagChecksumsURL(tag): checksums(checksumListing(tag, asset))},
		downloadBody: asset,
	}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{}
	feature := newTestFeature(t, testBase, "v2.0.0", executable, downloader, installer, targetRunner(tag))

	payload, err := feature.Run(context.Background(), invocation(map[string]string{"to": tag}, i18n.MustNew(), nil))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	info := payloadInfo(t, payload)
	if !info.Changed || info.TargetVersion != tag {
		t.Fatalf("info = %+v, want a downgrade to %s", info, tag)
	}
	if len(downloader.downloadCalls) != 1 || downloader.downloadCalls[0].URL != tagAssetURL(tag) {
		t.Fatalf("download calls = %+v", downloader.downloadCalls)
	}
	if len(installer.replaced) != 1 || readFile(t, executable) != string(asset) {
		t.Fatalf("explicit tag did not replace the file: %+v", installer.replaced)
	}
}

func TestExplicitSameTagChangesNothing(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{metadata: map[string][]byte{
		tagChecksumsURL("v2.0.0"): checksums(checksumListing("v2.0.0", asset)),
	}}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{}
	feature := newTestFeature(t, testBase, "2.0.0", executable, downloader, installer, targetRunner("v2.0.0"))

	payload, err := feature.Run(context.Background(), invocation(map[string]string{"to": "v2.0.0"}, i18n.MustNew(), nil))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if info := payloadInfo(t, payload); info.Changed {
		t.Fatalf("same tag reported a change: %+v", info)
	}
	if len(downloader.downloadCalls) != 0 || len(installer.replaced) != 0 {
		t.Fatal("same tag downloaded or replaced")
	}
}

func TestChecksumMismatchKeepsTheOriginal(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{
		metadata: map[string][]byte{latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset))},
		// The bytes on the wire differ from the published checksum.
		downloadBody: []byte("tampered"),
	}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{}
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, installer, targetRunner("v2.0.0"))

	_, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if categoryOf(t, err) != core.CategoryUpgradeIntegrityMismatch {
		t.Fatalf("category = %q, want upgrade_integrity_mismatch", categoryOf(t, err))
	}
	if len(installer.replaced) != 0 {
		t.Fatalf("replace ran after a checksum mismatch: %+v", installer.replaced)
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("original changed after a checksum mismatch: %q", got)
	}
}

func TestWritePermissionFailureKeepsTheOriginal(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores the directory write bit")
	}
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{
		metadata:     map[string][]byte{latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset))},
		downloadBody: asset,
	}
	dir := t.TempDir()
	executable := filepath.Join(dir, "dcraft")
	if err := os.WriteFile(executable, []byte("original"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if probe, err := os.MkdirTemp(dir, "probe"); err == nil {
		_ = os.RemoveAll(probe)
		t.Skip("the filesystem does not enforce the directory write bit")
	}
	installer := &fakeInstaller{}
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, installer, targetRunner("v2.0.0"))

	_, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if categoryOf(t, err) != core.CategoryUpgradePermission {
		t.Fatalf("category = %q, want upgrade_permission", categoryOf(t, err))
	}
	if len(downloader.downloadCalls) != 0 || len(installer.replaced) != 0 {
		t.Fatal("an unwritable directory still downloaded or replaced")
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("original changed after a permission failure: %q", got)
	}
}

func TestReleaseUnavailableKeepsTheOriginalWithActions(t *testing.T) {
	downloader := &fakeDownloader{getErr: errors.New("dial tcp: connection refused")}
	executable := tempExecutable(t, "original")
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, &fakeInstaller{}, targetRunner("v2.0.0"))

	_, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if categoryOf(t, err) != core.CategoryUpgradeReleaseUnavailable {
		t.Fatalf("category = %q, want upgrade_release_unavailable", categoryOf(t, err))
	}
	var failure *core.Error
	if !errors.As(err, &failure) {
		t.Fatal("not a core failure")
	}
	diag := failure.Diagnostics[0]
	if len(diag.NextActions) < 2 {
		t.Fatalf("next actions = %v, want at least two", diag.NextActions)
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("original changed after a release failure: %q", got)
	}
}

func TestDownloadFailureKeepsTheOriginal(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{
		metadata:    map[string][]byte{latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset))},
		downloadErr: errors.New("connection reset"),
	}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{}
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, installer, targetRunner("v2.0.0"))

	_, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if categoryOf(t, err) != core.CategoryUpgradeDownloadFailed {
		t.Fatalf("category = %q, want upgrade_download_failed", categoryOf(t, err))
	}
	if len(installer.replaced) != 0 {
		t.Fatalf("replace ran after a download failure: %+v", installer.replaced)
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("original changed after a download failure: %q", got)
	}
}

func TestMissingChecksumEntryIsIntegrityUnavailable(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	listing := checksums(map[string][]byte{
		"dcraft_v2.0.0_linux_amd64":  asset,
		"dcraft_v2.0.0_darwin_amd64": asset,
	})
	downloader := &fakeDownloader{metadata: map[string][]byte{latestChecksumsURL(): listing}}
	executable := tempExecutable(t, "original")
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, &fakeInstaller{}, targetRunner("v2.0.0"))

	_, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if categoryOf(t, err) != core.CategoryUpgradeIntegrityUnavail {
		t.Fatalf("category = %q, want upgrade_integrity_unavailable", categoryOf(t, err))
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("original changed without a checksum entry: %q", got)
	}
}

// A checksum list built with `sha256sum dcraft_*` includes the versionless
// copy. It is not a tag and must not make the list ambiguous.
func TestFindChecksumSkipsTheVersionlessCopy(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	listing := checksums(map[string][]byte{
		"dcraft_v2.0.0_darwin_arm64": asset,
		"dcraft_darwin_arm64":        asset,
	})

	for _, tag := range []string{"", "v2.0.0"} {
		gotTag, _, err := findChecksum(listing, tag, "darwin", "arm64")
		if err != nil {
			t.Fatalf("findChecksum(tag=%q): %v", tag, err)
		}
		if gotTag != "v2.0.0" {
			t.Fatalf("findChecksum(tag=%q) tag = %q, want v2.0.0", tag, gotTag)
		}
	}
}

func TestReplacePermissionFailureKeepsTheOriginal(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{
		metadata:     map[string][]byte{latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset))},
		downloadBody: asset,
	}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{replaceErr: fs.ErrPermission}
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, installer, targetRunner("v2.0.0"))

	_, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if categoryOf(t, err) != core.CategoryUpgradePermission {
		t.Fatalf("category = %q, want upgrade_permission", categoryOf(t, err))
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("original changed after a replace permission failure: %q", got)
	}
}

func TestLatestUsesTheLatestPathAndExplicitTagMayUseAPrerelease(t *testing.T) {
	stable := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	pre := []byte("#!/bin/sh\necho dcraft v2.1.0-rc.1\n")
	downloader := &fakeDownloader{
		metadata: map[string][]byte{
			latestChecksumsURL():           checksums(checksumListing("v2.0.0", stable)),
			tagChecksumsURL("v2.1.0-rc.1"): checksums(checksumListing("v2.1.0-rc.1", pre)),
		},
		downloadBody: stable,
	}
	executable := tempExecutable(t, "original")
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, &fakeInstaller{}, targetRunner("v2.0.0"))

	if _, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil)); err != nil {
		t.Fatalf("latest Run: %v", err)
	}
	for _, call := range append(downloader.getCalls, downloadURLs(downloader)...) {
		if strings.Contains(call, "/releases/download/") {
			t.Fatalf("latest used a tag path: %s", call)
		}
	}
	if got := downloader.getCalls[0]; got != latestChecksumsURL() {
		t.Fatalf("latest checksum URL = %q", got)
	}

	// An explicit tag is the only way to reach a prerelease.
	downloader.metadata[tagChecksumsURL("v2.1.0-rc.1")] = checksums(checksumListing("v2.1.0-rc.1", pre))
	downloader.downloadBody = pre
	exe2 := tempExecutable(t, "original")
	feature2 := newTestFeature(t, testBase, "v1.0.0", exe2, downloader, &fakeInstaller{}, targetRunner("v2.1.0-rc.1"))
	if _, err := feature2.Run(context.Background(), invocation(map[string]string{"to": "v2.1.0-rc.1"}, i18n.MustNew(), nil)); err != nil {
		t.Fatalf("--to prerelease Run: %v", err)
	}
	if !strings.Contains(downloader.getCalls[1], "/releases/download/v2.1.0-rc.1/") {
		t.Fatalf("explicit checksum URL = %q", downloader.getCalls[1])
	}
	if got := downloadURLs(downloader)[1]; !strings.Contains(got, "/releases/download/v2.1.0-rc.1/") {
		t.Fatalf("explicit asset URL = %q", got)
	}
}

func downloadURLs(d *fakeDownloader) []string {
	out := make([]string, len(d.downloadCalls))
	for i, call := range d.downloadCalls {
		out[i] = call.URL
	}
	return out
}

func TestInvalidToTagIsAnInvalidOption(t *testing.T) {
	downloader := &fakeDownloader{}
	executable := tempExecutable(t, "original")
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, &fakeInstaller{}, targetRunner("v2.0.0"))

	_, err := feature.Run(context.Background(), invocation(map[string]string{"to": "v1.0.0/../evil"}, i18n.MustNew(), nil))
	if categoryOf(t, err) != core.CategoryInvalidOption {
		t.Fatalf("category = %q, want invalid_option", categoryOf(t, err))
	}
	if len(downloader.getCalls) != 0 {
		t.Fatalf("invalid tag reached the network: %v", downloader.getCalls)
	}
}

func TestPreReplaceVersionCheckFailureKeepsTheOriginal(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v9.9.9\n")
	downloader := &fakeDownloader{
		metadata:     map[string][]byte{latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset))},
		downloadBody: asset,
	}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{}
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, installer, targetRunner("v9.9.9"))

	_, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if categoryOf(t, err) != core.CategoryUpgradeVerifyFailed {
		t.Fatalf("category = %q, want upgrade_verify_failed", categoryOf(t, err))
	}
	if len(installer.replaced) != 0 {
		t.Fatalf("replace ran after a failed version check: %+v", installer.replaced)
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("original changed after a failed version check: %q", got)
	}
}

func TestPostReplaceVersionCheckFailureReportsTheInstalledFile(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{
		metadata:     map[string][]byte{latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset))},
		downloadBody: asset,
	}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{}
	runner := &versionRunner{output: func(call int, path string) string {
		if call == 0 {
			return versionOutput("v2.0.0")
		}
		return versionOutput("v0.0.0")
	}}
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, installer, runner)

	_, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if categoryOf(t, err) != core.CategoryUpgradeVerifyFailed {
		t.Fatalf("category = %q, want upgrade_verify_failed", categoryOf(t, err))
	}
	if len(installer.replaced) != 1 {
		t.Fatalf("replace calls = %+v, want the installed file to be checked", installer.replaced)
	}
	if got := readFile(t, executable); got != string(asset) {
		t.Fatalf("installed executable = %q", got)
	}
	var failure *core.Error
	if !errors.As(err, &failure) {
		t.Fatal("not a core failure")
	}
	if len(failure.Diagnostics[0].NextActions) == 0 {
		t.Fatal("post-replace failure has no next action")
	}
}
