# Translations

The user interface is written in English in the source code and translated with Fyne's `lang` package (go-i18n). The language follows the operating system; German and English are included.

## Strings in code

Every user-facing string uses an explicit key and an English fallback:

```go
widget.NewButton(T("main.start", "Start OBS"), a.startSelected)
Tf("update.banner", "OBS Studio {{.Version}} is available.", map[string]any{"Version": v})
```

Keys are stable identifiers (`area.purpose`); changing the English wording does not invalidate translations. Placeholders use Go template syntax.

## Translation files

`internal/ui/translations/<language>.json` contains a flat map from key to text. `en.json` mirrors the fallbacks; other languages translate them.

## Adding a language

1. Copy `en.json` to `<language>.json` (ISO 639-1 code, e.g. `fr.json`).
2. Translate the values; keep placeholders such as `{{.Version}}` unchanged.
3. Run `go test ./internal/ui/translations/`. The test fails for missing or unused keys in any file.

Plugin descriptions are translated in `catalog/sources.json` (`description` per language).
