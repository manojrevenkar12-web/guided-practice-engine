from __future__ import annotations

import os
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[2]
CONFIG = ROOT / "config"
REPORTS = Path(os.environ.get("GPE_REPORTS", ROOT / "reports"))
WEB_DATA = ROOT / "web" / "public" / "data"
GPE_BIN = Path(os.environ.get("GPE_BIN", ROOT / "bin" / "gpe"))


def world() -> dict:
    return yaml.safe_load((CONFIG / "world.yml").read_text(encoding="utf-8"))


def contract() -> dict:
    return yaml.safe_load((CONFIG / "evals.yml").read_text(encoding="utf-8"))
