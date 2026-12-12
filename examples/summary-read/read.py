"""Read one published Monitor summary in a disposable Compose project."""

import argparse
import hashlib
import json
import os
from datetime import datetime
from pathlib import Path
import subprocess
import tempfile
import uuid

HERE = Path(__file__).resolve().parent
FIXTURE = "internal/evidence/testdata/evidence"
TREE = "8eb4c283bf5ed0799243928c28475405892a49a1"
SNAPSHOT = "2026-12-06T21-45-43Z"
GENERATED = "2026-12-06T21:45:43Z"
DIGEST = "397cc0b95dac73542cdd4f55dae5f5c1a8ff6c2d277056f18283e11e3e849900"


def check(raw, empty):
    body, separator, status = raw.rpartition(b"\nHTTP ")
    if not separator or status.strip() != b"200":
        raise ValueError("Expected an HTTP 200 response from Monitor")
    doc = json.loads(body)
    if doc["schema"] != "backbar.monitor.api/1":
        raise ValueError("Unexpected API schema")
    served = datetime.fromisoformat(doc["served_at"].replace("Z", "+00:00"))
    snap = doc["snapshot"]
    fresh = snap["freshness"]
    age = fresh["age_seconds"]
    if empty:
        if (fresh["state"] != "unavailable" or age is not None
                or snap["id"] is not None or doc["data"] is not None):
            raise ValueError("Expected an unavailable snapshot without data")
        return "HTTP 200, unavailable. No measurements."
    if snap["id"] != SNAPSHOT or fresh["generated_at"] != GENERATED:
        raise ValueError("Unexpected fixture snapshot")
    elapsed = (served - datetime.fromisoformat(GENERATED.replace("Z", "+00:00"))).total_seconds()
    # Monitor judges expiry before reporting whole seconds. This fixture
    # starts on a whole second, so its reported age and elapsed time agree.
    if (fresh["state"] != "stale" or fresh["stale_after_seconds"] != 90
            or type(age) is not int or age < 90 or elapsed != age):
        raise ValueError("Expected stale evidence. Check the provider clock and fixture.")
    payload = json.dumps(doc["data"], sort_keys=True, separators=(",", ":")).encode()
    if hashlib.sha256(payload).hexdigest() != DIGEST:
        raise ValueError("Summary differs from the committed example")
    return f"HTTP 200, stale. Fixture data matches. Age {age} seconds."


def prepare(directory):
    # Use only the tracked test tree, even if the working copy has other files.
    tree = subprocess.check_output(
        ["git", "rev-parse", "HEAD:" + FIXTURE], cwd=HERE.parents[1], text=True
    ).strip()
    if tree != TREE:
        raise ValueError("Fixture changed. Review the test inputs before running.")
    archive = subprocess.check_output(["git", "archive", tree], cwd=HERE.parents[1])
    subprocess.run(["tar", "-xf", "-", "-C", directory], input=archive, check=True)
    if not (directory / "current" / "summary.json").is_file():
        raise ValueError("No summary in the exported fixture")
    for file in directory.rglob("*"):
        if not file.is_symlink():
            file.chmod(0o755 if file.is_dir() else 0o644)


def run(empty):
    project = "summary-" + uuid.uuid4().hex
    compose = ["docker", "compose", "-f", str(HERE / "compose.yaml"), "-p", project]
    with tempfile.TemporaryDirectory() as tmp:
        fixture = Path(tmp).resolve() / "evidence"
        fixture.mkdir()
        fixture.chmod(0o755)
        if not empty:
            prepare(fixture)
        env = dict(os.environ, FIXTURE_DIR=str(fixture))
        subprocess.run(compose + ["config", "-q"], env=env, check=True)
        print("Local project", project, flush=True)
        try:
            subprocess.run(compose + ["up", "-d", "--no-build", "--pull", "never", "monitor"],
                           env=env, check=True)
            raw = subprocess.check_output(
                compose + ["run", "--rm", "-T", "--no-deps", "--pull", "never", "reader"],
                env=env)
            return check(raw, empty)
        finally:
            subprocess.run(compose + ["down", "--timeout", "4"], env=env, check=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--empty", action="store_true", help="Check an empty evidence directory")
    try:
        print(run(parser.parse_args().empty))
    except (ValueError, KeyError, OSError, TypeError, subprocess.CalledProcessError) as exc:
        raise SystemExit(f"Summary check failed. {exc}") from exc
