#!/usr/bin/env python3
"""Run the pcm-lint CLI acceptance suite against one executable.

Usage: python3 run_acceptance.py --exe /path/to/pcm-lint [--manifest manifest.json]
                                  [--expect-version dev]

Stages fixtures into a temporary run directory, executes each manifest case,
and compares exit status, stdout, and stderr exactly. Prints one PASS/FAIL
line per case in the recorded verification-log format, then a summary.
Exits 0 only when every case passes.
"""
import argparse
import hashlib
import json
import os
import pathlib
import platform
import shutil
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
WINDOWS = sys.platform == "win32"


def placeholder_substitutions(run_dir: str, version: str) -> dict:
    return {"{run_dir}": run_dir, "{p}": os.sep, "{version}": version}


def substitute(text: str, subs: dict) -> str:
    for key, value in subs.items():
        text = text.replace(key, value)
    return text


def stage_run_dir(manifest_dir: pathlib.Path, case: dict, run_dir: pathlib.Path) -> None:
    fixtures = manifest_dir / "fixtures"
    shutil.copytree(fixtures, run_dir, dirs_exist_ok=True,
                    ignore=shutil.ignore_patterns("missing", "added"))
    stage = case.get("stage")
    if stage:
        for item in (fixtures / stage).iterdir():
            shutil.copy2(item, run_dir / item.name)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--exe", required=True)
    parser.add_argument("--manifest", default=str(HERE / "manifest.json"))
    # The version the executable reports: its release tag, or dev unstamped.
    parser.add_argument("--expect-version", default="dev")
    options = parser.parse_args()

    exe = pathlib.Path(options.exe).resolve()
    manifest = json.loads(pathlib.Path(options.manifest).read_text(encoding="utf-8-sig"))

    passed = 0
    failures = 0
    with tempfile.TemporaryDirectory(prefix="pcm-accept-") as workdir:
        run_dir = (pathlib.Path(workdir) / "run").resolve()
        for case in manifest["cases"]:
            shutil.rmtree(run_dir, ignore_errors=True)
            run_dir.mkdir()
            stage_run_dir(HERE, case, run_dir)
            subs = placeholder_substitutions(str(run_dir), options.expect_version)
            args = [substitute(a, subs) for a in case["args"]]
            result = subprocess.run([str(exe)] + args, capture_output=True, cwd=run_dir)
            actual = {
                "exit": result.returncode,
                "stdout": result.stdout.decode("utf-8"),
                "stderr": result.stderr.decode("utf-8"),
            }
            expected = dict(case["expect"])
            override = case.get("expect_windows" if WINDOWS else "expect_linux")
            if override:
                expected.update(override)
            expected = {k: substitute(v, subs) if isinstance(v, str) else v
                        for k, v in expected.items()}

            if actual == expected:
                passed += 1
                print(f"PASS {case['name']}: exit {actual['exit']}, "
                      f"stdout {actual['stdout']!r}, stderr {actual['stderr']!r}")
            else:
                failures += 1
                print(f"FAIL {case['name']}:", file=sys.stderr)
                for key in ("exit", "stdout", "stderr"):
                    if actual[key] != expected[key]:
                        print(f"  {key}: expected {expected[key]!r}", file=sys.stderr)
                        print(f"  {key}: actual   {actual[key]!r}", file=sys.stderr)

    digest = hashlib.sha256(exe.read_bytes()).hexdigest()
    print(f"{platform.system()} {platform.release()} "
          f"uid={os.getuid() if hasattr(os, 'getuid') else 'n/a'}")
    print(f"SHA-256: {digest}")
    print(f"Passed {passed} CLI cases.")
    if failures:
        print(f"FAILED {failures} CLI cases.", file=sys.stderr)
        print("FINAL PCM LINT ACCEPTANCE: FAIL", file=sys.stderr)
        return 1
    print("FINAL PCM LINT ACCEPTANCE: PASS")
    return 0


if __name__ == "__main__":
    sys.exit(main())
