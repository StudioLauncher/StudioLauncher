// Package cli implements the command line of the launcher: the options,
// the help text, the settings that can be changed with --set, the lists
// printed with --list and the work without window (--headless).
//
// The package does not import the user interface, so it can be tested
// without a graphics stack. The program (cmd/studiolauncher) passes the
// few parts of the user interface it needs, such as translated texts, in
// an Env.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/elevate"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

// Exit codes of the program.
const (
	ExitOK = 0
	// ExitStartup: the data folder cannot be used or the log file cannot
	// be created.
	ExitStartup = 1
	// ExitLocked: another instance uses the same data folder.
	ExitLocked = 2
	// ExitGraphics: no window can be opened (see cmd/studiolauncher).
	ExitGraphics = 3
	// ExitUsage: the command line is invalid.
	ExitUsage = 4
	// ExitFailed: the launch profile could not be prepared or OBS could
	// not be started (--headless, --list).
	ExitFailed = 5
	// ExitOBSError: OBS ended with an exit code other than 0 (--headless
	// --start).
	ExitOBSError = 6
	// ExitInterrupted: the launcher was interrupted (Ctrl+C) before OBS
	// was started, or twice while OBS was running.
	ExitInterrupted = 130
)

// Data locations of --local and --portable.
const (
	LocationLocal    = "local"
	LocationPortable = "portable"
)

// Lists of --list.
const (
	ListProfiles = "profiles"
	ListVersions = "versions"
	ListPlugins  = "plugins"
)

// Options are the parsed command line.
type Options struct {
	DataDir     string
	Location    string // "", LocationLocal or LocationPortable
	Debug       bool
	Quiet       bool
	Help        bool
	Version     bool
	Licenses    bool
	Unregister  bool
	SkipRestore bool
	// RunElevated is the request of the internal helper that runs with
	// administrator rights (see package elevate).
	RunElevated string

	Profile    string
	OBSVersion string
	Plugins    []launch.PluginChoice
	SetPlugins bool
	Start      bool
	Headless   bool
	Settings   []Setting

	List string
	JSON bool
}

// UsageError is an invalid command line.
type UsageError struct{ msg string }

func (e *UsageError) Error() string { return e.msg }

func usageErrorf(format string, args ...any) error {
	return &UsageError{msg: fmt.Sprintf(format, args...)}
}

// Parse parses the command line arguments (without the program name).
// Errors are of type *UsageError.
func Parse(args []string) (Options, error) {
	var o Options
	fs := flag.NewFlagSet("studiolauncher", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var local, portable bool
	var plugins, list string
	fs.StringVar(&o.DataDir, "data-dir", "", "")
	fs.BoolVar(&local, "local", false, "")
	fs.BoolVar(&portable, "portable", false, "")
	fs.BoolVar(&o.Debug, "debug", false, "")
	fs.BoolVar(&o.Quiet, "quiet", false, "")
	fs.BoolVar(&o.Help, "help", false, "")
	fs.BoolVar(&o.Help, "h", false, "")
	fs.BoolVar(&o.Version, "version", false, "")
	fs.BoolVar(&o.Licenses, "licenses", false, "")
	fs.BoolVar(&o.Unregister, "unregister", false, "")
	fs.BoolVar(&o.SkipRestore, "skip-restore", false, "")
	fs.StringVar(&o.RunElevated, strings.TrimPrefix(elevate.Flag, "--"), "", "")
	fs.StringVar(&o.Profile, "profile", "", "")
	fs.StringVar(&o.OBSVersion, "obs-version", "", "")
	fs.StringVar(&plugins, "plugins", "", "")
	fs.BoolVar(&o.Start, "start", false, "")
	fs.BoolVar(&o.Headless, "headless", false, "")
	fs.Func("set", "", func(v string) error {
		s, err := ParseSetting(v)
		if err != nil {
			return err
		}
		o.Settings = append(o.Settings, s)
		return nil
	})
	fs.StringVar(&list, "list", "", "")
	fs.BoolVar(&o.JSON, "json", false, "")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return Options{Help: true}, nil
		}
		return Options{}, &UsageError{msg: flagError(err)}
	}
	if fs.NArg() > 0 {
		return Options{}, usageErrorf("unexpected argument %q; options start with --", fs.Arg(0))
	}
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })

	if o.Help || o.Version || o.Licenses || o.RunElevated != "" {
		return o, nil
	}
	switch {
	case local && portable:
		return Options{}, usageErrorf("--local and --portable cannot be combined")
	case (local || portable) && given["data-dir"]:
		return Options{}, usageErrorf("--data-dir cannot be combined with --local or --portable")
	case given["data-dir"] && strings.TrimSpace(o.DataDir) == "":
		return Options{}, usageErrorf("--data-dir needs a folder")
	case local:
		o.Location = LocationLocal
	case portable:
		o.Location = LocationPortable
	}
	if given["profile"] && strings.TrimSpace(o.Profile) == "" {
		return Options{}, usageErrorf("--profile needs a name")
	}
	o.Profile = strings.TrimSpace(o.Profile)
	if given["obs-version"] {
		o.OBSVersion = strings.TrimSpace(o.OBSVersion)
		if !strings.EqualFold(o.OBSVersion, launch.LatestVersion) {
			v, err := obsver.Parse(o.OBSVersion)
			if err != nil {
				return Options{}, usageErrorf("--obs-version: %q is neither an OBS version (such as 32.0.4 or 33.0.3+owner/name) nor \"latest\"", o.OBSVersion)
			}
			o.OBSVersion = v.String()
		} else {
			o.OBSVersion = launch.LatestVersion
		}
	}
	if given["plugins"] {
		ps, err := launch.ParsePluginList(plugins)
		if err != nil {
			return Options{}, usageErrorf("--plugins: %v", err)
		}
		o.Plugins, o.SetPlugins = ps, true
	}
	if given["list"] {
		switch list {
		case ListProfiles, ListVersions, ListPlugins:
			o.List = list
		default:
			return Options{}, usageErrorf("--list needs %s, %s or %s", ListProfiles, ListVersions, ListPlugins)
		}
	}

	switch {
	case o.JSON && o.List == "":
		return Options{}, usageErrorf("--json only works with --list")
	case o.List != "" && (o.Automation() || o.Unregister):
		return Options{}, usageErrorf("--list cannot be combined with options that change or start something")
	case o.Unregister && (o.Automation() || o.Location != "" || o.DataDir != ""):
		return Options{}, usageErrorf("--unregister cannot be combined with other options except --quiet")
	}
	return o, nil
}

// Automation reports whether options ask for more than opening the window:
// changing settings or a launch profile, starting OBS or working without
// window.
func (o Options) Automation() bool {
	return o.Profile != "" || o.OBSVersion != "" || o.SetPlugins || o.Start || o.Headless || len(o.Settings) > 0
}

// ChangesProfile reports whether a launch profile is to be selected,
// changed or started.
func (o Options) ChangesProfile() bool {
	return o.Profile != "" || o.OBSVersion != "" || o.SetPlugins || o.Start
}

// SetupRequest returns the changes of the launch profile.
func (o Options) SetupRequest() launch.SetupRequest {
	return launch.SetupRequest{Profile: o.Profile, OBSVersion: o.OBSVersion, Plugins: o.Plugins, ReplacePlugins: o.SetPlugins}
}

// Console reports whether the options produce output on the terminal:
// help, version, license notices, lists, the work without window, and errors of
// --unregister --quiet. On Windows the program attaches to the console it
// was started from only then, because a launcher window attached to a
// console would be closed together with it.
func (o Options) Console() bool {
	return o.Help || o.Version || o.Licenses || o.List != "" || o.Headless || (o.Unregister && o.Quiet)
}

// Layout returns the data folder the options select: --local or
// --portable, otherwise the folder determined by appdir.Resolve.
func (o Options) Layout() (appdir.Layout, error) {
	switch o.Location {
	case LocationLocal:
		return appdir.LocalLayout()
	case LocationPortable:
		return appdir.PortableLayout()
	}
	return appdir.Resolve(o.DataDir)
}

var (
	flagUndefined = regexp.MustCompile(`^flag provided but not defined: -+(.+)$`)
	flagNoValue   = regexp.MustCompile(`^flag needs an argument: -+(.+)$`)
	flagInvalid   = regexp.MustCompile(`^invalid (boolean )?value "(.*)" for (?:flag )?-+([^:]+): (.+)$`)
)

// flagError rewrites the errors of package flag in the terms of the help
// text.
func flagError(err error) string {
	msg := err.Error()
	if m := flagUndefined.FindStringSubmatch(msg); m != nil {
		return "unknown option --" + m[1]
	}
	if m := flagNoValue.FindStringSubmatch(msg); m != nil {
		return "--" + m[1] + " needs a value"
	}
	if m := flagInvalid.FindStringSubmatch(msg); m != nil {
		if m[1] != "" {
			return fmt.Sprintf("--%s: %q is neither true nor false; the option needs no value", m[3], m[2])
		}
		return fmt.Sprintf("--%s: %s", m[3], m[4])
	}
	return msg
}
