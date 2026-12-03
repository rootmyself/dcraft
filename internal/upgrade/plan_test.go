package upgrade

import (
	"context"
	"strings"
	"testing"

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
	for _, want := range []string{"도구 갱신 계획", "v1.0.0", "v2.0.0", "변경 예정: 실행 파일 교체", "상태 폴더·설정·롤백 기록은 변경하지 않음"} {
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
	if !strings.Contains(plan.Text.String(ko), "도구 갱신 확인") || !strings.Contains(plan.Text.String(ko), "내려받거나 바꾸지 않음") {
		t.Fatalf("Korean check plan:\n%s", plan.Text.String(ko))
	}

	en := i18n.NewIn(i18n.LocaleEN)
	plan, err = feature.Plan(context.Background(), invocation(map[string]string{"check": "true"}, en, nil))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if !strings.Contains(plan.Text.String(en), "Tool upgrade check") || !strings.Contains(plan.Text.String(en), "does not download or change") {
		t.Fatalf("English check plan:\n%s", plan.Text.String(en))
	}
}
