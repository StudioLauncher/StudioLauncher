# Contributing to StudioLauncher

Thank you for considering a contribution. This document describes how changes are made and what is expected from them.

## Ways to contribute

- **Bug reports and feature requests** – use the issue templates. Search existing issues first.
- **Plugin catalog** – propose plugins with the *Plugin catalog request* template or edit `catalog/sources.json` directly (see [catalog reference](docs/reference/catalog.md)).
- **Translations** – see [translations](docs/development/translations.md).
- **Code and documentation** – pull requests against `main`.

For larger changes please open an issue first to agree on the approach.

## Development setup

See [building](docs/development/building.md). In short: Go, a C compiler, `go mod tidy`, `go run ./cmd/studiolauncher --data-dir ./.devdata`.

## Pull requests

- Keep pull requests focused on one topic.
- Run `gofmt`, `go vet ./...` and the tests before pushing; CI runs the same checks plus `golangci-lint` on Linux and Windows.
- Add or update tests for changed behaviour in the core packages.
- New user-facing strings use `T()`/`Tf()` with a key and need entries in every file in `internal/ui/translations/`.
- Update the documentation in `docs/` when behaviour changes. English pages are required; German translations (`*.de.md`) are welcome.
- `README.md` and its German version `README.de.md` are kept in step; both link to each other at the top.

## Code style

- Standard Go formatting and naming; packages below `internal/ui` must not import Fyne.
- Comments explain what the code does and why, in plain language. They describe the code as it is, without references to discussions, tickets or chat history.
- Errors are wrapped with context (`fmt.Errorf("install %s: %w", name, err)`) and handled once.
- File system operations that delete data must go through `fsutil.RemoveTree`, which never follows links.

## Commit messages

Use a short summary line in the imperative mood, optionally prefixed with the area (`ui:`, `plugin:`, `docs:`), followed by a blank line and an explanation where useful.

## License of contributions

By contributing you agree that your contribution is licensed under the [LGPL-3.0-or-later](LICENSE), the license of this project.

## Code of conduct

This project follows the [Code of Conduct](CODE_OF_CONDUCT.md).
