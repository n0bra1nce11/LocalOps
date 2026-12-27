#!/usr/bin/env python3
"""Generate or verify bundled runtime dependency license texts."""

import argparse
import json
import os
import subprocess
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
OUTPUT = ROOT / "THIRD_PARTY_NOTICES.txt"


def objects(stream: str):
    decoder = json.JSONDecoder()
    offset = 0
    while offset < len(stream):
        while offset < len(stream) and stream[offset].isspace():
            offset += 1
        if offset == len(stream):
            break
        item, offset = decoder.raw_decode(stream, offset)
        yield item


def license_files(directory: Path) -> list[Path]:
    files = [
        path for path in directory.iterdir()
        if path.is_file()
        and path.name.lower().startswith(("license", "licence", "copying"))
        and path.name.lower() != "license.docs"
    ]
    return sorted(files, key=lambda path: path.name)


def go_components() -> list[tuple[str, list[Path]]]:
    command = [os.environ.get("LOCALOPS_GO", "go"), "list", "-deps", "-json", "./cmd/localops"]
    output = subprocess.check_output(command, cwd=ROOT, text=True)
    modules = {}
    for package in objects(output):
        module = package.get("Module")
        if module and not module.get("Main"):
            modules[(module["Path"], module["Version"])] = Path(module["Dir"])
    result = []
    for (name, version), directory in sorted(modules.items()):
        files = license_files(directory)
        notice = directory / "NOTICE"
        if notice.is_file():
            files.append(notice)
        if not files:
            raise RuntimeError(f"Go module has no license text: {name}@{version}")
        result.append((f"Go module {name}@{version}", files))
    return result


def resolve_package(name: str, parent: Path) -> Path:
    current = parent
    while current == ROOT / "web" or ROOT / "web" in current.parents:
        candidate = current / "node_modules" / name
        if (candidate / "package.json").is_file():
            return candidate
        current = current.parent
    raise RuntimeError(f"npm package is missing: {name} beneath {parent}")


def npm_components() -> list[tuple[str, list[Path]]]:
    web = ROOT / "web"
    output = subprocess.check_output(["npm", "ls", "--omit=dev", "--all", "--json"], cwd=web, text=True)
    tree = json.loads(output)
    packages = {}

    def visit(dependencies: dict, parent: Path) -> None:
        for name, node in dependencies.items():
            directory = resolve_package(name, parent)
            metadata = json.loads((directory / "package.json").read_text())
            version = node["version"]
            if metadata["version"] != version:
                raise RuntimeError(f"npm version mismatch for {name}: {version}")
            packages[(name, version)] = (directory, metadata.get("license", "unreported"))
            visit(node.get("dependencies", {}), directory)

    visit(tree.get("dependencies", {}), web)
    result = []
    for (name, version), (directory, expression) in sorted(packages.items()):
        files = license_files(directory)
        if name == "victory-vendor":
            files = [ROOT / "third_party" / "victory-vendor-LICENSE.txt"]
        if not files:
            raise RuntimeError(f"npm package has no license text: {name}@{version}")
        result.append((f"npm package {name}@{version} ({expression})", files))
        if name == "victory-vendor":
            # This package vendors D3 sources. Its package-level MIT AND ISC
            # expression omits a BSD-3-Clause vendored component.
            vendor = directory / "lib-vendor"
            for nested in sorted(vendor.iterdir()):
                if nested.is_dir():
                    nested_files = license_files(nested)
                    if not nested_files:
                        raise RuntimeError(f"vendored source has no license: {nested.name}")
                    result.append((f"victory-vendor@{version}/lib-vendor/{nested.name}", nested_files))
            quickselect_notice = ROOT / "third_party" / "victory-vendor-quickselect-NOTICE.txt"
            quickselect_source = vendor / "d3-array" / "src" / "quickselect.js"
            if quickselect_notice.read_text().strip() not in quickselect_source.read_text():
                raise RuntimeError("vendored quickselect attribution changed")
            result.append((f"victory-vendor@{version}/lib-vendor/d3-array/quickselect", [quickselect_notice]))
    return result


def render() -> str:
    components = go_components() + npm_components()
    lines = [
        "LocalOps third-party license and notice texts\n",
        "Generated from the pinned Go runtime import graph and installed npm production dependency tree.\n",
        "The LocalOps project code is GPL-3.0-only; components below retain their own licenses.\n",
        "Victory-vendor's vendored D3 license files are included, including BSD-3-Clause text.\n",
        "\n",
    ]
    for title, files in components:
        for path in files:
            text = path.read_text(encoding="utf-8").rstrip("\n")
            lines.extend((f"===== {title} — {path.name} =====\n", text, "\n\n"))
    return "".join(lines)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="fail if committed notices differ")
    args = parser.parse_args()
    content = render()
    if args.check:
        if not OUTPUT.is_file() or OUTPUT.read_text() != content:
            raise SystemExit("third-party notices are stale; regenerate and review them")
        print("third-party notices match installed runtime dependencies")
    else:
        OUTPUT.write_text(content)
        print(f"wrote {OUTPUT.relative_to(ROOT)} ({len(content.encode())} bytes)")


if __name__ == "__main__":
    main()
