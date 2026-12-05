# Troubleshooting

The log file (**Help → Open log file**, top right) records every download, installation and start. The two previous log files are kept as `.1` and `.2`. Never publish stream keys from OBS logs or settings.

## The launcher window does not appear

StudioLauncher draws its window with OpenGL 2.1 or newer. Windows virtual machines without 3D acceleration often offer only Direct3D (Microsoft Basic Display Adapter) and no usable OpenGL.

**Windows:** StudioLauncher includes a software renderer for this case (Mesa *llvmpipe*). If the window cannot be opened, the launcher unpacks it once into the data folder (`softgl\`, about 60 MB) and restarts from there; the first start therefore takes a few seconds longer. Later starts use software rendering right away. **Settings → Window rendering** selects the behaviour:

| Setting | Effect |
|---|---|
| Automatic | Use the graphics driver; without OpenGL, switch to software rendering permanently |
| Always software rendering | Software rendering on every start |
| Always graphics driver (OpenGL) | No software rendering; without OpenGL a message box appears |

Software rendering only affects the launcher window. OBS Studio keeps rendering with Direct3D 11 and does not inherit these settings.

**Linux:** all common distributions ship Mesa, which falls back to llvmpipe without a GPU. If OpenGL is still missing, StudioLauncher shows a message box with the cause. In virtual machines, enable 3D acceleration:

- **VirtualBox:** *Settings → Display*: graphics controller *VBoxSVGA*, enable *3D acceleration*, install the Guest Additions.
- **VMware:** *Settings → Display*: enable *Accelerate 3D graphics*, install VMware Tools.

OBS Studio itself needs Direct3D 11 and is slow in virtual machines without GPU; the VM is suitable for testing the launcher, not for production use.

## OBS does not start (Windows)

- **Missing `VCRUNTIME140.dll` or `MSVCP140.dll`, or OBS closes right after the start:** OBS needs the *Microsoft Visual C++ Redistributable (x64)*, version 14.40 or newer. StudioLauncher checks for it before every start and offers to download it from Microsoft and install it (Windows asks for administrator rights). If that fails, install it manually from <https://aka.ms/vc14/vc_redist.x64.exe>. **Start anyway** skips the check until StudioLauncher is closed.
- **"OBS … is damaged or incomplete":** an antivirus program may have removed files. Remove the version (**Remove versions**, top right) and install it again.
- **Folder `config.backup-…` inside a version folder:** this version was started directly, outside the launcher. StudioLauncher moved the configuration OBS created then aside instead of deleting it.

## OBS stutters when the graphics card is busy (Windows)

OBS raises its priority on the graphics card only when it runs with administrator rights. Without them, a game or another program that keeps the GPU busy makes the OBS output stutter. StudioLauncher therefore starts OBS with administrator rights by default (**Settings → Start OBS with administrator rights**). Windows asks for confirmation (user account control) at every start; StudioLauncher itself keeps running without administrator rights.

- **Request declined:** OBS starts without administrator rights and a notice says so.
- **Drag and drop from Explorer does not work:** Windows blocks drag and drop from programs without administrator rights into programs with them. Add files through the source properties instead, or turn the setting off.
- **Network drive letters are missing in OBS:** drive letters mapped by the user are not visible to programs with administrator rights. Use the network path (`\\server\share\…`) instead.

## "Start Virtual Camera" is missing

The virtual camera lets video applications (Zoom, Discord, video calls in the browser) use the picture of OBS as a camera. **Settings → Virtual camera** shows its state.

- **Windows:** OBS only offers the button when the camera is registered in Windows, which the OBS installer does and the archives StudioLauncher uses do not. StudioLauncher registers the camera of the newest installed OBS version once for all versions; it copies it to `StudioLauncher\VirtualCam` in the program files folder, because a registered file must not disappear when an OBS version is removed. This needs administrator rights and happens at the next start of OBS with administrator rights, or with **Set up now** in the settings. A camera registered by a regular OBS installation is used as it is. A camera that a video application is currently using cannot be replaced; close the application and start OBS again. Restart OBS after setting up the camera.
- **Linux:** OBS needs the kernel module *v4l2loopback*, see [virtual camera on Linux](#v4l2loopback). OBS loads the module itself when the virtual camera starts and asks for the password for that; this also works from the Flatpak. Without the module, StudioLauncher shows a notice once per session; the notice after closing OBS links this guide and offers to switch the virtual camera off. **Settings → Provide the virtual camera of OBS** switches it on again.

## Virtual camera on Linux {#v4l2loopback}

The module *v4l2loopback* is not part of the Linux kernel. Distributions provide it as source that is compiled for the installed kernel on the computer: as DKMS package (Arch, Debian, Ubuntu) or as akmod package (Fedora, RHEL and its rebuilds). Both need the **headers of the running kernel**; without them the installation seems to succeed, but no module is built. After a kernel update the module is rebuilt automatically, provided the headers of the new kernel are installed too.

=== "Arch Linux"

    ```sh
    sudo pacman -S v4l2loopback-dkms linux-headers
    ```

    `linux-headers` belongs to the standard kernel `linux`; other kernels have their own package (`linux-lts-headers`, `linux-zen-headers`, ...).

=== "Debian, Ubuntu"

    ```sh
    sudo apt install v4l2loopback-dkms linux-headers-$(uname -r)
    ```

    On Ubuntu the package is in the *universe* repository. For future kernels install the headers meta package of the kernel flavour as well, for example `linux-headers-generic` (Ubuntu) or `linux-headers-amd64` (Debian).

=== "Fedora"

    The module comes from [RPM Fusion](https://rpmfusion.org/Configuration) (*free* repository):

    ```sh
    sudo dnf install akmod-v4l2loopback kernel-devel-$(uname -r)
    sudo akmods --force
    ```

=== "RHEL, AlmaLinux, Rocky Linux, CentOS Stream"

    The module comes from RPM Fusion for Enterprise Linux, which needs EPEL. Enable EPEL and the *free* repository of RPM Fusion as described on <https://rpmfusion.org/Configuration>, then:

    ```sh
    sudo dnf install akmod-v4l2loopback kernel-devel-$(uname -r)
    sudo akmods --force
    ```

Check the result with `modinfo v4l2loopback`: it shows the module once it was built for the running kernel. Restart OBS afterwards; StudioLauncher no longer shows the notice.

- **Secure Boot:** the kernel loads only signed modules. DKMS and akmods sign the module with a key of the computer that has to be enrolled once (Ubuntu asks for a password during the installation, then confirm *Enroll MOK* at the next boot; otherwise enrol the key with `mokutil --import`, see the documentation of the distribution). Until then, loading fails with *Key was rejected by service*.
- **"Start Virtual Camera" does nothing:** the module may be built for another kernel. Install the headers of the running kernel (`uname -r`) and rebuild (`sudo dkms autoinstall` or `sudo akmods --force`), or start the newest kernel.

## Dialogs do not fit on the screen

Dialogs adapt to the size of the launcher window; their content scrolls when the window is smaller than the dialog. Enlarge the window to see more at once.

## Flatpak not found (Linux)

Install Flatpak through the distribution's package manager ([instructions](https://flatpak.org/setup/)) and restart StudioLauncher. Adding the Flathub remote yourself is not required; StudioLauncher configures its own private installations.

## No versions are offered

The list is loaded from GitHub (Windows) or Flathub (Linux). Behind a proxy or firewall these hosts must be reachable. When offline, StudioLauncher uses the last known list.

## A plugin is not loaded

- Check the notice shown after the start: plugins without a release for the selected OBS version are skipped.
- Plugins built for a newer OBS version are refused by OBS 32 and later.
- On Linux, plugins are only available as Flathub extensions.

## Media are missing after moving to another computer

Media outside the assets folder are referenced with their absolute path. Use **Collect media** or an export/import to make the scene collection portable (see [assets](assets.md)).

## "StudioLauncher is already running"

Only one instance may use a data folder at a time. Bring the existing window back through the tray icon, or end the other process.

## Starting over

Close StudioLauncher and delete its data folder (see [data directory](../reference/data-directory.md)). Export important profiles first.
