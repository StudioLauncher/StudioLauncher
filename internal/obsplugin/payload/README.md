The build workflow compiles `obs-plugin/studiolauncher.c` into this folder
(`studiolauncher.dll` on Windows, `studiolauncher.so` on Linux) and builds
the launcher with the build tag `obsplugin`. The compiled files are not
committed; builds without them start OBS without the StudioLauncher module.
