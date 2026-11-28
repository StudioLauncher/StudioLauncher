# Releasing

Releases are created with the **Release** workflow (*Actions → Release → Run workflow*). Select the branch in *Use workflow from* and choose the inputs:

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
2. Runs the tests.
3. Builds the Windows executable and the Linux archive (`build.yml`).
4. Writes `SHA256SUMS`, creates [build provenance attestations](https://docs.github.com/actions/security-for-github-actions/using-artifact-attestations) and publishes the GitHub release with generated release notes. The tag `v<version>` is created on the built commit. Pre-releases are marked as such; stable releases become *latest*.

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
| CI | push to `main`, pull requests | `go mod tidy` check, gofmt, vet, golangci-lint, tests on Linux and Windows, development builds |
| Pages | changes in `docs/`, `mkdocs.yml` or `catalog/plugins.json` on `main` | publishes the documentation and the plugin catalog |
| Plugin catalog | weekly, on changes of `catalog/sources.json` | regenerates `catalog/plugins.json` and opens a pull request |
| CodeQL | push, pull requests, weekly | static security analysis |

## One-time repository setup

1. Organisation *StudioLauncher → Settings → Actions → General → Workflow permissions*: enable **Allow GitHub Actions to create and approve pull requests** (catalog workflow). For repositories owned by an organisation this option is set at organisation level; the repository setting stays greyed out until it is enabled there.
2. Recommended branch protection for `main`: require pull requests and the checks *Lint* and *Test*.

### When the repository becomes public

Some features are only available for public repositories on the Free plan. While the repository is private, the Pages and CodeQL workflows and the attestation step of the release workflow are skipped automatically; after switching to public:

1. *Settings → Pages → Build and deployment → Source*: **GitHub Actions**, then run the *Pages* workflow once.
2. *Settings → Advanced Security* (formerly *Code security*) → **Private vulnerability reporting**: enable (referenced by `SECURITY.md`).

Until Pages is live the launcher uses the plugin catalog embedded in the binary.
