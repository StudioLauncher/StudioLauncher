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

1. Checks the branch rule, computes the version and checks that `CHANGELOG.md` has entries for it (see below).
2. Builds the Windows executable and the Linux archive (`build.yml`) and, in parallel, runs the tests on Linux and Windows.
3. When the build and all tests succeeded: writes `SHA256SUMS`, creates [build provenance attestations](https://docs.github.com/actions/security-for-github-actions/using-artifact-attestations) and publishes the GitHub release with the release notes from `CHANGELOG.md`. The tag `v<version>` is created on the built commit. Pre-releases are marked as such; stable releases become *latest*.
4. Stable releases only: moves the changelog entries into the section of the version and commits this to the default branch.

## Changelog and release notes

`CHANGELOG.md` follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Every change worth mentioning to users gets an entry under `## [Unreleased]` in the same commit or pull request, sorted into `### Added`, `### Changed`, `### Fixed` or `### Removed`.

The release notes are built by `tools/changelog` and `gh release create`:

| Release | Text from `CHANGELOG.md` | Missing entries |
|---|---|---|
| pre-release | section `[Unreleased]` | warning; the notes only contain the generated part |
| stable (`patch`, `minor`, `major`) | section `[<version>]` if it exists, otherwise `[Unreleased]` | the workflow stops before the build |

After this text GitHub appends its [generated release notes](https://docs.github.com/repositories/releasing-projects-on-github/automatically-generated-release-notes): the merged pull requests since the previous release and the link to the comparison of both versions. Commits pushed directly to `main` do not appear there, which is why the changelog is the actual description of a release.

After a stable release the workflow replaces `## [Unreleased]` with an empty `## [Unreleased]` followed by `## [<version>] - <date>` and pushes this as commit `CHANGELOG: release v<version>` to the default branch, so the next release starts with an empty section. This step is skipped, with a warning in the run, for drafts and when `CHANGELOG.md` on the branch changed after the released commit; it pushes with the same deploy key as the *Plugin catalog* workflow (see *One-time repository setup*). If it was skipped or failed, move the entries yourself:

```sh
git checkout main && git pull
go run ./tools/changelog release -version <version>
git commit -am "CHANGELOG: release v<version>" && git push
```

To check the notes before a release, print them with `go run ./tools/changelog notes -version <version>`. The text of a published release can be replaced with `go run ./tools/changelog notes -version <version> | gh release edit v<version> --notes-file -`, or in the browser under *Releases → (release) → Edit*.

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
| CI | push to `main`, pull requests | `go mod tidy` check, gofmt, vet and golangci-lint (also for Windows), tests on Linux and a cross-compilation of the Windows executable including the third-party notices; Linux runners only, no binaries |
| Development build | manually | tests on Windows and the release binaries with version `0.0.0-dev.<run>`, kept as workflow artifacts for 7 days |
| Pages | changes in `docs/`, `mkdocs.yml` or `catalog/plugins.json` on `main` | publishes the documentation and the plugin catalog |
| Plugin catalog | daily, on changes of `catalog/sources.json`, manually | regenerates `catalog/plugins.json`, including the Flathub builds of the plugin extensions, and commits it to `main` |
| CodeQL | push, pull requests, weekly | static security analysis |

## One-time repository setup

1. Recommended protection for `main`: a branch ruleset that requires pull requests and the checks *Lint*, *Test* and *Windows build check*, with *Repository admin* in the bypass list.
2. Push access for the workflows. The *Plugin catalog* workflow and the changelog step of the *Release* workflow commit directly to `main`. Rulesets cannot exempt the workflows' `GITHUB_TOKEN`, but they can exempt deploy keys, so both workflows push with a deploy key when the secret `PUSH_DEPLOY_KEY` exists:
    1. Create a key pair without passphrase: `ssh-keygen -t ed25519 -N "" -C "StudioLauncher workflows" -f studiolauncher-deploy`.
    2. *Settings → Deploy keys → Add deploy key*: title "Workflow push", key: the content of `studiolauncher-deploy.pub`, **Allow write access** checked.
    3. *Settings → Secrets and variables → Actions → New repository secret*: name `PUSH_DEPLOY_KEY`, secret: the content of `studiolauncher-deploy` (the private key).
    4. In the ruleset of `main`, *Bypass list → Add bypass → Deploy keys*, mode *Always*.
    5. Delete both key files.

    Pushes with the deploy key start the CI and CodeQL workflows. Without the secret the workflows push with the `GITHUB_TOKEN`, which only works while `main` is not protected.

### When the repository becomes public

Some features are only available for public repositories on the Free plan. While the repository is private, the Pages and CodeQL workflows and the attestation step of the release workflow are skipped automatically; after switching to public:

1. *Settings → Pages → Build and deployment → Source*: **GitHub Actions**, then run the *Pages* workflow once.
2. *Settings → Advanced Security* (formerly *Code security*) → **Private vulnerability reporting**: enable (referenced by `SECURITY.md`).

While the repository is private, launchers cannot read the project catalog from `raw.githubusercontent.com` and use the catalog embedded in the binary.
