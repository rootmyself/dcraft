// Package s3 renders the reviewed, non-destructive S3 host scripts produced by
// `dcraft generate-s3-hook`. It never contacts S3 and never invokes the AWS CLI:
// every download decision is made by the generated script when the user runs it.
package s3

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"unicode"

	"github.com/rootmyself/dcraft/internal/generators"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Mode selects the generated script behavior.
type Mode string

const (
	// ModeSync mirrors an S3 prefix into the destination without deleting
	// files that exist only locally.
	ModeSync Mode = "sync"
	// ModeTar downloads one .tar.gz object, verifies and validates it, then
	// extracts it into a fresh temporary folder before copying.
	ModeTar Mode = "tar"
)

// Input is one generation request. Layout is already validated by
// generators.ResolveLayout; Source, Mode and Profile are validated here.
type Input struct {
	Layout  generators.Layout
	Source  string
	Mode    Mode
	Profile string
	// Catalog is the language the script copy is generated in. A nil catalog
	// resolves in Korean, the migration default.
	Catalog *i18n.Catalog
}

// Generated is the rendered script and its identity. Content is UTF-8 without
// a BOM and ends with a newline; SHA256 is the content digest the hook trust
// record will later show.
type Generated struct {
	Layout  generators.Layout
	Source  string
	Mode    Mode
	Profile string
	Content []byte
	SHA256  string
	Existed bool
}

var (
	bucketRe  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*[A-Za-z0-9]$`)
	profileRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._@+-]*$`)
)

// Build validates all generation inputs and renders the script. It performs no
// network access, runs no AWS CLI command and writes no file.
func Build(in Input) (Generated, error) {
	source, err := normalizeSource(in.Source, in.Mode)
	if err != nil {
		return Generated{}, err
	}
	profile, err := normalizeProfile(in.Profile)
	if err != nil {
		return Generated{}, err
	}
	if in.Layout.ProjectDir == "" || in.Layout.Destination == "" || in.Layout.ScriptPath == "" {
		return Generated{}, inputError("layout", msgLayoutAllMissing, "")
	}

	content := render(renderInput{layout: in.Layout, source: source, mode: in.Mode, profile: profile}, in.Catalog)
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
		Layout:  in.Layout,
		Source:  source,
		Mode:    in.Mode,
		Profile: profile,
		Content: content,
		SHA256:  hex.EncodeToString(sum[:]),
		Existed: existed,
	}, nil
}

func normalizeSource(raw string, mode Mode) (string, error) {
	source := strings.TrimSpace(raw)
	if source == "" {
		return "", inputError("source", msgSourceMissing, "")
	}
	if mode != ModeSync && mode != ModeTar {
		return "", inputError("mode", msgModeInvalid, "")
	}
	if hasControl(source) || strings.IndexFunc(source, unicode.IsSpace) >= 0 {
		return "", inputError("source", msgSourceControl, "")
	}
	if !strings.HasPrefix(source, "s3://") {
		return "", inputError("source", msgSourceScheme, "")
	}
	rest := strings.TrimPrefix(source, "s3://")
	authority := rest
	key := ""
	if cut := strings.IndexByte(rest, '/'); cut >= 0 {
		authority = rest[:cut]
		key = rest[cut+1:]
	}
	if authority == "" {
		return "", inputError("source", msgSourceBucket, "")
	}
	if strings.Contains(authority, "@") {
		return "", inputError("source", msgSourceCredentials, "")
	}
	if !bucketRe.MatchString(authority) || len(authority) < 3 || len(authority) > 63 || strings.Contains(authority, "..") {
		return "", inputError("source", msgSourceBucketForm, "")
	}
	if strings.ContainsAny(source, "?#") {
		return "", inputError("source", msgSourceQuery, "")
	}
	if strings.ContainsAny(key, "\\*") {
		return "", inputError("source", msgSourceChars, "")
	}
	if strings.HasPrefix(key, "/") {
		return "", inputError("source", msgSourceEmptyPart, "")
	}
	if key != "" {
		trimmed := key
		if mode == ModeSync && strings.HasSuffix(trimmed, "/") {
			trimmed = strings.TrimSuffix(trimmed, "/")
		}
		if trimmed == "" && mode == ModeTar {
			return "", inputError("source", msgSourceTarSingle, "")
		}
		if trimmed != "" {
			for _, part := range strings.Split(trimmed, "/") {
				if part == "" || part == "." || part == ".." {
					return "", inputError("source", msgSourceComponent, "")
				}
			}
		}
		key = trimmed
	}
	if mode == ModeSync {
		if strings.HasSuffix(key, ".tar.gz") {
			return "", inputError("source", msgSourceSyncTar, "")
		}
	} else {
		if !strings.HasSuffix(key, ".tar.gz") {
			return "", inputError("source", msgSourceTarNeeded, "")
		}
		if base := key[strings.LastIndex(key, "/")+1:]; base == ".tar.gz" {
			return "", inputError("source", msgSourceTarFile, "")
		}
	}
	normalized := "s3://" + authority
	if key != "" {
		normalized += "/" + key
	}
	return normalized, nil
}

func normalizeProfile(raw string) (string, error) {
	profile := strings.TrimSpace(raw)
	if profile == "" {
		return "", nil
	}
	if hasControl(profile) || strings.IndexFunc(profile, unicode.IsSpace) >= 0 || !profileRe.MatchString(profile) {
		return "", inputError("aws-profile", msgProfileInvalid, "")
	}
	return profile, nil
}

func hasControl(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// inputError builds one rejected input in the language the run started in.
func inputError(field string, id i18n.MsgID, detail string) *generators.InputError {
	return &generators.InputError{Field: field, Message: text(id), Detail: detail}
}
