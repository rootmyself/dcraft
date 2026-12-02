package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/term"

	"github.com/rootmyself/dcraft/internal/app"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/locale"
	"github.com/rootmyself/dcraft/internal/ui/cli"
	"github.com/rootmyself/dcraft/internal/ui/tui"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) int {
	if versionRequested(args) {
		printVersion(stdout)
		return 0
	}

	// English readiness is read once here, at the release seam, and threaded
	// through the graph. Nothing else reads the package variable.
	englishReady := i18n.EnglishReady
	// The process entry has no application graph yet, and a language failure
	// must still be readable. The Korean catalog is the release fallback; the
	// application swaps in the resolved one once it exists.
	earlyCatalog := i18n.MustNew()

	// --lang decides which language the command tree is built in, and Cobra
	// fixes the help text when the tree is built. The flag is therefore read
	// before app.New and cli.New, stopping at the `--` terminator so a child
	// command's own --lang is left alone (decision D7).
	langFlag, langSet, err := prescanLanguage(args)
	if err != nil {
		if errors.Is(err, errLangMissingValue) {
			err = errors.New(cli.LanguageMissingText(earlyCatalog))
		}
		fmt.Fprint(stderr, cli.UsageError(earlyCatalog, err))
		return 2
	}
	// An explicit --lang is validated even when its value is empty: the flag
	// names a language, and an empty one is not in the accepted set.
	if langSet {
		request, err := locale.ParseFlag(langFlag, englishReady)
		if err != nil {
			fmt.Fprint(stderr, cli.LanguageFlagLine(earlyCatalog, langFlag, err))
			return 2
		}
		langFlag = string(request)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	interactive := isInteractive(stdin, stdout)
	application, err := app.New(app.Options{
		Getenv:       getenv,
		LocaleFlag:   i18n.Locale(langFlag),
		EnglishReady: &englishReady,
	})
	if err != nil {
		fmt.Fprint(stderr, cli.InitError(earlyCatalog, err))
		return 1
	}

	// One line per unusable setting, in the language that won, then the command
	// runs normally: a settings file must never block it.
	for _, warning := range application.Warnings {
		fmt.Fprintln(stderr, warning)
	}

	root := cli.New(cli.Options{
		Engine:       application.Engine,
		Registry:     application.Registry,
		Catalog:      application.Catalog,
		EnglishReady: englishReady,
		Interactive:  interactive,
		Stdout:       stdout,
		Stderr:       stderr,
		Home: func(ctx context.Context, target core.TargetRequest) error {
			return tui.Run(ctx, tui.Options{
				Engine:   application.Engine,
				Registry: application.Registry,
				Target:   target,
				Catalog:  application.Catalog,
			})
		},
	})
	root.SetArgs(args)
	if err := root.ExecuteContext(ctx); err != nil {
		var exitErr *cli.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.Code
		}
		fmt.Fprint(stderr, cli.UsageError(application.Catalog, err))
		return 2
	}
	return 0
}

// errLangMissingValue marks a --lang flag with no value. The message is
// resolved from the catalog at the call site, so the entry holds no copy.
var errLangMissingValue = errors.New("language flag needs a value")

// prescanLanguage extracts the last --lang value before the `--` terminator. It
// answers both `--lang v` and `--lang=v`, the same two shapes pflag accepts, so
// the resolver and Cobra cannot disagree (decision D7). set reports that the
// flag was present, which an empty value still counts as; a flag without any
// value at all is a usage error.
func prescanLanguage(args []string) (value string, set bool, err error) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		switch {
		case arg == "--lang":
			if i+1 >= len(args) {
				return "", false, errLangMissingValue
			}
			i++
			value, set = args[i], true
		case strings.HasPrefix(arg, "--lang="):
			value, set = strings.TrimPrefix(arg, "--lang="), true
		}
	}
	return value, set, nil
}

func isInteractive(stdin io.Reader, stdout io.Writer) bool {
	in, ok := stdin.(*os.File)
	if !ok {
		return false
	}
	out, ok := stdout.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(in.Fd())) && term.IsTerminal(int(out.Fd()))
}
