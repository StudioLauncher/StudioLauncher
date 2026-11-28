/*
 * StudioLauncher integration module for OBS Studio.
 *
 * SPDX-License-Identifier: LGPL-3.0-or-later
 *
 * StudioLauncher loads this module into every OBS session it starts. The
 * module adds an entry to the Tools menu of OBS that opens the assets folder
 * of the running launch profile, so that media can be stored there while the
 * launcher itself stays in the background.
 *
 * The module deliberately uses only the C interface of OBS and resolves the
 * few functions it needs at run time:
 *   - no OBS headers or import libraries are required to build it,
 *   - it does not depend on Qt, whose binary interface changes between OBS
 *     generations,
 *   - one build loads in every OBS version since 27, because obs_module_ver
 *     reports the libobs API of OBS 27.0 (OBS rejects modules built for a
 *     newer libobs only).
 *
 * The launcher passes the menu text (already translated) and the folder in
 * environment variables. Without them the module does nothing.
 */

#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#ifdef _WIN32
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <shellapi.h>
#define MODULE_EXPORT __declspec(dllexport)
#else
#include <dlfcn.h>
#include <sys/types.h>
#include <sys/wait.h>
#include <unistd.h>
#define MODULE_EXPORT __attribute__((visibility("default")))
#endif

#define ENV_MENU_TEXT "STUDIOLAUNCHER_MENU_TEXT"
#define ENV_ASSETS_DIR "STUDIOLAUNCHER_ASSETS_DIR"

/* MAKE_SEMANTIC_VERSION(27, 0, 0) from libobs/obs-config.h. */
#define MODULE_API_VERSION ((uint32_t)27 << 24)

typedef void (*frontend_cb)(void *private_data);
typedef void (*add_tools_menu_item_fn)(const char *name, frontend_cb callback, void *private_data);

static void *current_module;
static char *menu_text;

#ifdef _WIN32
static wchar_t *assets_dir;

/* env_utf8 returns the variable as newly allocated UTF-8 string. getenv
 * would return it in the ANSI code page, which breaks umlauts. */
static char *env_utf8(const wchar_t *name)
{
	DWORD n = GetEnvironmentVariableW(name, NULL, 0);
	if (n == 0)
		return NULL;
	wchar_t *w = calloc(n, sizeof(wchar_t));
	if (!w)
		return NULL;
	GetEnvironmentVariableW(name, w, n);
	int len = WideCharToMultiByte(CP_UTF8, 0, w, -1, NULL, 0, NULL, NULL);
	char *s = len > 0 ? calloc((size_t)len, 1) : NULL;
	if (s)
		WideCharToMultiByte(CP_UTF8, 0, w, -1, s, len, NULL, NULL);
	free(w);
	return s;
}

static wchar_t *env_wide(const wchar_t *name)
{
	DWORD n = GetEnvironmentVariableW(name, NULL, 0);
	if (n == 0)
		return NULL;
	wchar_t *w = calloc(n, sizeof(wchar_t));
	if (w)
		GetEnvironmentVariableW(name, w, n);
	return w;
}

static void open_assets(void *unused)
{
	(void)unused;
	if (assets_dir)
		ShellExecuteW(NULL, L"open", assets_dir, NULL, NULL, SW_SHOWNORMAL);
}

static add_tools_menu_item_fn find_add_tools_menu_item(void)
{
	HMODULE api = GetModuleHandleW(L"obs-frontend-api.dll");
	if (!api)
		return NULL;
	return (add_tools_menu_item_fn)(void *)GetProcAddress(api, "obs_frontend_add_tools_menu_item");
}
#else
static char *assets_dir;

static char *env_copy(const char *name)
{
	const char *v = getenv(name);
	return v && *v ? strdup(v) : NULL;
}

/* open_assets starts xdg-open in a detached grandchild, so that OBS neither
 * waits for the file manager nor collects a zombie process. Inside the
 * Flatpak sandbox xdg-open forwards the request to the desktop portal. */
static void open_assets(void *unused)
{
	(void)unused;
	if (!assets_dir)
		return;
	pid_t pid = fork();
	if (pid == 0) {
		if (fork() == 0) {
			setsid();
			execlp("xdg-open", "xdg-open", assets_dir, (char *)NULL);
		}
		_exit(0);
	}
	if (pid > 0)
		waitpid(pid, NULL, 0);
}

static add_tools_menu_item_fn find_add_tools_menu_item(void)
{
	void *sym = dlsym(RTLD_DEFAULT, "obs_frontend_add_tools_menu_item");
	if (!sym) {
		void *api = dlopen("libobs-frontend-api.so.0", RTLD_NOW | RTLD_NOLOAD);
		if (api)
			sym = dlsym(api, "obs_frontend_add_tools_menu_item");
	}
	return (add_tools_menu_item_fn)sym;
}
#endif

MODULE_EXPORT void obs_module_set_pointer(void *module)
{
	current_module = module;
}

MODULE_EXPORT void *obs_current_module(void)
{
	return current_module;
}

MODULE_EXPORT uint32_t obs_module_ver(void)
{
	return MODULE_API_VERSION;
}

MODULE_EXPORT const char *obs_module_name(void)
{
	return "StudioLauncher";
}

MODULE_EXPORT const char *obs_module_description(void)
{
	return "Opens the StudioLauncher assets folder from the Tools menu.";
}

MODULE_EXPORT const char *obs_module_author(void)
{
	return "StudioLauncher";
}

MODULE_EXPORT bool obs_module_load(void)
{
#ifdef _WIN32
	menu_text = env_utf8(L"" ENV_MENU_TEXT);
	assets_dir = env_wide(L"" ENV_ASSETS_DIR);
#else
	menu_text = env_copy(ENV_MENU_TEXT);
	assets_dir = env_copy(ENV_ASSETS_DIR);
#endif
	if (!menu_text || !assets_dir)
		return true; /* not started by StudioLauncher: stay inactive */

	add_tools_menu_item_fn add = find_add_tools_menu_item();
	if (add)
		add(menu_text, open_assets, NULL);
	return true;
}

MODULE_EXPORT void obs_module_unload(void)
{
	free(menu_text);
	free(assets_dir);
	menu_text = NULL;
	assets_dir = NULL;
}
