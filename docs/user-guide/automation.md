# Automation

StudioLauncher can be set up and started from the command line, from the very first start and without a single click: data folder, launch profile, OBS version, plugins and settings. This suits streaming servers, prepared studio computers and provisioning scripts. Everything else stays as it is: the window can be opened at any time to manage versions, plugins and profiles, and changes made there apply to the next automated start as well.

The [command line reference](../reference/command-line.md) describes every option in detail.

## Overview

| Task | Options |
|---|---|
| Choose the data folder without asking | `--local`, `--portable` or `--data-dir DIR` |
| Select a launch profile, create it if missing | `--profile NAME` |
| Fix the OBS version or follow the newest release | `--obs-version 32.0.4` or `--obs-version latest` |
| Choose the plugins | `--plugins move-transition,advanced-scene-switcher` |
| Change settings | `--set NAME=VALUE`, for example `--set obs-admin=off` |
| Start OBS | `--start` |
| Work without the launcher window | `--headless` |
| Look up names, ids and versions | `--list profiles`, `--list versions`, `--list plugins` |

## Setting up a computer in one step

The following command sets up StudioLauncher on a new computer and prepares the launch profile *Stream* without opening a window:

=== "Linux"

    ```sh
    ./StudioLauncher/studiolauncher --local --headless \
      --profile Stream --obs-version latest \
      --plugins move-transition,advanced-scene-switcher
    ```

=== "Windows (cmd)"

    ```bat
    start "" /wait StudioLauncher.exe --local --headless --profile Stream --obs-version latest --plugins move-transition,advanced-scene-switcher
    ```

1. `--local` creates the data folder of the user account; the question of the first start is skipped. `--portable` would create `StudioLauncherData` next to the program file instead.
2. The launch profile *Stream* is created together with an OBS profile and a scene collection of the same name.
3. `--obs-version latest` lets the profile follow the newest OBS release; it is downloaded now.
4. The two plugins are selected and downloaded, so the first start needs no download.

The same command can run again at any time: it changes only what differs and downloads only what is missing. To start OBS, add `--start`, or run it later on its own:

```sh
./StudioLauncher/studiolauncher --headless --start --profile Stream
```

On Windows wait with `start "" /wait …` as above, otherwise the command prompt does not wait for StudioLauncher and its output appears after the next prompt; see [output on Windows](../reference/command-line.md#output-on-windows).

## Looking up ids and versions

```sh
studiolauncher --list plugins     # ids for --plugins, with the newest release
studiolauncher --list versions    # installed and downloadable OBS versions
studiolauncher --list profiles    # launch profiles with OBS version and plugins
```

With `--json` the lists are printed as JSON for scripts. A release of a plugin is chosen with `@`, for example `--plugins advanced-scene-switcher@1.29.2`.

## Starting OBS automatically

**With window.** An autostart entry or shortcut with `--start --profile Stream` opens the launcher, prepares the profile with a progress display and starts OBS. While OBS runs the window is hidden; when OBS is closed it returns.

**Without window.** With `--headless --start` StudioLauncher runs in the background, waits for OBS and cleans up when OBS is closed. The exit code tells a service manager how OBS ended: 0 when it was closed normally, 6 when it crashed.

=== "Linux (systemd user service)"

    `~/.config/systemd/user/obs-stream.service`:

    ```ini
    [Unit]
    Description=OBS Studio with StudioLauncher
    After=graphical-session.target
    PartOf=graphical-session.target

    [Service]
    ExecStart=%h/StudioLauncher/studiolauncher --headless --start --profile Stream --quiet
    Restart=on-failure
    RestartSec=10

    [Install]
    WantedBy=graphical-session.target
    ```

    Enable it with `systemctl --user enable --now obs-stream.service`. OBS needs the display of the desktop session; desktop environments that start `graphical-session.target` pass it to user services. When the service is stopped, OBS is closed and StudioLauncher cleans up.

=== "Windows (Task Scheduler)"

    Create a task with the trigger *At log on*, the option *Run only when user is logged on* (OBS needs the desktop) and the action *Start a program*:

    - Program: the path of `StudioLauncher.exe`
    - Arguments: `--headless --start --profile Stream --set obs-admin=off`

    `--set obs-admin=off` starts OBS without administrator rights, so that no confirmation of Windows is needed (see below).

## Things to consider

- **One instance per data folder.** While StudioLauncher is open with a data folder, a second start with the same folder ends with exit code 2 without doing anything.
- **Administrator rights on Windows.** OBS starts with administrator rights by default, and Windows asks for confirmation at every start. Where nobody confirms, use `--set obs-admin=off` or run StudioLauncher itself with administrator rights. Setting up the [virtual camera](troubleshooting.md#start-virtual-camera-is-missing) also needs them once; `--set virtual-camera=off` switches this off. A missing Visual C++ runtime is installed before the start, which also asks for administrator rights.
- **Plugins are replaced.** `--plugins` sets the complete selection. Plugins installed by other software (Windows, for example the Stream Deck integration) are switched off unless they are listed with their `local:` id.
- **Fixed or newest version.** `--obs-version latest` updates OBS at every run with this option. For setups that must stay the same, fix the version, for example `--obs-version 32.0.4`.
- **Scenes and OBS settings.** Scene collections, stream keys and output settings belong to OBS and are not set on the command line. Prepare them once and bring them over with [export and import](import-export.md) or a full backup, or place the OBS files into the data folder (`spaces/default/obs-config/obs-studio`, see [data directory](../reference/data-directory.md)).
- **Errors.** An unknown plugin, a release that does not exist or an OBS version that is not offered stops the run before anything is changed. The [exit codes](../reference/command-line.md#exit-codes) distinguish the causes; details are in the log file of the data folder.
