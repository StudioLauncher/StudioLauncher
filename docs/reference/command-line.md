# Command line

```text
studiolauncher [options]
```

Without options the launcher window opens. The options choose the data folder, prepare and start a launch profile, change settings and print information. With them StudioLauncher can be set up from the very first start without any interaction, for example on a streaming server, and still manage OBS versions, plugins and configuration as usual. [Automation](../user-guide/automation.md) in the user guide describes typical setups step by step.

`studiolauncher --help` prints a summary of all options. Options start with `--` (a single `-` works as well); values follow after a space or `=` (`--profile Stream`, `--profile=Stream`). On Windows the program file is `StudioLauncher-<version>-windows-x64.exe`, renamed as you like; see [output on Windows](#output-on-windows).

## Data folder

| Option | Description |
|---|---|
| `--local` | Use the data folder of the user account on this computer (`%LOCALAPPDATA%\StudioLauncher`, `~/.local/share/StudioLauncher`) |
| `--portable` | Use the folder `StudioLauncherData` next to the program file |
| `--data-dir DIR` | Use `DIR`; overrides the environment variable `STUDIOLAUNCHER_HOME` |

Each of the three skips the question for the data location on the first start; the folder is created if it does not exist. Only one of them can be given. A folder that cannot be written ends the program with exit code 1.

The choice applies to this start. Later starts without option find the folder as described in [data directory](data-directory.md#location): a `StudioLauncherData` folder with data next to the program file is used first, otherwise the folder of the user account. Starts with `--local` therefore need the option every time if a portable folder with data also exists.

## Launch profile

| Option | Description |
|---|---|
| `--profile NAME` | Select the launch profile `NAME`; a profile of that name is created when there is none |
| `--obs-version VERSION` | Set the OBS version of the profile: a version number, a [custom build](custom-builds.md) or `latest` |
| `--plugins LIST` | Replace the plugins of the profile |
| `--start` | Start OBS with the profile |
| `--headless` | Work without window |
| `--set NAME=VALUE` | Change a setting; can be repeated |

The options are processed in this order:

1. `--set` changes and saves the settings.
2. The launch profile is selected or created, and `--obs-version` and `--plugins` are applied. Everything is checked first: an unknown plugin, a release that does not exist or an OBS version that is not offered ends the run with an error, and nothing is changed.
3. The profile is saved, and the OBS version it starts with is downloaded if it is not installed.
4. Without window and without `--start`: the plugins of the profile are downloaded as well.
5. With `--start`: OBS starts with the profile.

The profile used is remembered as the last used profile, and its OBS version becomes the version selected in the main window.

### Selecting and creating the profile

`NAME` is the name of a launch profile or its id (see `--list profiles`). Names are compared exactly first, then without regard to upper and lower case; if that matches more than one profile, the run ends with an error.

When no profile matches, a new one is created. Its OBS profile and scene collection get the same name; OBS creates them on the first start. Without `--profile` the last used profile is taken. If there is no launch profile at all, a profile named like the first profile in the window (*Default*, in German *Standard*) is created.

Only the launch profiles of the regular user are used, never those of a [guest](../user-guide/guest-mode.md).

### OBS version

| `VERSION` | Effect |
|---|---|
| a version number, e.g. `32.0.4` or `33.0.0-beta1` | The profile is fixed to this version, as with a fixed version in the [profile settings](../user-guide/profiles.md) |
| a custom build, e.g. `33.0.3+owner/obs-studio` | The profile is fixed to this build. If the repository is not yet one of the OBS sources in the settings, it is added (see [custom OBS builds](custom-builds.md)) |
| `latest` | The profile is not fixed and starts with the newest official release; pre-releases only if they are offered in the settings (`--set prereleases=on`). The release is downloaded if it is not installed, so every run with `latest` updates OBS. If the list of versions cannot be loaded, the newest installed release is used with a note |

Without `--obs-version` the profile starts as in the window: with its fixed version, otherwise with the version of its last start. A profile that was never started uses the version selected in the main window, otherwise the newest installed version, otherwise the newest release, which is then downloaded.

A version that is not installed is downloaded; on Windows from the official GitHub releases, on Linux from Flathub. Versions that are not offered for the system end the run with an error.

### Plugins

`LIST` contains plugin ids separated by commas. Each id may be followed by `@` and a release, which then is loaded instead of the newest compatible one:

```text
--plugins move-transition,advanced-scene-switcher@1.29.2,custom:my-filter-1a2b3c4d
--plugins ""
```

`--list plugins` shows the ids. There are three kinds:

| Kind | Id | Notes |
|---|---|---|
| Plugin from the [catalog](catalog.md) | e.g. `move-transition` | a release can be chosen; on Linux (Flatpak extensions) only releases that already ran on this computer are loaded, otherwise the newest build is used with a note (see [Plugin versions](../user-guide/plugins.md#linux-flathub-extensions)) |
| [Custom plugin](../user-guide/plugins.md) | `custom:<id>` | must exist in this data folder |
| Plugin installed by other software (Windows) | `local:<folder>`, e.g. `local:StreamDeckPlugin` | |

Exactly the listed plugins are loaded. Plugins installed by other software that are not listed are switched off for the profile; an empty list (`""`) loads no plugins at all. Plugins of the catalog that only exist for another operating system are kept in the profile with a note, as the profile may also be used there.

### Starting OBS

`--start` starts OBS like **Start OBS** in the window.

With window, the profile is prepared in a progress dialog once the window is open, then OBS starts. Questions appear as usual: the [Visual C++ runtime](../user-guide/troubleshooting.md#obs-does-not-start-windows) when it is missing, and the request of Windows for administrator rights when OBS starts with them. The launcher window is hidden while OBS runs and returns when OBS is closed. If something goes wrong, the window shows the error and stays open.

### Without window

`--headless` does everything without the launcher window and without OpenGL, so it also works over SSH or in a provisioning script. The data folder must be known: on the first start one of `--local`, `--portable` or `--data-dir` is required (exit code 4 otherwise).

- Without `--start` the profile is prepared, the OBS version and the plugins are downloaded (on Linux the plugins' Flatpak extensions are installed), and the program ends. A later start then needs no download.
- With `--start` OBS starts, and the program waits until OBS is closed and then undoes the temporary changes of the session, as the window does. A missing Visual C++ runtime is installed first (Windows asks for administrator rights unless StudioLauncher already has them).

Results are printed on standard output, progress, notes and errors on standard error. `--quiet` leaves out the progress and the results; notes and errors remain. The log file in the data folder is written as usual; `--debug` also prints its messages on the terminal.

Interrupting with Ctrl+C or a termination signal (for example when a service manager stops the service) cancels running downloads. While OBS runs, the first interruption is only acknowledged: on Linux OBS receives it as well and closes, and StudioLauncher then cleans up and ends. A second interruption ends StudioLauncher at once; the next start cleans up.

OBS starts with administrator rights on Windows by default, and Windows asks for confirmation at every start. On computers where nobody confirms, switch this off with `--set obs-admin=off`, or run StudioLauncher itself with administrator rights.

### Settings

`--set NAME=VALUE` changes the settings that **Settings** at the top right of the [main window](../user-guide/first-start.md#main-window) offers. They are saved and apply to later starts as well.

| `NAME` | `VALUE` | Setting |
|---|---|---|
| `obs-admin` | `on`, `off` | Start OBS with administrator rights (Windows) |
| `virtual-camera` | `on`, `off` | Set up the virtual camera of OBS (Windows) or point to the missing kernel module (Linux) |
| `obs-module` | `on`, `off` | Entry *StudioLauncher: Open assets folder* in the Tools menu of OBS |
| `prereleases` | `on`, `off` | Offer OBS pre-releases |
| `online-catalog` | `on`, `off` | Load newer plugin catalogs from the project |
| `catalogs` | HTTPS addresses, separated by commas; empty for none | Additional plugin catalogs |
| `obs-sources` | `owner/name` or GitHub addresses, separated by commas; empty for none | Repositories of [custom OBS builds](custom-builds.md) |
| `rendering` | `auto`, `software`, `hardware` | Graphics of the launcher window (Windows) |

`on` and `off` can also be written as `true`/`false`, `yes`/`no` or `1`/`0`.

## Information

| Option | Description |
|---|---|
| `--list profiles` | Launch profiles with OBS version, plugins and id; `*` marks the last used profile |
| `--list versions` | Installed and downloadable OBS versions, newest first, pre-releases included; `*` marks the version selected in the main window |
| `--list plugins` | Plugins of the catalog, custom plugins and plugins installed by other software, with id, name, operating systems and newest release; `(not here)` marks plugins that cannot be loaded on this system |
| `--json` | With `--list`: print JSON instead of a table |
| `--version` | Print version, commit and build date |
| `--licenses` | Print the license texts of the third-party components contained in the program (see [Legal](../legal.md)) |
| `--help` | Print the summary of all options |

`--list` only reads. The plugin and version lists are loaded from the internet as in the window (cached in the data folder); without connection the plugin list comes from the catalog built into the program, and the version list ends with exit code 5 after printing the installed versions. On the first start, before a data folder exists, nothing is written to either location.

The JSON output is an array. Fields per entry:

=== "profiles"

    `id`, `name`, `obs_profile`, `scene_collection`, `obs_version` (fixed version, absent when the profile follows updates), `start_version` (version of the next start, absent for profiles that were never started), `plugins` (ids, with `@release` for chosen releases), `disabled_local_plugins`, `last_used`, `selected`.

=== "versions"

    `version` (as used with `--obs-version`), `source` (repository of a custom build), `prerelease`, `installed`, `available` (can be downloaded), `selected`.

=== "plugins"

    `id`, `name`, `origin` (`catalog`, `custom`, `local`), `systems`, `available_here`, `releases` (catalog, newest first).

## Other options

| Option | Description |
|---|---|
| `--quiet` | `--headless`: no progress output; `--unregister`: show no message |
| `--debug` | Write debug messages to the log file |
| `--unregister` | Remove the start menu entry, desktop shortcut and (Windows) the entry in the list of installed apps, then exit. Used by *Uninstall* in Windows. Program file and data are kept |
| `--skip-restore` | Start normally even if the program file is a self-extracting backup. Options that prepare or start a launch profile, `--set` and `--headless` have the same effect |
| `--run-elevated DATA` | Internal (Windows): helper that runs OBS with administrator rights and sets up or removes the virtual camera, see [security](../security.md#process-isolation). `DATA` is the Base64 encoded OBS command and tasks; the exit code is the one of OBS, or 0/1 for tasks without OBS |

## Output on Windows

The Windows program is a desktop program. It writes to the console it was started from only for `--help`, `--version`, `--licenses`, `--list`, `--headless` and errors; the window of a normal start is not tied to a console. Command prompts do not wait for desktop programs, so output can appear after the next prompt, and the exit code is not available. Wait for the program like this:

=== "Command prompt (cmd)"

    ```bat
    start "" /wait StudioLauncher.exe --headless --start --profile Stream
    echo %errorlevel%
    ```

=== "PowerShell"

    ```powershell
    $p = Start-Process -FilePath .\StudioLauncher.exe -ArgumentList '--headless','--start','--profile','Stream' -NoNewWindow -Wait -PassThru
    $p.ExitCode
    ```

Output redirected to a file (`> list.txt`) is written there in every case. Errors of a normal start, for example an invalid option in a shortcut, are shown in a message box.

## Environment

| Variable | Description |
|---|---|
| `STUDIOLAUNCHER_HOME` | Data root, used when neither `--data-dir`, `--local` nor `--portable` is given |
| `STUDIOLAUNCHER_SOFTGL`, `STUDIOLAUNCHER_EXE` | Internal: set for the relocated copy that renders in software (Windows) |
| `STUDIOLAUNCHER_RESTART` | Internal: set when the launcher restarts itself; the new instance waits for the previous one to exit |

Variables that OBS evaluates for plugins (`OBS_PLUGINS_PATH`, `OBS_PLUGINS_DATA_PATH` and their legacy variants) are removed from the environment of the started OBS and replaced with the plugin tree of the launch profile.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Normal exit; with `--headless --start`: OBS was closed normally |
| 1 | Start-up error: the data folder cannot be written or created, the log file cannot be created |
| 2 | Another instance is using the same data folder; options were not carried out |
| 3 | The window could not be created, neither with OpenGL nor (Windows) with the software renderer; a message box explains the cause |
| 4 | Invalid command line: unknown option, invalid value, options that cannot be combined, `--headless` without data folder on the first start |
| 5 | The launch profile could not be prepared (unknown plugin or release, OBS version not offered, download failed, no launch profile) or OBS could not be started; `--list` could not read everything |
| 6 | `--headless --start`: OBS ended with an exit code other than 0, usually a crash |
| 130 | Interrupted with Ctrl+C or a termination signal before OBS started, or twice while OBS was running |
| 125, 126 | `--run-elevated`: the request could not be read (125) or OBS could not be started (126) |

## Arguments passed to OBS

=== "Windows"

    `obs64.exe --portable --disable-updater --profile <OBS profile> --collection <scene collection>`, working directory `bin\64bit` of the version. With administrator rights enabled, the same command is run by `studiolauncher --run-elevated …`.

=== "Linux"

    `flatpak --user run --branch=<branch> --filesystem=<space> --command=env com.obsproject.Studio XDG_CONFIG_HOME=… XDG_DATA_HOME=… XDG_CACHE_HOME=… obs --profile <OBS profile> --collection <scene collection>`, with `FLATPAK_USER_DIR` pointing to the private installation of the version.
