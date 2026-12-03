// Package target resolves the stack target strictly from a project folder.
// It never searches parent folders, and it never writes or modifies Compose
// files. Explicit inputs follow Compose's own relative-path convention: they
// are resolved against the process working directory.
package target

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/environments"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Resolver implements core.Resolver.
type Resolver struct {
	// catalog is the language the process resolved. The resolver runs before an
	// Invocation exists, so it cannot read the catalog from there; app wiring
	// calls SetCatalog once. A nil catalog (a directly constructed resolver in a
	// test) resolves in Korean.
	catalog *i18n.Catalog
}

func New() *Resolver { return &Resolver{} }

// SetCatalog supplies the catalog the resolver renders its diagnostics in.
func (r *Resolver) SetCatalog(c *i18n.Catalog) { r.catalog = c }

// text resolves one target message. It is the only catalog lookup in this
// package, so every diagnostic follows the same rule.
func (r *Resolver) text(id i18n.MsgID, args ...any) string {
	return i18n.Msg(id, args...).String(i18n.OrKorean(r.catalog))
}

// defaultBaseFiles is Compose's documented preference order. Compose warns and
// uses the first match when several exist; dcraft does the same and surfaces a
// warning diagnostic instead of failing.
var defaultBaseFiles = []string{
	"compose.yaml",
	"compose.yml",
	"docker-compose.yml",
	"docker-compose.yaml",
}

// Environments implements core.EnvironmentSource. It lists aliases only; it
// does not validate every referenced file, so one unfinished alias does not
// hide the others in the TUI selection screen.
func (r *Resolver) Environments(ctx context.Context, req core.TargetRequest, cwd string) ([]core.Environment, []core.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if cwd == "" {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			return nil, nil, core.FailCause(err, core.Diagnostic{
				Category:    core.CategoryTargetInvalid,
				Severity:    core.SeverityError,
				Message:     r.text(msgWorkingDirUnknown),
				NextActions: []string{r.text(msgWorkingDirAction)},
			})
		}
	}
	projectDir, err := resolveProjectDir(req.Path, cwd, r.catalog)
	if err != nil {
		return nil, nil, err
	}
	catalog, err := environments.Load(projectDir, r.catalog)
	if err != nil {
		return nil, nil, err
	}
	return catalog.Environments, nil, nil
}

// ActiveEnvironment implements core.EnvironmentSetter. It reads the alias the
// project recorded as active. A stored value that no registered alias matches is
// reported as Invalid instead of an error: the caller shows it and lets the
// reader choose again, and the file is left untouched.
func (r *Resolver) ActiveEnvironment(ctx context.Context, req core.TargetRequest, cwd string) (core.EnvironmentActive, error) {
	if err := ctx.Err(); err != nil {
		return core.EnvironmentActive{}, err
	}
	projectDir, err := r.projectDir(req, cwd)
	if err != nil {
		return core.EnvironmentActive{}, err
	}
	catalog, err := environments.Load(projectDir, r.catalog)
	if err != nil {
		return core.EnvironmentActive{}, err
	}
	return catalog.Active, nil
}

// SetActiveEnvironment implements core.EnvironmentSetter. An empty name clears
// the record. The write goes through the same project-config lock and atomic
// replacement as every other dcraft edit of .dcraft.yaml.
func (r *Resolver) SetActiveEnvironment(ctx context.Context, req core.TargetRequest, cwd, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	projectDir, err := r.projectDir(req, cwd)
	if err != nil {
		return err
	}
	return environments.SetActive(projectDir, name, r.catalog)
}

// projectDir resolves the project folder the way every target does, so the
// environment read and write use the same folder the run will.
func (r *Resolver) projectDir(req core.TargetRequest, cwd string) (string, error) {
	if cwd == "" {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			return "", core.FailCause(err, core.Diagnostic{
				Category:    core.CategoryTargetInvalid,
				Severity:    core.SeverityError,
				Message:     r.text(msgWorkingDirUnknown),
				NextActions: []string{r.text(msgWorkingDirAction)},
			})
		}
	}
	return resolveProjectDir(req.Path, cwd, r.catalog)
}

// Resolve implements core.Resolver.
func (r *Resolver) Resolve(ctx context.Context, req core.TargetRequest, cwd string) (core.Target, []core.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return core.Target{}, nil, err
	}
	if cwd == "" {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			return core.Target{}, nil, core.FailCause(err, core.Diagnostic{
				Category:    core.CategoryTargetInvalid,
				Severity:    core.SeverityError,
				Message:     r.text(msgWorkingDirUnknown),
				NextActions: []string{r.text(msgWorkingDirAction)},
			})
		}
	}

	projectDir, err := resolveProjectDir(req.Path, cwd, r.catalog)
	if err != nil {
		return core.Target{ProjectDir: projectDir, Environment: req.Environment}, nil, err
	}

	tgt := core.Target{
		ProjectDir:  projectDir,
		Files:       []string{},
		EnvFiles:    []string{},
		Profiles:    append([]string{}, req.Profiles...),
		ProjectName: req.ProjectName,
		Environment: req.Environment,
	}

	// A target-optional feature does not operate on a Compose project, so the
	// project's environment catalog is irrelevant to it. Requiring an alias
	// (or failing on a broken catalog) here would make `install-compose` and
	// similar features unusable in a project that uses aliases. Use plain
	// folder/Compose defaults instead.
	if req.AllowMissingConfiguration {
		tgt.Environment = ""
		// An explicit alias plus explicit Compose inputs is two competing
		// answers for a feature that cannot consume either alias expansion or
		// a second merge language. Reject it instead of silently dropping the
		// alias and letting an alias-management command create an ambiguous
		// alias from the other flags.
		if req.Environment != "" && (len(req.Files) > 0 || len(req.EnvFiles) > 0 || len(req.Profiles) > 0) {
			return tgt, nil, r.environmentInputConflict()
		}
		return r.resolvePlain(req, tgt, cwd)
	}

	catalog, err := environments.Load(projectDir, r.catalog)
	if err != nil {
		return tgt, nil, err
	}

	var warnings []core.Diagnostic
	if len(catalog.Environments) > 0 {
		if req.Environment == "" {
			return tgt, nil, r.environmentRequired(catalog.Names())
		}
		if len(req.Files) > 0 || len(req.EnvFiles) > 0 || len(req.Profiles) > 0 {
			return tgt, nil, r.environmentInputConflict()
		}
		env, err := catalog.Expand(req.Environment, r.catalog)
		if err != nil {
			return tgt, nil, err
		}
		tgt.Environment = env.Name
		tgt.Files = env.Files
		tgt.EnvFiles = env.EnvFiles
		tgt.Profiles = env.Profiles
		if len(tgt.Files) == 0 {
			files, discoveredWarnings, err := r.discoverIn(projectDir, req.AllowMissingConfiguration)
			if err != nil {
				return tgt, nil, err
			}
			tgt.Files = files
			warnings = append(warnings, discoveredWarnings...)
		}
		if len(tgt.EnvFiles) == 0 && len(tgt.Files) > 0 {
			candidate := filepath.Join(filepath.Dir(tgt.Files[0]), ".env")
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				tgt.DefaultEnvFile = candidate
			}
		}
		warnings = append(warnings, r.environmentWarnings(catalog, env, tgt, req.ProjectName)...)
		warnings = append(warnings, r.environmentLimitsDiagnostic())
		return tgt, warnings, nil
	}

	if req.Environment != "" {
		return tgt, nil, r.environmentUnknownWithoutAliases(req.Environment)
	}

	return r.resolvePlain(req, tgt, cwd)
}

// resolvePlain applies standard Compose discovery and explicit inputs without
// consulting the environment catalog. It is the no-alias path and the whole
// path for target-optional features.
func (r *Resolver) resolvePlain(req core.TargetRequest, tgt core.Target, cwd string) (core.Target, []core.Diagnostic, error) {
	var warnings []core.Diagnostic
	if len(req.Files) > 0 {
		files, err := r.resolveExplicitFiles(req.Files, cwd, core.CategoryTargetInvalid, msgComposeFileMissing, msgComposeFileAction)
		if err != nil {
			return tgt, warnings, err
		}
		tgt.Files = files
	} else {
		files, discoveredWarnings, err := r.discoverIn(tgt.ProjectDir, req.AllowMissingConfiguration)
		if err != nil {
			return tgt, warnings, err
		}
		tgt.Files = files
		warnings = append(warnings, discoveredWarnings...)
	}

	if len(req.EnvFiles) > 0 {
		envFiles, err := r.resolveExplicitFiles(req.EnvFiles, cwd, core.CategoryTargetInvalid, msgEnvFileMissing, msgEnvFileAction)
		if err != nil {
			return tgt, warnings, err
		}
		tgt.EnvFiles = envFiles
	} else if len(tgt.Files) > 0 {
		// Compose loads .env from the first Compose file's directory when no
		// explicit --env-file is given. Report it so users see the real input.
		candidate := filepath.Join(filepath.Dir(tgt.Files[0]), ".env")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			tgt.DefaultEnvFile = candidate
		}
	}

	return tgt, warnings, nil
}

func resolveProjectDir(path, cwd string, cat *i18n.Catalog) (string, error) {
	dir := path
	if dir == "" {
		dir = cwd
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(cwd, dir)
	}
	dir = filepath.Clean(dir)

	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return dir, core.FailCause(err, core.Diagnostic{
				Category:    core.CategoryTargetInvalid,
				Severity:    core.SeverityError,
				Message:     i18n.Msg(msgTargetMissing).String(i18n.OrKorean(cat)),
				Detail:      dir,
				NextActions: []string{i18n.Msg(msgTargetMissingAction).String(i18n.OrKorean(cat))},
			})
		}
		return dir, core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryTargetInvalid,
			Severity:    core.SeverityError,
			Message:     i18n.Msg(msgTargetUnreadable).String(i18n.OrKorean(cat)),
			Detail:      err.Error(),
			NextActions: []string{i18n.Msg(msgTargetUnreadableAction).String(i18n.OrKorean(cat))},
		})
	}
	if !info.IsDir() {
		return dir, core.Fail(core.Diagnostic{
			Category:    core.CategoryTargetInvalid,
			Severity:    core.SeverityError,
			Message:     i18n.Msg(msgTargetNotDirectory).String(i18n.OrKorean(cat)),
			Detail:      dir,
			NextActions: []string{i18n.Msg(msgTargetNotDirectoryAction).String(i18n.OrKorean(cat))},
		})
	}
	return dir, nil
}

func (r *Resolver) resolveExplicitFiles(paths []string, cwd string, category core.Category, missingMsg, action i18n.MsgID) ([]string, error) {
	cat := i18n.OrKorean(r.catalog)
	actions := []string{i18n.Msg(action).String(cat)}
	resolved := make([]string, 0, len(paths))
	for _, raw := range paths {
		p := raw
		if !filepath.IsAbs(p) {
			p = filepath.Join(cwd, p)
		}
		p = filepath.Clean(p)
		info, err := os.Stat(p)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, core.FailCause(err, core.Diagnostic{
					Category:    category,
					Severity:    core.SeverityError,
					Message:     i18n.Msg(missingMsg).String(cat),
					Detail:      fmt.Sprintf("%s (%s)", raw, p),
					NextActions: append([]string{}, actions...),
				})
			}
			return nil, core.FailCause(err, core.Diagnostic{
				Category:    category,
				Severity:    core.SeverityError,
				Message:     i18n.Msg(msgExplicitUnreadable).String(cat),
				Detail:      err.Error(),
				NextActions: append([]string{}, actions...),
			})
		}
		if info.IsDir() {
			return nil, core.Fail(core.Diagnostic{
				Category:    category,
				Severity:    core.SeverityError,
				Message:     i18n.Msg(msgExplicitNotFile).String(cat),
				Detail:      p,
				NextActions: append([]string{}, actions...),
			})
		}
		resolved = append(resolved, p)
	}
	return resolved, nil
}

// discoverIn looks only inside dir. It returns the base file plus the matching
// override, in Compose order. When allowMissing is set (a feature that does not
// operate on a Compose project), a folder without Compose files is a valid
// empty selection instead of a no_configuration failure.
func (r *Resolver) discoverIn(dir string, allowMissing bool) ([]string, []core.Diagnostic, error) {
	cat := i18n.OrKorean(r.catalog)
	var present []string
	for _, name := range defaultBaseFiles {
		p := filepath.Join(dir, name)
		info, err := os.Stat(p)
		if err == nil && !info.IsDir() {
			present = append(present, p)
		}
	}
	if len(present) == 0 {
		if allowMissing {
			return []string{}, nil, nil
		}
		return nil, nil, core.Fail(core.Diagnostic{
			Category: core.CategoryNoConfiguration,
			Severity: core.SeverityError,
			Message:  i18n.Msg(msgNoConfiguration).String(cat),
			Detail:   dir,
			NextActions: []string{
				i18n.Msg(msgNoConfigurationActionOne).String(cat),
				i18n.Msg(msgNoConfigurationActionTwo).String(cat),
				i18n.Msg(msgNoConfigurationActionThree).String(cat),
			},
		})
	}

	base := present[0]
	files := []string{base}
	ext := filepath.Ext(base)
	override := filepath.Join(dir, strings.TrimSuffix(filepath.Base(base), ext)+".override"+ext)
	if info, err := os.Stat(override); err == nil && !info.IsDir() {
		files = append(files, override)
	}

	var warnings []core.Diagnostic
	if len(present) > 1 {
		warnings = append(warnings, core.Diagnostic{
			Category: core.CategoryMultipleConfigFiles,
			Severity: core.SeverityWarning,
			Message:  i18n.Msg(msgMultipleConfigFiles).String(cat),
			Detail:   "using " + base + "; also found " + strings.Join(present[1:], ", "),
			NextActions: []string{
				i18n.Msg(msgMultipleConfigFilesAction).String(cat),
			},
		})
	}
	return files, warnings, nil
}
