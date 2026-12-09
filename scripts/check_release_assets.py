#!/usr/bin/env python3
"""Check the complete release bundle without running any built binaries."""

import sys
from email.parser import Parser
from pathlib import Path
from zipfile import ZipFile


WHEEL_PLATFORMS = {
    "linux x86_64": ("manylinux", "x86_64.whl", ".so"),
    "linux aarch64": ("manylinux", "aarch64.whl", ".so"),
    "macOS arm64": ("macosx", "arm64.whl", ".dylib"),
    "Windows AMD64": ("win_amd64", "win_amd64.whl", ".dll"),
}


def expected_files(version, python_version):
    """Names of all non-wheel assets in the existing architecture matrix."""
    names = set()
    for system in ("linux", "darwin", "windows"):
        for arch in ("amd64", "arm64"):
            ext = ".exe" if system == "windows" else ""
            for command in ("gowkhtmltopdf", "gowkhtmltoimage"):
                names.add(f"{command}_{version}_{system}_{arch}{ext}")
    names.update(
        {
            f"gowkhtmltopdf_{version}_wasm.wasm",
            f"wasm_exec_{version}.js",
            f"wasm_sample_{version}.html",
            f"wasm_manifest_{version}.json",
            f"gowkhtmltopdf-{python_version}.tar.gz",
        }
    )
    return names


def validate_assets(directory, version, python_version=None):
    python_version = python_version or version
    directory = Path(directory)
    paths = list(directory.iterdir())
    if any(not path.is_file() or path.is_symlink() for path in paths):
        raise ValueError("Release assets must be regular files")
    if any(path.stat().st_size == 0 for path in paths):
        raise ValueError("Release assets must not be empty")

    files = {path.name for path in paths}
    fixed = expected_files(version, python_version)
    missing = fixed - files
    if missing:
        raise ValueError(f"Missing release assets: {sorted(missing)}")
    wheels = {name for name in files if name.endswith(".whl")}
    if len(wheels) != len(WHEEL_PLATFORMS):
        raise ValueError(f"Expected four wheels, found {len(wheels)}")
    extra = files - fixed - wheels
    if extra:
        raise ValueError(f"Unexpected release assets: {sorted(extra)}")

    for platform, (tag, suffix, extension) in WHEEL_PLATFORMS.items():
        matches = [name for name in wheels if tag in name and name.endswith(suffix)]
        if len(matches) != 1:
            raise ValueError(f"Expected one wheel for {platform}, found {matches}")
        name = matches[0]
        if not name.startswith(f"gowkhtmltopdf-{python_version}-py3-none-"):
            raise ValueError(f"Wrong wheel name/version: {name}")
        with ZipFile(directory / name) as archive:
            entries = archive.namelist()
            metadata = [entry for entry in entries if entry.endswith(".dist-info/METADATA")]
            if len(metadata) != 1:
                raise ValueError(f"Expected one METADATA entry in {name}")
            info = Parser().parsestr(archive.read(metadata[0]).decode("utf-8"))
            if info["Name"] != "gowkhtmltopdf" or info["Version"] != python_version:
                raise ValueError(f"Wrong package metadata in {name}")
            library = f"gowkhtmltopdf/libgowkhtmltopdf{extension}"
            if library not in entries or archive.getinfo(library).file_size == 0:
                raise ValueError(f"Missing shared library in {name}")
    return len(files)


def main():
    if len(sys.argv) not in (3, 4):
        raise ValueError("usage: check_release_assets.py <directory> <version> [python-version]")
    count = validate_assets(*sys.argv[1:])
    print(f"Release bundle complete: {count} assets")


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError) as exc:
        print(exc, file=sys.stderr)
        sys.exit(1)
