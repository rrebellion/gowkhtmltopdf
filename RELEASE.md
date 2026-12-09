# Release checklist

Read this before cutting any release. Code checks belong to `ci.yml`;
`release.yml` builds and checks release files without rerunning that CI.
Before tagging, confirm that CI passed on the exact commit being released.

## Version sources

`VERSION` is the single source of truth. It is a bare semver string
with no `v` prefix (`VERSION:1`).

| Surface | Where it lives | What it reports |
|---|---|---|
| Binary version | `internal/cli/help.go:15` (`var Version`), stamped by `Makefile` (`CLI_VERSION_LDFLAGS`) and the `build-native` job in `release.yml` | `bin/gowkhtmltopdf --version` prints `Name:` + `Version:` |
| Go library compat id | `api.go:23` (`LibraryVersion = "0.12.7-dev"`), banner in `api.go:26` (`Version()`) | Upstream wkhtmltopdf settings-surface id, not the project release. Never bump it on release. |
| C ABI release | `bindings/c/include/gowkhtmltopdf.h:105` (`GOWKHTMLTOPDF_VERSION`), compat id at `:106` (`GOWKHTMLTOPDF_LIBRARY_VERSION`), runtime stamp via `bindings/c/main.go:18` (`libVersion`, `Makefile:81`) | `gowkhtmltopdf_version()` must equal `VERSION`; `gowkhtmltopdf_abi_version()` is `1` |
| Python package | `bindings/python/pyproject.toml:7` (`version`), runtime copy in `bindings/python/src/gowkhtmltopdf/__init__.py:68` (`__version__`), compat id at `:72` (`library_version`) | `import gowkhtmltopdf; gowkhtmltopdf.__version__` must equal `VERSION`. `scripts/check_versions.sh` checks all four static release stamps against `VERSION`. |

Bump these together: `VERSION`, `internal/cli/help.go` default,
`bindings/c/include/gowkhtmltopdf.h`, `bindings/python/pyproject.toml`
plus `__init__.py`, `CHANGELOG.md`. Then run `make check-versions`.

## What ships today

- Static Go binaries `cmd/gowkhtmltopdf` and `cmd/gowkhtmltoimage`
  (`CGO_ENABLED=0`, linux/windows/darwin x amd64/arm64 via `release.yml`).
- Go library `Document` / `ImageDocument` at the repo root (`api.go`,
  `document.go`).
- Python bindings (in-process, opt-in cgo): frozen C ABI v1 in
  `bindings/c` plus `ctypes` package in `bindings/python`
  (`documentation/python.md`). Built with `make c-shared`, tested with
   `make python-binding-test`. The `release.yml` workflow builds wheels for
   Linux x86_64/aarch64, macOS arm64, and Windows AMD64, plus a Python source
   archive, and attaches them to GitHub Releases. This fork does not publish to PyPI.

## Browser artifact for 0.2.6

- The browser WASM adapter converts inline HTML to PDF, PNG, and JPEG
  previews. The release workflow publishes the version-stamped
  `gowkhtmltopdf_<VERSION>_wasm.wasm` artifact and matching
  `wasm_exec_<VERSION>.js` loader. The browser contract keeps local files,
  arbitrary remote resources, and document JavaScript disabled.

## What does not ship in the browser adapter

- Native filesystem access, arbitrary cross-origin resource loading, document
  JavaScript execution, and Chrome or WebKit print parity.

CI checks the browser artifact with `make wasm-test`. The target builds
the local Vite asset path and runs the browser contract. The release workflow
builds the standalone WASM artifact and Go runtime loader, but does not
repeat the browser tests.

## Code checks before tagging

Wait for a successful `ci.yml` run on the exact `master` commit to be tagged.
Check the commit SHA, not only the branch name. A passing run for an earlier
commit or a PR's temporary merge commit is not enough.

CI on PRs and `master` owns the full test suite (including golden tests),
claim scan, lint, static CLI builds and version checks, race tests,
frontend build consistency, browser/WASM tests, and C/Python checks.
`make golden` remains available for targeted golden-corpus checks; release
does not run it again after `make test` already covered those tests in CI.

The release workflow neither reruns full CI nor checks its status through
the GitHub API. Confirming a successful run for the tagged commit is the
maintainer's responsibility. A tag can otherwise publish files even if code
CI failed or never ran.

## Release-file checks

`release.yml` keeps version/tag alignment, the targeted release-helper tests,
CLI cross-compilation and a host CLI version check, installed-wheel ABI/version
and basic conversion checks, package metadata validation, complete asset
validation, and combined SHA256 generation/verification.
The existing architecture matrices and all 21 release assets are unchanged.
No full Go suite, race, lint, golden, site build, or browser/WASM suite is
rerun by the release workflow.

## Cut steps

1. Bump version files together (see table above). Move `CHANGELOG.md`
   `## Unreleased` into a dated `## <ver> (YYYY-MM-DD)` section.
2. Drop `unreleased <ver>` language from generic docs per
   `skills/release-note/SKILL.md` (README, `documentation/`, frontend
   content), rebuild `docs/` when site text changed.
3. Prepare a `chore/release-<ver>` PR to `master` using
    `skills/PR/PR_TEMPLATE.md`, self-assign, add at least one label.
4. After merge, confirm CI passed on the exact default-branch commit to
   release. Record the commit SHA and CI run in the release preparation notes.
5. After merge, only on explicit approval: `git tag v<ver> &&
   git push origin v<ver>`. `VERSION` must match the tag without the
   `v` or `release.yml` refuses to publish. The workflow builds CLI/WASM assets and Python packages,
   tests installed wheels, and checks package metadata and asset completeness.
   Only after every required job passes does it attach all assets and one
   combined `SHA256SUMS` to the GitHub Release.
6. Paste the GitHub Release body from `plans/<ver>/PR/release-v<ver>.md`.

See also: `CONTRIBUTING.md` (cutting a release),
`skills/release-note/SKILL.md` (full promote flow),
`.github/workflows/release.yml` (tag-gated release).

## Manual build without publishing

Run `release` from the Actions page with **Run workflow**, selecting the
branch or tag to check. Manual runs execute the same checks and builds, but
skip the publish job. Download the `release-complete` artifact from that run;
it contains all 21 assets plus `SHA256SUMS`. Actions artifacts are kept for
14 days. Tag-push releases keep downloadable files on the GitHub Release.

Publishing uses the repository's automatic `GITHUB_TOKEN` with
`contents: write` on the publish job only. No PyPI account, API token, or
`pypi` environment is needed.
