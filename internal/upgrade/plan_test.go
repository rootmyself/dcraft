package upgrade

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

func TestPlanResolvesWithoutDownloadingAndDescribesTheChange(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{metadata: map[string][]byte{
		latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset)),
	}}
	executable := tempExecutable(t, "original")
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, &fakeInstaller{}, targetRunner("v2.0.0"))
	recorder := &stageRecorder{}

	plan, err := feature.Plan(context.Background(), invocation(map[string]string{}, i18n.MustNew(), recorder))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	want := []string{
		"도구 갱신 계획",
		"출처: " + latestAssetURL(),
		"v1.0.0",
		"v2.0.0",
		"권한: 변경하려면 " + filepath.Dir(executable),
		"변경 예정: 실행 파일 교체",
		"상태 폴더·설정·롤백 기록은 변경하지 않음",
	}
	for _, want := range want {
		if !strings.Contains(plan.Text.String(i18n.MustNew()), want) {
			t.Fatalf("plan text missing %q:\n%s", want, plan.Text.String(i18n.MustNew()))
		}
	}
	if len(downloader.downloadCalls) != 0 {
		t.Fatalf("plan downloaded the binary: %+v", downloader.downloadCalls)
	}
	if len(recorder.names) != 1 || recorder.names[0] != "resolve" {
		t.Fatalf("plan stages = %v, want only resolve", recorder.names)
	}
}

func TestPlanWithNoChangeStatesNoChangeWithoutTheReplaceEffect(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{metadata: map[string][]byte{
		latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset)),
	}}
	executable := tempExecutable(t, "original")
	feature := newTestFeature(t, testBase, "v3.0.0", executable, downloader, &fakeInstaller{}, targetRunner("v2.0.0"))

	plan, err := feature.Plan(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	text := plan.Text.String(i18n.MustNew())
	if !strings.Contains(text, "변경 없음: 이미 최신 버전") {
		t.Fatalf("no-change plan missing the no-change line:\n%s", text)
	}
	if strings.Contains(text, "변경 예정: 실행 파일 교체") {
		t.Fatalf("no-change plan claims a replacement:\n%s", text)
	}
}

func TestCheckPlanSaysItChangesNothingInEitherLanguage(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{metadata: map[string][]byte{
		latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset)),
	}}
	executable := tempExecutable(t, "original")
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, &fakeInstaller{}, targetRunner("v2.0.0"))

	ko := i18n.MustNew()
	plan, err := feature.Plan(context.Background(), invocation(map[string]string{"check": "true"}, ko, nil))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	text := plan.Text.String(ko)
	if !strings.Contains(text, "도구 갱신 확인") ||
		!strings.Contains(text, "확인 결과: 대상 버전과 다름") ||
		!strings.Contains(text, "변경 내용: 없음") ||
		!strings.Contains(text, "내려받거나 바꾸지 않음") {
		t.Fatalf("Korean check plan:\n%s", text)
	}
	if strings.Contains(text, "변경 예정") {
		t.Fatalf("Korean check plan contradicts itself:\n%s", text)
	}
	if !strings.Contains(text, "출처: "+latestAssetURL()) || !strings.Contains(text, "권한: ") {
		t.Fatalf("Korean check plan omits the source or permission:\n%s", text)
	}

	en := i18n.NewIn(i18n.LocaleEN)
	plan, err = feature.Plan(context.Background(), invocation(map[string]string{"check": "true"}, en, nil))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	text = plan.Text.String(en)
	if !strings.Contains(text, "Tool upgrade check") ||
		!strings.Contains(text, "Change: none") ||
		!strings.Contains(text, "changes no file") {
		t.Fatalf("English check plan:\n%s", text)
	}
}

// A latest plan pins the tag it showed. A release published while the
// confirmation is open must not replace the planned version.
func TestPinnedLatestPlanInstallsTheVersionItShowed(t *testing.T) {
	plannedAsset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	newerAsset := []byte("#!/bin/sh\necho dcraft v2.1.0\n")
	downloader := &fakeDownloader{
		metadata: map[string][]byte{
			latestChecksumsURL():      checksums(checksumListing("v2.0.0", plannedAsset)),
			tagChecksumsURL("v2.0.0"): checksums(checksumListing("v2.0.0", plannedAsset)),
		},
		downloadBody: plannedAsset,
	}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{}
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, installer, targetRunner("v2.0.0"))

	plan, err := feature.Plan(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if !strings.Contains(plan.Text.String(i18n.MustNew()), "v2.0.0") {
		t.Fatalf("plan did not show v2.0.0:\n%s", plan.Text.String(i18n.MustNew()))
	}

	// v2.1.0 becomes latest while the plan is on screen.
	downloader.metadata[latestChecksumsURL()] = checksums(checksumListing("v2.1.0", newerAsset))
	downloader.metadata[tagChecksumsURL("v2.1.0")] = checksums(checksumListing("v2.1.0", newerAsset))

	payload, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	info := payloadInfo(t, payload)
	if info.TargetVersion != "v2.0.0" {
		t.Fatalf("installed target = %q, want the pinned v2.0.0", info.TargetVersion)
	}
	if len(downloader.downloadCalls) != 1 || downloader.downloadCalls[0].URL != tagAssetURL("v2.0.0") {
		t.Fatalf("download calls = %+v, want the pinned tag path", downloader.downloadCalls)
	}
	if got := readFile(t, executable); got != string(plannedAsset) {
		t.Fatalf("installed executable = %q, want the planned bytes", got)
	}
	if len(installer.replaced) != 1 {
		t.Fatalf("replace calls = %+v, want one", installer.replaced)
	}
}

// A current version newer than latest is a no-op. Pinning the tag for the run
// must not turn that no-op into a downgrade.
func TestPinnedLatestPlanDoesNotDowngradeANewerCurrentVersion(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	downloader := &fakeDownloader{
		metadata: map[string][]byte{
			latestChecksumsURL():      checksums(checksumListing("v2.0.0", asset)),
			tagChecksumsURL("v2.0.0"): checksums(checksumListing("v2.0.0", asset)),
		},
		downloadBody: asset,
	}
	executable := tempExecutable(t, "original")
	installer := &fakeInstaller{}
	feature := newTestFeature(t, testBase, "v3.0.0", executable, downloader, installer, targetRunner("v2.0.0"))

	if _, err := feature.Plan(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil)); err != nil {
		t.Fatalf("Plan: %v", err)
	}
	payload, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	info := payloadInfo(t, payload)
	if info.Changed {
		t.Fatalf("pinned latest plan downgraded a newer current version: %+v", info)
	}
	if len(downloader.downloadCalls) != 0 || len(installer.replaced) != 0 {
		t.Fatalf("no-op run did work: downloads=%+v replaces=%+v", downloader.downloadCalls, installer.replaced)
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("no-op run changed the executable to %q", got)
	}
	// The run still resolves the pinned tag, not whatever is latest now.
	last := downloader.getCalls[len(downloader.getCalls)-1]
	if last != tagChecksumsURL("v2.0.0") {
		t.Fatalf("run checksum URL = %q, want the pinned tag path", last)
	}
}

func TestPinnedPlanFailsWhenTheTagIsGone(t *testing.T) {
	asset := []byte("#!/bin/sh\necho dcraft v2.0.0\n")
	newerAsset := []byte("#!/bin/sh\necho dcraft v2.1.0\n")
	downloader := &fakeDownloader{metadata: map[string][]byte{
		latestChecksumsURL(): checksums(checksumListing("v2.0.0", asset)),
	}}
	executable := tempExecutable(t, "original")
	feature := newTestFeature(t, testBase, "v1.0.0", executable, downloader, &fakeInstaller{}, targetRunner("v2.0.0"))

	if _, err := feature.Plan(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil)); err != nil {
		t.Fatalf("Plan: %v", err)
	}
	downloader.metadata[latestChecksumsURL()] = checksums(checksumListing("v2.1.0", newerAsset))

	_, err := feature.Run(context.Background(), invocation(map[string]string{}, i18n.MustNew(), nil))
	if categoryOf(t, err) != core.CategoryUpgradeReleaseUnavailable {
		t.Fatalf("category = %q, want upgrade_release_unavailable", categoryOf(t, err))
	}
	if got := readFile(t, executable); got != "original" {
		t.Fatalf("original changed after the pinned tag disappeared: %q", got)
	}
}
