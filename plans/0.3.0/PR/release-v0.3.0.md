## v0.3.0

This release adds a display-list API for callers that need vector operations
instead of a flattened raster image. It also updates the maintained module
path and prepares CLI, C, and Python version stamps for 0.3.0.

### Highlights

- **Display-list export:** `layout.DisplayList` returns vector operations that
  callers can replay on their own canvas. Existing `layout.Lay` behavior is
  unchanged. The display list includes text and placement data and does not
  use the raster-size budget.
- **Module path:** Go imports and current repository links use
  `github.com/rrebellion/gowkhtmltopdf`.
- **Release assets:** the release workflow attaches CLI binaries, browser WASM
  assets, Python wheels, a Python source archive, and combined `SHA256SUMS` to
  the GitHub Release. Python packages are not published to PyPI. A manual
  workflow run builds the assets without publishing them.
- **Frontend and browser tooling:** frontend dependencies were updated to
  address reported vulnerabilities. Browser checks cover navigation, reload,
  history, search, redirects, and 404 recovery. Browser tooling uses
  Puppeteer 26 and requires Node.js 22.12.0 or newer.

The wkhtmltopdf compatibility identifier and C ABI version are unchanged.
The browser adapter handles inline HTML and does not provide local file access,
arbitrary remote resource loading, document JavaScript, or Chrome/WebKit print
parity.

Default PDF output remains unclaimed PDF 1.4. A PDF version is not a
conformance claim; the selected PDF profile makes that claim.

### Install

Install the command-line tools with Go:

```sh
go install github.com/rrebellion/gowkhtmltopdf/cmd/gowkhtmltopdf@v0.3.0
go install github.com/rrebellion/gowkhtmltopdf/cmd/gowkhtmltoimage@v0.3.0
```

Use the Go library:

```sh
go get github.com/rrebellion/gowkhtmltopdf@v0.3.0
```

Python wheels are attached to the GitHub Release; this project does not publish
them to PyPI.
