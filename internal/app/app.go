// Package app wires the object graph once for both interfaces: command runner,
// state, Compose adapter, feature registry, engine and autocomplete.
package app

import (
	"os"
	"strings"

	"github.com/rootmyself/dcraft/internal/artifacts"
	"github.com/rootmyself/dcraft/internal/backup"
	"github.com/rootmyself/dcraft/internal/compose"
	"github.com/rootmyself/dcraft/internal/composeinstall"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/deps"
	"github.com/rootmyself/dcraft/internal/execx"
	"github.com/rootmyself/dcraft/internal/features/all"
	"github.com/rootmyself/dcraft/internal/generators"
	"github.com/rootmyself/dcraft/internal/hooks"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/identity"
	"github.com/rootmyself/dcraft/internal/initconfig"
	"github.com/rootmyself/dcraft/internal/lifecycle"
	"github.com/rootmyself/dcraft/internal/locale"
	"github.com/rootmyself/dcraft/internal/restore"
	"github.com/rootmyself/dcraft/internal/rollback"
	"github.com/rootmyself/dcraft/internal/secretref"
	"github.com/rootmyself/dcraft/internal/state"
	"github.com/rootmyself/dcraft/internal/target"
	"github.com/rootmyself/dcraft/internal/update"
	"github.com/rootmyself/dcraft/internal/userconfig"
)

// EnvLanguage is the ambient language variable. It ranks below --lang and above
// the stored preference (docs/i18n.md §5.1).
const EnvLanguage = "DCRAFT_LANG"

// Options are the process-level dependencies. Tests substitute runners,
// environment lookups, clocks and directories.
type Options struct {
	Getenv     func(string) string
	Getwd      func() (string, error)
	Runner     execx.Runner
	Clock      core.Clock
	Downloader artifacts.Downloader
	Installer  artifacts.Installer
	// LocaleFlag is the validated --lang request the process entry parsed
	// (auto, ko or en), empty when the flag was absent. The app resolves it
	// against DCRAFT_LANG, config.yaml and the system locale.
	LocaleFlag i18n.Locale
	// Locale overrides the effective language, for a test that needs English
	// before i18n.EnglishReady flips. Nil resolves from the environment.
	Locale *i18n.Locale
	// EnglishReady overrides i18n.EnglishReady for a test. Nil means the package
	// default; the entry reads that once and threads it, so nothing reads the
	// variable late.
	EnglishReady *bool
}

// App is the built object graph.
type App struct {
	Options  Options
	Registry *core.Registry
	Engine   *core.Engine
	Deps     *deps.Deps
	// Catalog is the one mutable catalog the process resolved. The engine, the
	// CLI and the TUI all receive this instance, so a language switch is
	// visible everywhere.
	Catalog *i18n.Catalog
	// Warnings are one-line, already-resolved notices about the user settings
	// and the ambient language value. The entry prints each once and continues.
	Warnings []string
}

// New builds the application. State is created lazily on first history write;
// no Docker command runs here.
func New(opts Options) (*App, error) {
	if opts.Getenv == nil {
		opts.Getenv = os.Getenv
	}
	if opts.Getwd == nil {
		opts.Getwd = os.Getwd
	}
	if opts.Runner == nil {
		opts.Runner = execx.NewOSRunner()
	}
	if opts.Clock == nil {
		opts.Clock = core.SystemClock{}
	}
	if opts.Downloader == nil {
		opts.Downloader = artifacts.HTTPDownloader{}
	}
	if opts.Installer == nil {
		opts.Installer = artifacts.OSInstaller{}
	}

	englishReady := i18n.EnglishReady
	if opts.EnglishReady != nil {
		englishReady = *opts.EnglishReady
	}

	stateRoot, err := state.Root(opts.Getenv)
	if err != nil {
		return nil, err
	}

	catalog, warnings, resolveLanguage, languageStore, err := buildLanguage(opts, stateRoot, englishReady)
	if err != nil {
		return nil, err
	}

	store := state.New(stateRoot)
	secretRuntime := secretref.NewRuntimeWithRunner(store, opts.Getenv, opts.Runner)
	secretref.SetCatalog(catalog)
	hookService := hooks.New(store, opts.Getenv)
	hookService.SetCatalog(catalog)
	// The domain packages that outlive a single feature call read the same
	// catalog. It is written once here, before any goroutine starts, so a
	// finished result keeps the language the process resolved.
	backup.SetCatalog(catalog)
	compose.SetCatalog(catalog)
	composeinstall.SetCatalog(catalog)
	initconfig.SetCatalog(catalog)
	generators.SetCatalog(catalog)
	restore.SetCatalog(catalog)
	rollback.SetCatalog(catalog)
	update.SetCatalog(catalog)
	composeAdapter := compose.New(opts.Runner, opts.Getenv)
	composeAdapter.SetSecretRuntime(secretRuntime)
	controller := lifecycle.New(composeAdapter, composeAdapter, composeAdapter, store, opts.Clock)
	identityReader := identity.New(composeAdapter, store)
	d := &deps.Deps{
		Runner:     opts.Runner,
		Getenv:     opts.Getenv,
		Clock:      opts.Clock,
		State:      store,
		Compose:    composeAdapter,
		Lifecycle:  controller,
		Secrets:    secretRuntime,
		Hooks:      hookService,
		Downloader: opts.Downloader,
		Installer:  opts.Installer,
		Data:       composeAdapter,
		Identity:   identityReader,
		Locks:      store,
	}

	registry := core.NewRegistry()
	// The engine exists before the features are registered so the language
	// feature receives the finished engine as its deps seam; the registry is a
	// pointer, so registering afterwards is the normal assembly order.
	targetResolver := target.New()
	targetResolver.SetCatalog(catalog)
	engine := core.NewEngine(registry, targetResolver, composeAdapter, store, opts.Clock)
	engine.Identity = identityReader
	engine.Hooks = hookService
	engine.CWD = opts.Getwd
	engine.Catalog = catalog
	engine.LanguageStore = languageStore
	engine.LanguageResolver = resolveLanguage
	engine.EnglishReady = englishReady

	// The language command reads and writes through the engine, which is the
	// single write path for the preference.
	d.Language = engine

	all.Register(registry, d)

	return &App{
		Options:  opts,
		Registry: registry,
		Engine:   engine,
		Deps:     d,
		Catalog:  catalog,
		Warnings: warnings,
	}, nil
}

// buildLanguage resolves the effective language once, builds the one catalog and
// returns the seam the engine reuses after a --set. Every warning is resolved in
// the language that won.
func buildLanguage(opts Options, stateRoot string, englishReady bool) (*i18n.Catalog, []string, core.LanguageResolver, *userconfig.Store, error) {
	store := userconfig.New(stateRoot)
	cfg, problem := store.Load()

	inputs := locale.Inputs{
		Flag:   opts.LocaleFlag,
		Env:    strings.TrimSpace(opts.Getenv(EnvLanguage)),
		Stored: cfg.Language,
		System: locale.SystemLocale(opts.Getenv),
	}
	resolve := func(stored string) locale.Resolved {
		in := inputs
		in.Stored = stored
		return locale.Resolve(in, englishReady)
	}

	resolved := resolve(inputs.Stored)
	if opts.Locale != nil {
		resolved.Locale = *opts.Locale
	}

	catalog, err := i18n.New()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	catalog.SetLocale(resolved.Locale)

	var warnings []string
	if problem != nil {
		warnings = append(warnings, i18n.Msg(problem.Key, problem.Args...).String(catalog))
	}
	for _, warning := range resolved.Warnings {
		warnings = append(warnings, warning.String(catalog))
	}

	return catalog, warnings, func(stored string) (i18n.Locale, i18n.Source) {
		next := resolve(stored)
		return next.Locale, next.Source
	}, store, nil
}
