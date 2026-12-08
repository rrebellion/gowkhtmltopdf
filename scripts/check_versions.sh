#!/bin/sh
# Check every static project-release stamp before building release assets.
# LibraryVersion and the C ABI revision are separate compatibility identifiers.
set -eu

ROOT=$(cd "$(dirname "$0")/.." && pwd)

ver=$(tr -d '[:space:]' < "$ROOT/VERSION")
if [ -z "$ver" ]; then
	echo "VERSION is empty" >&2
	exit 1
fi

check_version() {
	file=$1
	pattern=$2
	found=$(sed -n "$pattern" "$ROOT/$file")
	if [ "$found" != "$ver" ]; then
		echo "version mismatch: VERSION=${ver} ${file}=${found}" >&2
		exit 1
	fi
}

check_version internal/cli/help.go 's/^var Version = "\([^"]*\)".*/\1/p'
check_version bindings/c/include/gowkhtmltopdf.h 's/^#define GOWKHTMLTOPDF_VERSION "\([^"]*\)".*/\1/p'
check_version bindings/python/pyproject.toml 's/^version = "\([^"]*\)".*/\1/p'
check_version bindings/python/src/gowkhtmltopdf/__init__.py 's/^__version__ = "\([^"]*\)".*/\1/p'
echo "versions aligned: ${ver}"
