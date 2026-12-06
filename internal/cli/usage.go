package cli

import (
	"fmt"
	"io"
	"strings"
)

// DocsURL is the reference page of the command line.
const DocsURL = "https://studiolauncher.github.io/StudioLauncher/reference/command-line/"

const usageText = `Usage: studiolauncher [options]

Without options the launcher window opens. On the first start it asks where
to keep its data, unless --local, --portable or --data-dir is given.

Data folder:
  --local               the data folder of the user account on this computer
  --portable            the folder StudioLauncherData next to the program file
  --data-dir DIR        the folder DIR (instead of STUDIOLAUNCHER_HOME)

Launch profile:
  --profile NAME        select the launch profile NAME (or its id); a profile
                        of that name is created when there is none
  --obs-version VERSION set the OBS version of the profile: a version such as
                        32.0.4, a custom build such as 33.0.3+owner/name, or
                        "latest" for the newest release at every start
  --plugins LIST        replace the plugins of the profile: plugin ids
                        separated by commas, each optionally with a release
                        (id@version); "" loads none
  --start               start OBS with the profile
  --headless            work without window: prepare the profile, download
                        what it needs and exit, or with --start run OBS and
                        exit when it is closed
  --set NAME=VALUE      change a setting, see below; can be repeated

Information:
  --list WHAT           print the profiles, versions or plugins and exit
  --json                with --list: print JSON
  --version             print the version and exit
  --licenses            print the license texts of the third-party components
                        and exit
  --help                print this help and exit

Other:
  --quiet               no progress output (--headless), no message box
                        (--unregister)
  --debug               write debug messages to the log file
  --unregister          remove the start menu entries and shortcuts, then exit
  --skip-restore        start normally even if this file contains a backup

Settings for --set:
%s
Exit codes:
  0 success, 1 start-up error, 2 another instance uses the data folder,
  3 no window could be opened, 4 invalid command line, 5 the profile could
  not be prepared or OBS could not be started, 6 OBS ended with an error,
  130 interrupted.

Documentation:
  %s
`

// Usage writes the help text.
func Usage(w io.Writer) {
	// As for the options, the explanation starts in column 25; settings
	// with a long value list get it on the next line.
	var settings strings.Builder
	for _, d := range settingDefs {
		item := d.name + "=" + d.values
		if len(item) <= 21 {
			fmt.Fprintf(&settings, "  %-21s %s\n", item, d.help)
			continue
		}
		fmt.Fprintf(&settings, "  %s\n%24s%s\n", item, "", d.help)
	}
	fmt.Fprintf(w, usageText, settings.String(), DocsURL)
}
