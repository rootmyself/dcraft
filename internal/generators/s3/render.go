package s3

import (
	"path/filepath"
	"strings"

	"github.com/rootmyself/dcraft/internal/generators"
	"github.com/rootmyself/dcraft/internal/i18n"
)

type renderInput struct {
	layout  generators.Layout
	source  string
	mode    Mode
	profile string
}

// render produces the reviewed script. Every user-supplied value is passed
// through shQuote in an executable position; comments only display values that
// were already validated (no control characters, credentials or query strings).
func render(in renderInput, cat *i18n.Catalog) []byte {
	modeLabel := text(msgModeLabelSync)
	if in.mode == ModeTar {
		modeLabel = text(msgModeLabelTar)
	}
	projectDirExpr := ""
	if in.layout.ScriptInsideProject {
		rel := filepath.ToSlash(in.layout.ScriptToProject)
		if rel == "." {
			projectDirExpr = `PROJECT_DIR=$(CDPATH= cd -- "$SELF_DIR" && pwd -P)`
		} else {
			projectDirExpr = `PROJECT_DIR=$(CDPATH= cd -- "$SELF_DIR"/` + shQuote(rel) + ` && pwd -P)`
		}
	} else {
		projectDirExpr = "PROJECT_DIR=" + shQuote(in.layout.ProjectDir)
	}
	destExpr := "DEST=" + shQuote(in.layout.Destination)
	if !filepath.IsAbs(in.layout.DestinationRel) {
		destExpr = `DEST="$PROJECT_DIR"/` + shQuote(filepath.ToSlash(in.layout.DestinationRel))
	}
	scriptArg := in.layout.ScriptRel
	if scriptArg == "" {
		scriptArg = in.layout.ScriptPath
	}
	profileNote := text(msgProfileNone)
	if in.profile != "" {
		profileNote = i18n.Resolve(cat, msgProfileNamed, in.profile)
	}

	body := syncScriptTemplate
	if in.mode == ModeTar {
		body = tarScriptTemplate
	}
	replacer := strings.NewReplacer(
		"{{SOURCE}}", in.source,
		"{{SOURCE_SH}}", shQuote(in.source),
		"{{MODE}}", string(in.mode),
		"{{MODE_LABEL}}", modeLabel,
		"{{DEST}}", in.layout.Destination,
		"{{PROJECT_DIR}}", in.layout.ProjectDir,
		"{{PROFILE}}", in.profile,
		"{{PROFILE_SH}}", shQuote(in.profile),
		"{{PROFILE_NOTE}}", profileNote,
		"{{PROJECT_DIR_EXPR}}", projectDirExpr,
		"{{DEST_EXPR}}", destExpr,
		"{{SCRIPT_ARG}}", shQuote(scriptArg),
	)
	all := append(scriptMessages(cat), "{{LOCALE}}", string(i18n.OrKorean(cat).Active()))
	return []byte(strings.NewReplacer(all...).Replace(replacer.Replace(body)))
}

// shQuote makes one POSIX single-quoted word. The generated script never
// interpolates user input into an unquoted position.
func shQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
