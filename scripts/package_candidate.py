#!/usr/bin/env python3
"""Create a deterministic local candidate bundle without publishing it."""

import gzip
import hashlib
import io
import os
import platform
import subprocess
import tarfile
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
FILES = {
    "localops": "bin/localops",
    "LICENSE": "LICENSE",
    "THIRD_PARTY_NOTICES.txt": "THIRD_PARTY_NOTICES.txt",
    "README.md": "README.md",
    "INSTALLATION.md": "docs/INSTALLATION.md",
    "SECURITY.md": "SECURITY.md",
    "CHANGELOG.md": "CHANGELOG.md",
    "localops.service": "packaging/localops.service",
    "config.example.toml": "packaging/config.example.toml",
}


def git(*args: str) -> str:
    return subprocess.check_output(["git", *args], cwd=ROOT, text=True).strip()


def main() -> None:
    if git("status", "--porcelain", "--untracked-files=no"):
        raise SystemExit("commit tracked changes before packaging a candidate")
    arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
    if platform.system() != "Linux" or arch is None:
        raise SystemExit("candidate packaging supports Linux amd64/arm64 hosts")
    revision = git("rev-parse", "--short=12", "HEAD")
    epoch = int(git("log", "-1", "--format=%ct"))
    name = f"localops-{revision}-linux-{arch}"
    output = ROOT / "dist" / f"{name}.tar.gz"
    output.parent.mkdir(exist_ok=True)
    with output.open("wb") as raw, gzip.GzipFile(fileobj=raw, mode="wb", filename="", mtime=0) as compressed:
        with tarfile.open(fileobj=compressed, mode="w", format=tarfile.PAX_FORMAT) as archive:
            for destination, source in sorted(FILES.items()):
                data = (ROOT / source).read_bytes()
                entry = tarfile.TarInfo(f"{name}/{destination}")
                entry.size = len(data)
                entry.mode = 0o755 if destination == "localops" else 0o644
                entry.mtime = epoch
                entry.uid = entry.gid = 0
                entry.uname = entry.gname = "root"
                archive.addfile(entry, io.BytesIO(data))
    digest = hashlib.sha256(output.read_bytes()).hexdigest()
    checksum = output.with_suffix(output.suffix + ".sha256")
    checksum.write_text(f"{digest}  {output.name}\n")
    os.chmod(output, 0o644)
    os.chmod(checksum, 0o644)
    print(f"{output.relative_to(ROOT)}: {digest}")


if __name__ == "__main__":
    main()
