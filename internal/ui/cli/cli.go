// Package cli assembles Cobra commands from the feature registry. It contains
// no feature-specific branches: every command, flag, approval and presenter
// comes from the registered descriptors.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/locale"
	"github.com/rootmyself/dcraft/internal/ui/view"
)

// HomeFunc opens the interactive TUI for the parsed target request.
type HomeFunc func(ctx context.Context, target core.TargetRequest) error

// Options are the shared CLI dependencies.
type Options struct {
	Engine   *core.Engine
	Registry *core.Registry
	// Catalog is the one mutable catalog the process resolved. It resolves the
	// help text built here, so the language choice shows in `--help` too. Nil
	// means a Korean catalog, which keeps a directly assembled CLI working.
	Catalog *i18n.Catalog
	// EnglishReady reports whether --lang en may be accepted. False is the
	// release state; a test passes true instead of mutating i18n.EnglishReady.
	EnglishReady bool
	Interactive  bool
	Stdout       io.Writer
	Stderr       io.Writer
	Home         HomeFunc
}

// ExitError carries a stable process exit status without an extra message.
type ExitError struct {
	Code int
}

func (e *ExitError) Error() string { return fmt.Sprintf("exit %d", e.Code) }

type targetFlags struct {
	json        bool
	path        string
	files       []string
	envFiles    []string
	profiles    []string
	projectName string
	environment string
	approvals   []string
	lang        string
}

// New builds the root command and every registered feature command.
func New(opts Options) *cobra.Command {
	if opts.Stdout == nil {
		opts.Stdout = io.Discard
	}
	if opts.Stderr == nil {
		opts.Stderr = io.Discard
	}
	if opts.Catalog == nil {
		opts.Catalog = i18n.MustNew()
	}
	tf := &targetFlags{}
	cat := opts.Catalog
	helpTemplate := helpTemplate(cat)

	root := &cobra.Command{
		Use:           "dcraft",
		Short:         cat.Text(msgRootShort),
		Long:          cat.Text(msgRootLong),
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.NoArgs,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Cobra owns the flag's value and help; the same rule the process
			// entry pre-scan applies is repeated here so a library caller gets
			// the same exit status.
			if !cmd.Flags().Changed("lang") {
				return nil
			}
			if _, err := locale.ParseFlag(tf.lang, opts.EnglishReady); err != nil {
				fmt.Fprint(opts.Stderr, LanguageFlagLine(cat, tf.lang, err))
				return &ExitError{Code: 2}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHome(cmd, opts, tf)
		},
	}
	root.SetOut(opts.Stdout)
	root.SetErr(opts.Stderr)
	root.SetHelpTemplate(helpTemplate)
	root.SetUsageTemplate(helpTemplate)
	root.CompletionOptions.DisableDefaultCmd = true
	root.InitDefaultHelpFlag()
	if f := root.Flags().Lookup("help"); f != nil {
		f.Usage = cat.Text(msgFlagHelp)
	}

	pf := root.PersistentFlags()
	pf.BoolVar(&tf.json, "json", false, cat.Text(msgFlagJSON))
	pf.StringVar(&tf.path, "path", "", cat.Text(msgFlagPath))
	pf.StringArrayVarP(&tf.files, "file", "f", nil, cat.Text(msgFlagFile))
	pf.StringArrayVar(&tf.envFiles, "env-file", nil, cat.Text(msgFlagEnvFile))
	pf.StringArrayVar(&tf.profiles, "profile", nil, cat.Text(msgFlagProfile))
	pf.StringVarP(&tf.projectName, "project-name", "p", "", cat.Text(msgFlagProjectName))
	pf.StringVar(&tf.environment, "env", "", cat.Text(msgFlagEnvironment))
	pf.StringArrayVar(&tf.approvals, "approve", nil, cat.Text(msgFlagApprove))
	pf.StringVar(&tf.lang, "lang", "", cat.Text(msgFlagLang))

	if opts.Registry != nil {
		for _, feature := range opts.Registry.All() {
			root.AddCommand(newFeatureCommand(opts, tf, feature, helpTemplate))
		}
	}

	help := &cobra.Command{
		Use:   "help [" + cat.Text(msgHelpUseArg) + "]",
		Short: cat.Text(msgHelpShort),
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target := root
			if len(args) > 0 {
				found, _, err := root.Find(args)
				if err != nil || found == nil {
					fmt.Fprint(opts.Stderr, cat.Text(msgUnknownCommand, strings.Join(args, " ")))
					return &ExitError{Code: 2}
				}
				target = found
			}
			return target.Help()
		},
	}
	root.SetHelpCommand(help)

	return root
}

func newFeatureCommand(opts Options, tf *targetFlags, feature core.Feature, helpTemplate string) *cobra.Command {
	d := feature.Descriptor()
	cat := opts.Catalog
	use := d.Name
	argsFn := cobra.NoArgs
	if d.AcceptsArgs {
		use += " [args...]"
		argsFn = cobra.ArbitraryArgs
	}
	cmd := &cobra.Command{
		Use:           use,
		Short:         d.Summary.String(cat),
		Long:          d.Usage.String(cat),
		Args:          argsFn,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	cmd.SetOut(opts.Stdout)
	cmd.SetErr(opts.Stderr)
	cmd.SetHelpTemplate(helpTemplate)
	cmd.SetUsageTemplate(helpTemplate)
	if d.AcceptsArgs {
		// Features that take positional arguments (for example exec) must not
		// treat the user's command as dcraft flags. Options come before args.
		cmd.Flags().SetInterspersed(false)
	}
	cmd.InitDefaultHelpFlag()
	if f := cmd.Flags().Lookup("help"); f != nil {
		f.Usage = cat.Text(msgFlagHelp)
	}

	for _, fl := range d.Flags {
		switch fl.Kind {
		case core.FlagBool:
			def, _ := strconv.ParseBool(fl.Default)
			cmd.Flags().BoolP(fl.Name, fl.Shorthand, def, fl.Usage.String(cat))
		case core.FlagList:
			cmd.Flags().StringArrayP(fl.Name, fl.Shorthand, nil, fl.Usage.String(cat))
		default:
			cmd.Flags().StringP(fl.Name, fl.Shorthand, fl.Default, fl.Usage.String(cat))
		}
	}
	if d.SupportsServices {
		cmd.Flags().StringArrayP("service", "s", nil, cat.Text(msgFlagService))
	}

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		approvals, err := parseApprovals(tf.approvals, cat)
		if err != nil {
			fmt.Fprint(opts.Stderr, cat.Text(msgUsageError, err))
			return &ExitError{Code: 2}
		}
		options := map[string]string{}
		optionLists := map[string][]string{}
		for _, fl := range d.Flags {
			switch fl.Kind {
			case core.FlagBool:
				v, _ := cmd.Flags().GetBool(fl.Name)
				options[fl.Name] = strconv.FormatBool(v)
			case core.FlagList:
				v, _ := cmd.Flags().GetStringArray(fl.Name)
				optionLists[fl.Name] = v
			default:
				v, _ := cmd.Flags().GetString(fl.Name)
				options[fl.Name] = v
			}
		}
		var services []string
		if d.SupportsServices {
			services, _ = cmd.Flags().GetStringArray("service")
		}
		if tf.json {
			if live, ok := feature.(core.LiveFeature); ok && live.LiveMode() == core.LiveStream {
				fmt.Fprint(opts.Stderr, cat.Text(msgJSONLiveUnsupported))
				return &ExitError{Code: 2}
			}
		}
		req := core.Request{
			Feature:     d.Name,
			Target:      tf.targetRequest(),
			Services:    services,
			Args:        append([]string{}, args...),
			Options:     options,
			OptionLists: optionLists,
			Approvals:   approvals,
			Interactive: opts.Interactive && !tf.json,
			IO: core.IO{
				Stdin:  cmd.InOrStdin(),
				Stdout: opts.Stdout,
				Stderr: opts.Stderr,
				TTY:    opts.Interactive && !tf.json,
			},
			JSON: tf.json,
		}
		if opts.Engine == nil {
			fmt.Fprint(opts.Stderr, cat.Text(msgEngineUnready))
			return &ExitError{Code: 1}
		}
		if !tf.json {
			_, isPlanner := feature.(core.Planner)
			if isPlanner || d.Hooks != core.HookNone {
				// Always show the read-only plan before the approval check, so
				// an unapproved run still tells the user the target and effect
				// it is refusing to perform. JSON keeps stdout pure and makes
				// no separate plan call. The engine still enforces every
				// independent approval; an ordinary update needs none.
				plan := opts.Engine.Plan(cmd.Context(), req, nil)
				if plan.Failed() {
					res := plan.Result()
					if err := renderResult(opts.Stdout, opts.Stderr, feature, res, false, opts.Catalog); err != nil {
						return &ExitError{Code: 1}
					}
					return &ExitError{Code: res.ExitCode()}
				}
				if text := strings.TrimSpace(plan.Text); text != "" {
					fmt.Fprintln(opts.Stderr, text)
					fmt.Fprintln(opts.Stderr)
				}
				// Bind the run to the exact target/files the user just saw.
				req.PlanFingerprint = plan.Fingerprint
				if core.HasApproval(approvals, core.ApprovalScriptTrust) {
					// Bind the explicit trust to the identities the user just
					// saw. A content change before Run invalidates it.
					req.ApprovedHooks = append([]core.HookEntry{}, plan.Hooks...)
				}
			}
		}
		res := opts.Engine.Run(cmd.Context(), req, nil)
		if err := renderResult(opts.Stdout, opts.Stderr, feature, res, tf.json, opts.Catalog); err != nil {
			return &ExitError{Code: 1}
		}
		if code := res.ExitCode(); code != 0 {
			return &ExitError{Code: code}
		}
		return nil
	}
	return cmd
}

func runHome(cmd *cobra.Command, opts Options, tf *targetFlags) error {
	if tf.json {
		fmt.Fprint(opts.Stderr, opts.Catalog.Text(msgJSONNeedsCommand))
		return &ExitError{Code: 2}
	}
	if !opts.Interactive {
		printNonInteractiveUsage(opts.Stderr, opts.Registry, opts.Catalog)
		return &ExitError{Code: 2}
	}
	if opts.Home == nil {
		printNonInteractiveUsage(opts.Stderr, opts.Registry, opts.Catalog)
		return &ExitError{Code: 2}
	}
	if err := opts.Home(cmd.Context(), tf.targetRequest()); err != nil {
		var ee *ExitError
		if errors.As(err, &ee) {
			return ee
		}
		fmt.Fprint(opts.Stderr, opts.Catalog.Text(msgErrorLine, err))
		return &ExitError{Code: 1}
	}
	return nil
}

// LanguageFlagError words one rejected --lang value. It is exported because the
// process entry pre-scans the flag before the command tree exists.
func LanguageFlagError(c *i18n.Catalog, value string, err error) string {
	if errors.Is(err, locale.ErrNotReady) {
		return c.Text(msgLangNotReady)
	}
	return c.Text(msgLangInvalid, value)
}

// LanguageFlagLine words one rejected --lang value as the full error line the
// process entry prints before the command tree exists.
func LanguageFlagLine(c *i18n.Catalog, value string, err error) string {
	return c.Text(msgErrorLine, LanguageFlagError(c, value, err))
}

// LanguageMissingText words a --lang flag that was given no value. The process
// entry pre-scans that shape before Cobra can own it.
func LanguageMissingText(c *i18n.Catalog) string {
	return c.Text(msgLangMissing)
}

// UsageError words one usage failure with the help hint the CLI always prints.
func UsageError(c *i18n.Catalog, err error) string {
	return c.Text(msgUsageError, err)
}

// InitError words a failure to build the application graph.
func InitError(c *i18n.Catalog, err error) string {
	return c.Text(msgInitError, err)
}

func printNonInteractiveUsage(w io.Writer, registry *core.Registry, cat *i18n.Catalog) {
	fmt.Fprint(w, cat.Text(msgNonInteractive))
	if registry == nil {
		fmt.Fprint(w, cat.Text(msgHelpHint))
		return
	}
	features := registry.All()
	if len(features) > 0 {
		width := 0
		for _, f := range features {
			if n := len(f.Descriptor().Name); n > width {
				width = n
			}
		}
		for _, f := range features {
			d := f.Descriptor()
			fmt.Fprintf(w, "  dcraft %-*s  %s\n", width, d.Name, d.Summary.String(cat))
		}
	}
	fmt.Fprint(w, cat.Text(msgNonInteractiveJSON))
	fmt.Fprint(w, cat.Text(msgHelpHint))
}

func (tf *targetFlags) targetRequest() core.TargetRequest {
	return core.TargetRequest{
		Path:        tf.path,
		Files:       append([]string{}, tf.files...),
		EnvFiles:    append([]string{}, tf.envFiles...),
		Profiles:    append([]string{}, tf.profiles...),
		ProjectName: tf.projectName,
		Environment: tf.environment,
	}
}

func parseApprovals(values []string, cat *i18n.Catalog) ([]core.ApprovalKind, error) {
	out := make([]core.ApprovalKind, 0, len(values))
	for _, raw := range values {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		var kind core.ApprovalKind
		switch v {
		case "install":
			kind = core.ApprovalInstall
		case "script_trust":
			kind = core.ApprovalScriptTrust
		case "previous_version":
			kind = core.ApprovalPreviousGood
		case "data_restore":
			kind = core.ApprovalDataRestore
		case "file_overwrite":
			kind = core.ApprovalFileOverwrite
		case "tool_upgrade":
			kind = core.ApprovalToolUpgrade
		default:
			return nil, errors.New(cat.Text(msgUnknownApproval, v))
		}
		out = append(out, kind)
	}
	return out, nil
}

func renderResult(stdout, stderr io.Writer, feature core.Feature, res core.Result, jsonMode bool, cat *i18n.Catalog) error {
	if jsonMode {
		// Marshal before writing so a feature payload that cannot be encoded
		// never leaves partial JSON on stdout.
		data, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			fmt.Fprint(stderr, cat.Text(msgJSONEncodeError, err))
			return err
		}
		data = append(data, '\n')
		if _, err := stdout.Write(data); err != nil {
			fmt.Fprint(stderr, cat.Text(msgWriteError, err))
			return err
		}
		return nil
	}
	if res.Outcome == core.OutcomeSuccess {
		if presenter, ok := feature.(core.Presenter); ok {
			fmt.Fprintln(stdout, presenter.Present(res, 0))
		} else {
			fmt.Fprintln(stdout, view.SuccessFallback(res, cat))
		}
		if warnings := view.Warnings(res.Diagnostics); len(warnings) > 0 {
			fmt.Fprintln(stderr)
			fmt.Fprintln(stderr, view.Diagnostics(warnings, cat))
		}
		return nil
	}
	fmt.Fprintln(stderr, view.Failure(res, cat))
	return nil
}
