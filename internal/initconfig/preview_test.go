package initconfig

import (
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/i18n"
)

// Dockerfile mode prints the build context and the Dockerfile as two lines, the
// same text the pre-migration preview printed. The catalog entry carries both
// arguments; a single-argument entry loses the second line and appends
// %!(EXTRA string=...).
func TestPreviewDockerfileModeKeepsBothLines(t *testing.T) {
	p := &prepared{
		input: Input{
			Mode:       ModeDockerfile,
			Service:    "app",
			Context:    "./app",
			Dockerfile: "Dockerfile",
		},
		dest:        Destination{Path: "/work/compose.yaml", Dir: "/work"},
		spec:        &Spec{Content: "services: {}\n"},
		validation:  Validation{Checked: true, Command: "docker compose config", ProjectName: "work", Services: []string{"app"}},
		nextCommand: "dcraft up",
	}
	got := previewText(p)
	want := text(msgPreviewService) + ": app\n" +
		"빌드 컨텍스트: ./app\nDockerfile: Dockerfile\n" +
		text(msgPreviewPath)
	if !strings.Contains(got, want) {
		t.Fatalf("preview does not keep both Dockerfile lines:\n%s", got)
	}
	if strings.Contains(got, "%!") {
		t.Fatalf("preview carries a format error:\n%s", got)
	}
}

// The migration moves strings; it does not rewrite them. These are the exact
// pre-migration Korean lines for the compose next actions and the Dockerfile
// preview.
func TestRestoredKoreanWording(t *testing.T) {
	cases := map[i18n.MsgID]string{
		msgComposeNoFile:    "생성한 파일은 저장하지 않았음.",
		msgComposeUnchanged: "저장된 파일은 없으며 기존 파일도 변경되지 않았음.",
	}
	for id, want := range cases {
		if got := text(id); got != want {
			t.Fatalf("%s = %q, want %q", id, got, want)
		}
	}
	if got, want := text(msgBuildContext, "./app", "Dockerfile"), "빌드 컨텍스트: ./app\nDockerfile: Dockerfile\n"; got != want {
		t.Fatalf("build context = %q, want %q", got, want)
	}
}
