// Package deps supplies the shared services a feature registration may use.
// Adding a new shared service is a contract change handled by the integration
// owner; a feature that only needs these services adds files, never edits the
// shared assembly.
package deps

import (
	"github.com/rootmyself/dcraft/internal/artifacts"
	"github.com/rootmyself/dcraft/internal/compose"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/execx"
	"github.com/rootmyself/dcraft/internal/hooks"
	"github.com/rootmyself/dcraft/internal/identity"
	"github.com/rootmyself/dcraft/internal/lifecycle"
	"github.com/rootmyself/dcraft/internal/secretref"
	"github.com/rootmyself/dcraft/internal/state"
)

// Deps is built once by the application and handed to every registration.
type Deps struct {
	Runner  execx.Runner
	Getenv  func(string) string
	Clock   core.Clock
	State   core.StateStore
	Compose *compose.Compose // Lifecycle executes and coordinates the four stack lifecycle commands.
	// It is published by ticket 03 and is the only write-capable stack
	// service in this version.
	Lifecycle *lifecycle.Controller
	// Secrets owns project secret references and runtime materialization. It
	// is published by ticket 09 and shared by the secrets feature and the
	// Compose adapter.
	Secrets *secretref.Runtime
	// Hooks owns explicit host-script registration, the machine-local trust
	// record and execution. It is published by ticket 12 for the engine and
	// the hooks command; generated-script features (#14/#15) consume it.
	Hooks *hooks.Service
	// Downloader and Installer are the narrow external-artifact boundary
	// used by the Compose install feature. Tests replace them with fakes.
	Downloader artifacts.Downloader
	Installer  artifacts.Installer
	// Data is the narrow volume/bind data-plane boundary published by ticket
	// #16. Identity is the read-only effective-name lookup. Locks is the
	// narrow per-stack change lock capability shared by stack-changing
	// features (backup/restore/rollback); no feature type-asserts the
	// concrete store.
	Data     data.Backend
	Identity *identity.Reader
	Locks    state.Locker
	// Language is the narrow language seam the language command uses. The
	// engine implements it, so a feature never reaches into engine state and
	// never writes the preference file itself (docs/i18n.md §6.4).
	Language LanguageService
}

// LanguageService reads and changes the interface language. It is implemented by
// *core.Engine and assigned by the application.
type LanguageService interface {
	// Report returns the language in effect without changing anything.
	Report() core.Language
	// SetLanguage validates the value, stores it and swaps the active catalog.
	SetLanguage(value string) (core.Language, error)
	// EnglishAvailable reports whether English may be offered. The feature
	// builds its option list from this answer; the TUI never reads the
	// readiness gate itself (docs/i18n.md §5.2).
	EnglishAvailable() bool
}
