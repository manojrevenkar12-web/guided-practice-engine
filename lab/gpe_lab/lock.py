"""The held-out run happens once. The lock records hashes of the held-out report and of every file that decides
behaviour (engine sources, configs, the simulation); CI fails if any of them change afterwards."""
from __future__ import annotations

import hashlib
import json
from datetime import UTC, datetime
from pathlib import Path

from gpe_lab.paths import CONFIG, REPORTS, ROOT

LOCK = REPORTS / "heldout.lock"


def decision_files() -> list[Path]:
    svc = ROOT / "service"
    go = sorted(p for p in svc.rglob("*.go") if not p.name.endswith("_test.go"))
    lab = ROOT / "lab" / "gpe_lab"
    return [CONFIG / "engine.json", CONFIG / "models.json", CONFIG / "routing.json", CONFIG / "world.yml", CONFIG / "evals.yml",
            *go, lab / "world.py", lab / "sim.py", lab / "study.py", lab / "ab.py"]


def _rel(p: Path) -> str:
    return str(p.relative_to(ROOT))


def _sha(p: Path) -> str:
    return hashlib.sha256(p.read_bytes()).hexdigest()


def write() -> dict:
    lock = {"locked_at": datetime.now(UTC).isoformat(timespec="seconds"), "report": _sha(REPORTS / "heldout.json"),
            "decision_files": {_rel(p): _sha(p) for p in decision_files()}}
    LOCK.write_text(json.dumps(lock, indent=1) + "\n", encoding="utf-8")
    return lock


def check() -> list[str]:
    if not LOCK.exists():
        return []
    lock = json.loads(LOCK.read_text(encoding="utf-8"))
    out = []
    if _sha(REPORTS / "heldout.json") != lock["report"]:
        out.append("reports/heldout.json changed after the held-out run")
    for rel, h in lock["decision_files"].items():
        p = ROOT / rel
        if not p.exists() or _sha(p) != h:
            out.append(f"{rel} changed after the held-out run")
    for extra in sorted({_rel(p) for p in decision_files()} - set(lock["decision_files"])):
        out.append(f"{extra} was added after the held-out run")
    return out
