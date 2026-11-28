# StudioLauncher module for OBS Studio

`studiolauncher.c` is a small OBS module that StudioLauncher loads into every
OBS session it starts. It adds **Tools → StudioLauncher: open assets folder**
to OBS (the text is translated by the launcher).

The module uses only the C interface of OBS and resolves
`obs_frontend_add_tools_menu_item` at run time, so it needs neither OBS
headers nor Qt and one build loads in OBS 27 and later. OBS' C interface
offers entries in the Tools menu only; a menu of its own in the menu bar
would require a Qt build per OBS generation.

Build commands (the build workflow runs them before building the launcher
with `-tags obsplugin`):

```sh
# Linux
gcc -O2 -std=c11 -D_GNU_SOURCE -shared -fPIC -fvisibility=hidden \
    -o internal/obsplugin/payload/studiolauncher.so obs-plugin/studiolauncher.c -ldl
# Windows (MinGW-w64)
gcc -O2 -std=c11 -shared -static-libgcc \
    -o internal/obsplugin/payload/studiolauncher.dll obs-plugin/studiolauncher.c -lshell32
```
