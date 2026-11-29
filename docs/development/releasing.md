# Releasing

Releases are created with the **Release** workflow (*Actions → Release → Run workflow*). Select the branch in *Use workflow from* and choose the inputs. Pushes only run the checks of the *CI* workflow; binaries are built by this workflow and, for testing without a release, by the *Development build* workflow.

| Input | Values | Meaning |
|---|---|---|
| `type` | `prerelease`, `patch`, `minor`, `major` | Kind of release |
| `label` | `beta`, `rc`, `alpha` | Pre-release label (only for `prerelease`) |
| `base` | `minor`, `patch`, `major` | Bump used when a new pre-release series starts |
| `draft` | boolean | Create the GitHub release as draft |
| `allow_any_branch` | boolean | Permit stable releases from a branch other than the default branch |

## Version rules

Versions follow [Semantic Versioning](https://semver.org). The next version is computed by `tools/nextversion` from the existing `v*` tags:

| Existing tags | Input | Result |
|---|---|---|
| – | `minor` | `0.1.0` |
| `v1.1.0` | `patch` | `1.1.1` |
| `v1.1.0` | `prerelease`, `beta`, base `minor` | `1.2.0-beta.1` |
| `v1.1.0`, `v1.2.0-beta.1` | `prerelease`, `beta` | `1.2.0-beta.2` |
| `v1.1.0`, `v1.2.0-beta.2` | `prerelease`, `rc` | `1.2.0-rc.1` |
| `v1.1.0`, `v1.2.0-rc.1` | `minor` | `1.2.0` (completes the series) |
| `v1.2.0` | `major` | `2.0.0` |

A label that sorts before a running series (for example `beta` after `rc.1`) is rejected, because it would produce a lower version than an existing tag.

## What the workflow does

1. Checks the branch rule and computes the version.
2. Builds the Windows executable and the Linux archive (`build.yml`) and, in parallel, runs the tests on Linux and Windows.
3. When the build and all tests succeeded: writes `SHA256SUMS`, creates [build provenance attestations](https://docs.github.com/actions/security-for-github-actions/using-artifact-attestations) and publishes the GitHub release with generated release notes. The tag `v<version>` is created on the built commit. Pre-releases are marked as such; stable releases become *latest*.

Users can verify an attestation with `gh attestation verify <file> --repo StudioLauncher/StudioLauncher`.

## Secrets

No secret is required. Optional:

| Secret | Purpose |
|---|---|
| `WINDOWS_CERTIFICATE_PFX_BASE64` | Base64-encoded PFX file of an Authenticode code signing certificate |
| `WINDOWS_CERTIFICATE_PASSWORD` | Password of the PFX file |

When both are set, the Windows executable is signed with `signtool` and timestamped. Create them under *Settings → Secrets and variables → Actions*. Encode the certificate with `base64 -w0 cert.pfx` (Linux) or `[Convert]::ToBase64String([IO.File]::ReadAllBytes("cert.pfx"))` (PowerShell).

## Other workflows

| Workflow | Trigger | Purpose |
|---|---|---|
| CI | push to `main`, pull requests | `go mod tidy` check, gofmt, vet and golangci-lint (also for Windows), tests on Linux and a cross-compilation of the Windows executable; Linux runners only, no binaries |
| Development build | manually | tests on Windows and the release binaries with version `0.0.0-dev.<run>`, kept as workflow artifacts for 7 days |
| Pages | changes in `docs/`, `mkdocs.yml` or `catalog/plugins.json` on `main` | publishes the documentation and the plugin catalog |
| Plugin catalog | weekly, on changes of `catalog/sources.json`, manually | regenerates `catalog/plugins.json` and commits it to `main` (no further CI run) |
| CodeQL | push, pull requests, weekly | static security analysis |

## One-time repository setup

1. Recommended branch protection for `main`: require pull requests and the checks *Lint*, *Test* and *Windows build check*. If branch protection is enabled, allow the *github-actions* app to bypass it, because the *Plugin catalog* workflow commits directly.

### When the repository becomes public

Some features are only available for public repositories on the Free plan. While the repository is private, the Pages and CodeQL workflows and the attestation step of the release workflow are skipped automatically; after switching to public:

1. *Settings → Pages → Build and deployment → Source*: **GitHub Actions**, then run the *Pages* workflow once.
2. *Settings → Advanced Security* (formerly *Code security*) → **Private vulnerability reporting**: enable (referenced by `SECURITY.md`).

While the repository is private, launchers cannot read the project catalog from `raw.githubusercontent.com` and use the catalog embedded in the binary.
