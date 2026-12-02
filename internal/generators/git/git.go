// Package git renders the reviewed, non-destructive Git host script produced
// by `dcraft generate-git-hook`. It never contacts a remote: all ref decisions
// that need the remote (a bare short name being a branch or a tag) are made by
// the generated script when the user runs it, not during generation.
package git

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/rootmyself/dcraft/internal/generators"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Kind is how a ref is resolved. Auto means the generated script asks the
// remote whether the short name is a branch or a tag.
type Kind string

const (
	KindAuto   Kind = "auto"
	KindBranch Kind = "branch"
	KindTag    Kind = "tag"
	KindCommit Kind = "commit"
)

// Input is one generation request. Layout is already validated by
// generators.ResolveLayout; Repository, Ref and Stage are validated here.
type Input struct {
	Layout     generators.Layout
	Repository string
	Ref        string
	Stage      string
	// Catalog is the language the script copy is generated in. A nil catalog
	// resolves in Korean, the migration default.
	Catalog *i18n.Catalog
}

// Generated is the rendered script and its identity. Content is UTF-8 without
// a BOM and ends with a newline; SHA256 is the content digest the hook trust
// record will later show.
type Generated struct {
	Layout     generators.Layout
	Repository string
	Ref        string
	RefShort   string
	Kind       Kind
	Stage      string
	Content    []byte
	SHA256     string
	Existed    bool
}

var (
	fullSHARe  = regexp.MustCompile(`^[0-9a-fA-F]{40}$|^[0-9a-fA-F]{64}$`)
	shortSHARe = regexp.MustCompile(`^[0-9a-fA-F]{4,39}$`)
)

// ClassifyRef maps an explicit ref spelling to a script variant. A bare name
// stays KindAuto because generation must not contact the remote; the generated
// script disambiguates a branch from a tag at execution time.
func ClassifyRef(raw string) (Kind, string, error) {
	ref := strings.TrimSpace(raw)
	if ref == "" {
		return "", "", inputError("ref", msgRefMissing, "")
	}
	if hasControl(ref) {
		return "", "", inputError("ref", msgRefControl, "")
	}
	if strings.HasPrefix(ref, "-") {
		return "", "", inputError("ref", msgRefDash, ref)
	}
	if strings.EqualFold(ref, "HEAD") {
		return "", "", inputError("ref", msgRefHead, ref)
	}
	switch {
	case fullSHARe.MatchString(ref):
		return KindCommit, strings.ToLower(ref), nil
	case strings.HasPrefix(ref, "refs/heads/"):
		short := strings.TrimPrefix(ref, "refs/heads/")
		if err := validateShortRef(text(msgKindLabelBranch), short); err != nil {
			return "", "", err
		}
		return KindBranch, short, nil
	case strings.HasPrefix(ref, "refs/tags/"):
		short := strings.TrimPrefix(ref, "refs/tags/")
		if err := validateShortRef("tag", short); err != nil {
			return "", "", err
		}
		return KindTag, short, nil
	case strings.HasPrefix(ref, "refs/"):
		return "", "", inputError("ref", msgRefFullForm, ref)
	case shortSHARe.MatchString(ref):
		return "", "", inputError("ref", msgRefShortSHA, ref)
	default:
		if err := validateShortRef("auto", ref); err != nil {
			return "", "", err
		}
		return KindAuto, ref, nil
	}
}

func validateShortRef(kind, ref string) error {
	if ref == "" {
		return inputError("ref", msgRefNameEmpty, "")
	}
	if strings.HasPrefix(ref, "/") || strings.HasSuffix(ref, "/") || strings.Contains(ref, "//") {
		return inputError("ref", msgRefNameSlash, ref)
	}
	if strings.HasSuffix(ref, ".") {
		return inputError("ref", msgRefNameDot, ref)
	}
	if strings.Contains(ref, "..") {
		return inputError("ref", msgRefNameDotDot, ref)
	}
	if strings.ContainsAny(ref, " ~^:?*[\\\t") || strings.Contains(ref, "@{") {
		return inputError("ref", msgRefNameChars, ref)
	}
	for _, part := range strings.Split(ref, "/") {
		if part == "" || part == "." || part == ".." || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return inputError("ref", msgRefNameComponent, ref)
		}
	}
	if kind != "auto" {
		// A conservative local check; the generated script runs
		// `git check-ref-format` again before touching the destination.
	}
	return nil
}

func hasControl(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// Build validates all generation inputs, resolves the project-scoped paths and
// renders the script. It performs no network access and writes no file.
func Build(in Input) (Generated, error) {
	repo := strings.TrimSpace(in.Repository)
	if repo == "" {
		return Generated{}, inputError("repo", msgRepoMissing, "")
	}
	if hasControl(repo) {
		return Generated{}, inputError("repo", msgRepoControl, "")
	}
	if strings.HasPrefix(repo, "-") {
		return Generated{}, inputError("repo", msgRepoDash, repo)
	}
	if credentialsInRepo(repo) {
		return Generated{}, inputError("repo",
			msgDie4, repo)
	}
	kind, short, err := ClassifyRef(in.Ref)
	if err != nil {
		return Generated{}, err
	}
	stage := strings.TrimSpace(in.Stage)
	if stage != "pre" && stage != "post" {
		return Generated{}, inputError("stage", msgStageInvalid, stage)
	}
	if in.Layout.ProjectDir == "" || in.Layout.Destination == "" || in.Layout.ScriptPath == "" {
		return Generated{}, inputError("layout", msgLayoutAllMissing, "")
	}

	content := render(renderInput{
		layout: in.Layout,
		repo:   repo,
		ref:    short,
		kind:   kind,
		stage:  stage,
	}, in.Catalog)
	sum := sha256.Sum256(content)
	existed := false
	if info, statErr := os.Lstat(in.Layout.ScriptPath); statErr == nil {
		existed = true
		if info.IsDir() || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return Generated{}, inputError("output", msgOutputNotRegular, in.Layout.ScriptPath)
		}
	} else if !os.IsNotExist(statErr) {
		return Generated{}, statErr
	}
	return Generated{
		Layout:     in.Layout,
		Repository: repo,
		Ref:        in.Ref,
		RefShort:   short,
		Kind:       kind,
		Stage:      stage,
		Content:    content,
		SHA256:     hex.EncodeToString(sum[:]),
		Existed:    existed,
	}, nil
}

// inputError builds one rejected input in the language the run started in. It
// resolves the catalog key here so every generator reports the same words.
func inputError(field string, id i18n.MsgID, detail string) *generators.InputError {
	return &generators.InputError{Field: field, Message: text(id), Detail: detail}
}

// credentialsInRepo rejects userinfo that could be stored on disk:
// any userinfo on http(s) (often a token) and a password in another scheme.
// A plain SSH username (`git@host`, `ssh://git@host`) is not a credential.
func credentialsInRepo(repo string) bool {
	schemeEnd := strings.Index(repo, "://")
	if schemeEnd < 0 {
		return false
	}
	scheme := strings.ToLower(repo[:schemeEnd])
	rest := repo[schemeEnd+3:]
	authority := rest
	if cut := strings.IndexAny(rest, "/?#"); cut >= 0 {
		authority = rest[:cut]
	}
	at := strings.LastIndex(authority, "@")
	if at < 0 {
		return false
	}
	userinfo := authority[:at]
	if scheme == "http" || scheme == "https" {
		return true
	}
	return strings.Contains(userinfo, ":")
}

type renderInput struct {
	layout generators.Layout
	repo   string
	ref    string
	kind   Kind
	stage  string
}

func render(in renderInput, cat *i18n.Catalog) []byte {
	stageLabel := i18n.Resolve(cat, msgStageLabelPre)
	if in.stage == "post" {
		stageLabel = i18n.Resolve(cat, msgStageLabelPost)
	}
	kindLabel := i18n.Resolve(cat, msgKindLabelAuto)
	switch in.kind {
	case KindBranch:
		kindLabel = i18n.Resolve(cat, msgKindLabelBranch)
	case KindTag:
		kindLabel = i18n.Resolve(cat, msgKindLabelTag)
	case KindCommit:
		kindLabel = i18n.Resolve(cat, msgKindLabelCommit)
	}
	projectDirExpr := ""
	if in.layout.ScriptInsideProject {
		rel := filepathSlash(in.layout.ScriptToProject)
		if rel == "." {
			projectDirExpr = `PROJECT_DIR=$(CDPATH= cd -- "$SELF_DIR" && pwd -P)`
		} else {
			projectDirExpr = `PROJECT_DIR=$(CDPATH= cd -- "$SELF_DIR"/` + shQuote(rel) + ` && pwd -P)`
		}
	} else {
		projectDirExpr = "PROJECT_DIR=" + shQuote(in.layout.ProjectDir)
	}
	destExpr := "DEST=" + shQuote(in.layout.Destination)
	if insideProject(in.layout) {
		destExpr = `DEST="$PROJECT_DIR"/` + shQuote(filepathSlash(in.layout.DestinationRel))
	}
	scriptArg := in.layout.ScriptRel
	if scriptArg == "" {
		scriptArg = in.layout.ScriptPath
	}

	script := gitScriptTemplate
	replacer := strings.NewReplacer(
		"{{REPO}}", in.repo,
		"{{REF}}", in.ref,
		"{{KIND_LABEL}}", kindLabel,
		"{{STAGE_LABEL}}", stageLabel,
		"{{PROJECT_DIR}}", in.layout.ProjectDir,
		"{{DEST}}", in.layout.Destination,
		"{{REPO_SH}}", shQuote(in.repo),
		"{{REF_SH}}", shQuote(in.ref),
		"{{KIND_SH}}", shQuote(string(in.kind)),
		"{{PROJECT_DIR_EXPR}}", projectDirExpr,
		"{{DEST_EXPR}}", destExpr,
		"{{STAGE}}", in.stage,
		"{{SCRIPT_ARG}}", shQuote(scriptArg),
	)
	all := append(scriptMessages(cat), "{{LOCALE}}", string(i18n.OrKorean(cat).Active()))
	return []byte(replacer.Replace(strings.NewReplacer(all...).Replace(script)))
}

func insideProject(layout generators.Layout) bool {
	return !filepath.IsAbs(layout.DestinationRel)
}

func filepathSlash(path string) string { return filepath.ToSlash(path) }

// shQuote makes one POSIX single-quoted word. The generated script never
// interpolates user input into an unquoted position.
func shQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
