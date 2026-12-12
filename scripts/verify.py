#!/usr/bin/env python3
"""Check formatting, tests, lifecycle rules and generated sources.

Runs on Windows, Linux and macOS with Python 3.9 or later and only the
standard library. Use `task verify`, or run it directly from any directory:

    python3 scripts/verify.py [--full]
"""

from __future__ import annotations

import argparse
import ast
import hashlib
import os
import shutil
import subprocess
import sys
from pathlib import Path

MIN_PYTHON = (3, 9)
ROOT = Path(__file__).resolve().parent.parent
CROSS_TARGETS = (("windows", "amd64"), ("linux", "amd64"), ("darwin", "arm64"))


class CheckFailed(Exception):
    pass


def tool(name: str) -> str:
    path = shutil.which(name)
    if path is None:
        raise CheckFailed(f"{name} was not found on PATH")
    return path


def run(*args: str, env: dict[str, str] | None = None, capture: bool = False) -> str:
    command = [tool(args[0]), *args[1:]]
    result = subprocess.run(
        command,
        cwd=ROOT,
        env=env,
        stdout=subprocess.PIPE if capture else None,
        text=capture,
    )
    if result.returncode != 0:
        raise CheckFailed(f"{' '.join(args)} exited with status {result.returncode}")
    return result.stdout if capture else ""


def check_python_scripts() -> None:
    # CI runs a newer Python, so parse with the oldest supported grammar.
    for script in sorted((ROOT / "scripts").glob("*.py")):
        source = script.read_text(encoding="utf-8")
        try:
            ast.parse(source, str(script), feature_version=MIN_PYTHON)
        except SyntaxError as err:
            raise CheckFailed(f"{script.relative_to(ROOT)}: {err}") from err


def check_gofmt() -> None:
    # gofmt walks directories itself. Passing 2,000+ icon paths exceeds Windows' limit.
    names = sorted(p.name for p in ROOT.glob("*.go") if p.is_file())
    unformatted = run("gofmt", "-l", *names, "ui", "icons", "internal", "examples", capture=True)
    if unformatted.strip():
        raise CheckFailed(f"gofmt required:\n{unformatted.rstrip()}")


def generated_fingerprint() -> dict[str, str]:
    # Key by file name as well as content, so additions and removals also fail.
    files = [p for p in (ROOT / "icons" / "lucide").glob("*.go") if p.is_file()]
    files.extend([ROOT / "ui/palette_gen.go", ROOT / "internal/showcase/field_types_gen.go"])
    return {
        p.relative_to(ROOT).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
        for p in files if p.is_file()
    }


def check_generated() -> None:
    before = generated_fingerprint()
    run("go", "generate", "./...")
    after = generated_fingerprint()
    drift = sorted(name for name in before.keys() | after.keys() if before.get(name) != after.get(name))
    if drift:
        listing = "\n".join(f"  {name}" for name in drift)
        raise CheckFailed(f"Generated sources changed; regenerate and include the updated files:\n{listing}")


def cross_build() -> None:
    for goos, goarch in CROSS_TARGETS:
        run("go", "build", "./...", env={**os.environ, "GOOS": goos, "GOARCH": goarch})
        print(f"Built {goos}/{goarch} with CGO_ENABLED=0", flush=True)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--full", action="store_true", help="rerun all tests and build every CI target")
    args = parser.parse_args()
    if sys.version_info < MIN_PYTHON:
        print("Python {}.{} or later is required.".format(*MIN_PYTHON), file=sys.stderr)
        return 1
    os.environ["CGO_ENABLED"] = "0"
    os.environ.pop("GOOS", None)
    os.environ.pop("GOARCH", None)
    try:
        check_python_scripts()
        check_gofmt()
        flags = ["-count=1"] if args.full else []
        run("go", "test", "-vet=all", *flags, "./...")
        run("go", "tool", "mygo", "vet", ".")
        check_generated()
        if args.full:
            cross_build()
    except CheckFailed as err:
        print(err, file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        return 130
    return 0


if __name__ == "__main__":
    sys.exit(main())
