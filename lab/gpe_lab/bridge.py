"""Talks to the Go engine (`gpe batch`) over a pipe: one JSON line per simulated day, one line back."""
from __future__ import annotations

import json
import subprocess
from pathlib import Path

from gpe_lab.paths import CONFIG, GPE_BIN, ROOT


def build() -> Path:
    """Build the engine binary if it is missing or older than the Go sources."""
    src = ROOT / "service"
    newest = max(p.stat().st_mtime for p in src.rglob("*.go"))
    if not GPE_BIN.exists() or GPE_BIN.stat().st_mtime < newest:
        GPE_BIN.parent.mkdir(parents=True, exist_ok=True)
        subprocess.run(["go", "build", "-o", str(GPE_BIN), "./cmd/gpe"], cwd=src, check=True)
    return GPE_BIN


class Engine:
    def __init__(self, seed: int):
        self.p = subprocess.Popen([str(build()), "batch", "-config", str(CONFIG), "-seed", str(seed)],
                                  stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1 << 20)

    def day(self, day: int, students: list[dict]) -> dict[str, list[dict]]:
        assert self.p.stdin and self.p.stdout
        self.p.stdin.write(json.dumps({"day": day, "students": students}) + "\n")
        self.p.stdin.flush()
        line = self.p.stdout.readline()
        if not line:
            raise RuntimeError(f"engine stopped (exit {self.p.poll()})")
        out = json.loads(line)
        return {s["id"]: s.get("items") or [] for s in out["students"]}

    def close(self) -> None:
        if self.p.stdin:
            self.p.stdin.close()
        self.p.wait(timeout=30)

    def __enter__(self):
        return self

    def __exit__(self, *exc):
        self.close()
