# Command line

```text
studiolauncher [--data-dir DIR] [--debug] [--version] [--unregister [--quiet]] [--skip-restore]
```

| Option | Description |
|---|---|
| `--data-dir DIR` | Use `DIR` as data root (see [data directory](data-directory.md)) |
| `--debug` | Write debug messages to the log file |
| `--version` | Print version, commit and build date, then exit |
| `--unregister` | Remove the start menu entry, desktop shortcut and (Windows) the entry in the list of installed apps, then exit. Used by *Uninstall* in Windows. Program file and data are kept. |
| `--quiet` | With `--unregister`: show no message |
| `--skip-restore` | Start normally even if the program file is a self-extracting backup |
| `--run-elevated DATA` | Internal (Windows): helper that runs OBS with administrator rights and sets up or removes the virtual camera, see [security](../security.md#process-isolation). `DATA` is the Base64 encoded OBS command and tasks; the exit code is the one of OBS, or 0/1 for tasks without OBS. |

## Environment

| Variable | Description |
|---|---|
| `STUDIOLAUNCHER_HOME` | Data root, used when `--data-dir` is not given |
| `STUDIOLAUNCHER_SOFTGL`, `STUDIOLAUNCHER_EXE` | Internal: set for the relocated copy that renders in software (Windows) |
| `STUDIOLAUNCHER_RESTART` | Internal: set when the launcher restarts itself; the new instance waits for the previous one to exit |

Variables that OBS evaluates for plugins (`OBS_PLUGINS_PATH`, `OBS_PLUGINS_DATA_PATH` and their legacy variants) are removed from the environment of the started OBS and replaced with the plugin tree of the launch profile.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Normal exit |
| 1 | Start-up error (data directory not writable, log file not creatable) |
| 2 | Another instance is using the same data directory |
| 3 | The window could not be created, neither with OpenGL nor (Windows) with the software renderer; a message box explains the cause |
| 125, 126 | `--run-elevated`: the request could not be read (125) or OBS could not be started (126) |

## Arguments passed to OBS

=== "Windows"

    `obs64.exe --portable --disable-updater --profile <OBS profile> --collection <scene collection>`, working directory `bin\64bit` of the version. With administrator rights enabled, the same command is run by `studiolauncher --run-elevated …`.

=== "Linux"

    `flatpak --user run --branch=<branch> --filesystem=<space> --command=env com.obsproject.Studio XDG_CONFIG_HOME=… XDG_DATA_HOME=… XDG_CACHE_HOME=… obs --profile <OBS profile> --collection <scene collection>`, with `FLATPAK_USER_DIR` pointing to the private installation of the version.
