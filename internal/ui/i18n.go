package ui

import (
	"embed"
	"log/slog"
	"sync"

	"fyne.io/fyne/v2/lang"
)

// Translations are JSON files named after their language tag (de.json, ...)
// in the go-i18n flat format. Source strings in code are English and act as
// fallback; every string has an explicit key so that wording changes in
// English do not invalidate translations.
//
//go:embed translations/*.json
var translations embed.FS

var i18nOnce sync.Once

// initI18n loads the translations; later calls do nothing.
func initI18n() {
	i18nOnce.Do(func() {
		if err := lang.AddTranslationsFS(translations, "translations"); err != nil {
			slog.Warn("loading translations failed", "err", err)
		}
	})
}

// T returns the translation of key or the English fallback.
func T(key, fallback string) string { return lang.X(key, fallback) }

// Tf is T with template data, e.g. Tf("k", "Version {{.V}}", map[string]any{"V": v}).
func Tf(key, fallback string, data map[string]any) string { return lang.X(key, fallback, data) }

// translateNotice translates a message of package launch. Its keys are
// collected from the notice calls in that package by the translation test.
func translateNotice(key, fallback string, data map[string]any) string {
	return lang.X(key, fallback, data)
}

// currentLanguage returns the ISO 639 language code of the system locale,
// e.g. "de". It selects plugin descriptions from the catalog.
func currentLanguage() string { return lang.SystemLocale().LanguageString() }
