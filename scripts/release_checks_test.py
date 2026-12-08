#!/usr/bin/env python3
"""Targeted release-helper tests; no Go builds or converter execution."""

import re
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path
from zipfile import ZipFile

from check_release_assets import expected_files, validate_assets


ROOT = Path(__file__).resolve().parent.parent
VERSION_FILES = {
    "internal/cli/help.go": 'var Version = "{version}" // release stamp\n',
    "bindings/c/include/gowkhtmltopdf.h": '#define GOWKHTMLTOPDF_VERSION "{version}"\n',
    "bindings/python/pyproject.toml": 'version = "{version}"\n',
    "bindings/python/src/gowkhtmltopdf/__init__.py": '__version__ = "{version}"\n',
}
WHEELS = {
    "manylinux_2_28_x86_64": ".so",
    "manylinux_2_28_aarch64": ".so",
    "macosx_11_0_arm64": ".dylib",
    "win_amd64": ".dll",
}


class ReleaseChecksTest(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.directory = Path(self.temporary.name)

    def test_release_keeps_only_build_and_package_jobs(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text()
        jobs = workflow.split("\njobs:\n", 1)[1]
        self.assertEqual(
            set(re.findall(r"^  ([a-z][a-z-]+):$", jobs, re.MULTILINE)),
            {"validate", "build-native", "build-wheels", "sdist", "assemble", "publish"},
        )
        self.assertNotIn("uses: ./.github/workflows/ci.yml", workflow)
        self.assertNotRegex(
            workflow, r"make (?:test(?:-race)?|golden|lint|claim-scan|wasm-test)\b"
        )
        assemble = jobs.split("\n  assemble:\n", 1)[1].split("\n  publish:\n", 1)[0]
        self.assertIn("needs: [validate, build-native, build-wheels, sdist]", assemble)
        self.assertIn("test \"${got}\" = \"${VERSION}\"", workflow)
        self.assertIn("assert g.abi_version() == 1", workflow)
        self.assertIn("assert g.convert_html_to_pdf", workflow)
        self.assertIn("python3 -m twine check --strict", workflow)
        self.assertIn("sha256sum --check SHA256SUMS", workflow)

    def test_build_toolchains_follow_go_mod(self):
        module = (ROOT / "go.mod").read_text()
        minimum = re.search(r"(?m)^go (\S+)$", module).group(1)
        self.assertRegex(minimum, r"^\d+\.\d+\.\d+$")
        toolchain = re.search(r"(?m)^toolchain go(\S+)$", module)
        if toolchain:
            self.assertEqual(minimum, toolchain.group(1))
        makefile = (ROOT / "Makefile").read_text()
        self.assertIn("PROJECT_GO_TOOLCHAIN := go$(shell sed -n 's/^go //p' go.mod)", makefile)
        self.assertIn("export GOTOOLCHAIN ?= $(PROJECT_GO_TOOLCHAIN)", makefile)
        for name in ("ci.yml", "release.yml"):
            with self.subTest(workflow=name):
                workflow = (ROOT / ".github/workflows" / name).read_text()
                count = workflow.count("uses: actions/setup-go@")
                self.assertGreater(count, 0)
                self.assertEqual(workflow.count("go-version-file: go.mod"), count)
                self.assertNotRegex(workflow, r"(?m)^\s+go-version:")
        wheels = (ROOT / "bindings/python/pyproject.toml").read_text()
        self.assertIn('GOVERSION="$(sed -n \'s/^go //p\' "$ROOT/go.mod")"', wheels)
        self.assertIn("go${GOVERSION}.linux-${GOPLAT}.tar.gz", wheels)

    def make_bundle(self, version="0.3.0", python_version=None):
        python_version = python_version or version
        for name in expected_files(version, python_version):
            (self.directory / name).write_bytes(b"fixture")
        for platform, extension in WHEELS.items():
            path = self.directory / f"gowkhtmltopdf-{python_version}-py3-none-{platform}.whl"
            with ZipFile(path, "w") as archive:
                archive.writestr(
                    f"gowkhtmltopdf-{python_version}.dist-info/METADATA",
                    f"Name: gowkhtmltopdf\nVersion: {python_version}\n",
                )
                archive.writestr(f"gowkhtmltopdf/libgowkhtmltopdf{extension}", b"fixture")

    def test_complete_bundle(self):
        self.make_bundle()
        self.assertEqual(validate_assets(self.directory, "0.3.0"), 21)

    def test_normalized_prerelease(self):
        self.make_bundle("0.3.0-rc.1", "0.3.0rc1")
        self.assertEqual(validate_assets(self.directory, "0.3.0-rc.1", "0.3.0rc1"), 21)

    def test_missing_native_binary(self):
        self.make_bundle()
        (self.directory / "gowkhtmltopdf_0.3.0_linux_arm64").unlink()
        with self.assertRaisesRegex(ValueError, "Missing release assets"):
            validate_assets(self.directory, "0.3.0")

    def test_missing_wheel(self):
        self.make_bundle()
        next(self.directory.glob("*win_amd64.whl")).unlink()
        with self.assertRaisesRegex(ValueError, "Expected four wheels"):
            validate_assets(self.directory, "0.3.0")

    def test_wrong_wheel_architecture(self):
        self.make_bundle()
        wheel = next(self.directory.glob("*win_amd64.whl"))
        wheel.rename(wheel.with_name(wheel.name.replace("win_amd64", "win_arm64")))
        with self.assertRaisesRegex(ValueError, "Expected one wheel for Windows"):
            validate_assets(self.directory, "0.3.0")

    def test_wrong_package_version(self):
        self.make_bundle()
        with ZipFile(next(self.directory.glob("*win_amd64.whl")), "w") as archive:
            archive.writestr("gowkhtmltopdf.dist-info/METADATA", "Name: gowkhtmltopdf\nVersion: 0.2.6\n")
        with self.assertRaisesRegex(ValueError, "Wrong package metadata"):
            validate_assets(self.directory, "0.3.0")

    def test_missing_shared_library(self):
        self.make_bundle()
        with ZipFile(next(self.directory.glob("*win_amd64.whl")), "w") as archive:
            archive.writestr("gowkhtmltopdf.dist-info/METADATA", "Name: gowkhtmltopdf\nVersion: 0.3.0\n")
        with self.assertRaisesRegex(ValueError, "Missing shared library"):
            validate_assets(self.directory, "0.3.0")

    def test_empty_asset(self):
        self.make_bundle()
        (self.directory / "wasm_exec_0.3.0.js").write_bytes(b"")
        with self.assertRaisesRegex(ValueError, "must not be empty"):
            validate_assets(self.directory, "0.3.0")

    def test_unexpected_asset(self):
        self.make_bundle()
        (self.directory / "old-release.zip").write_bytes(b"fixture")
        with self.assertRaisesRegex(ValueError, "Unexpected release assets"):
            validate_assets(self.directory, "0.3.0")

    def prepare_version_files(self):
        script = self.directory / "scripts/check_versions.sh"
        script.parent.mkdir()
        shutil.copyfile(ROOT / "scripts/check_versions.sh", script)
        (self.directory / "VERSION").write_text("0.3.0\n")
        for name, template in VERSION_FILES.items():
            path = self.directory / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(template.format(version="0.3.0"))
        return script

    def test_aligned_versions(self):
        script = self.prepare_version_files()
        result = subprocess.run(["sh", str(script)], capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_each_stale_version_is_rejected(self):
        script = self.prepare_version_files()
        for name, template in VERSION_FILES.items():
            with self.subTest(file=name):
                path = self.directory / name
                path.write_text(template.format(version="0.2.6"))
                result = subprocess.run(["sh", str(script)], capture_output=True, text=True)
                self.assertNotEqual(result.returncode, 0)
                self.assertIn(name, result.stderr)
                path.write_text(template.format(version="0.3.0"))


if __name__ == "__main__":
    unittest.main()
