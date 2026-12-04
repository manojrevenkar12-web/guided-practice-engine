"""Simulated students with a true skill per topic that the engine never sees. Each student has their own random streams,
so the same student makes the same choices under every design until the design changes what happens to them."""
from __future__ import annotations

import math
import random
from dataclasses import dataclass, field


def sigmoid(z: float) -> float:
    return 1 / (1 + math.exp(-z))


@dataclass
class Student:
    id: str
    course: str
    topics: list[str]
    weights: dict[str, float]
    exam_day: int
    skill: dict[str, float]
    floor: dict[str, float]
    base_open: float
    items: int
    rng: random.Random
    motivation: float = 1.0
    churned: bool = False
    last_practised: dict[str, int] = field(default_factory=dict)
    pending: list[dict] = field(default_factory=list)
    pending_day: int = 0
    log: dict = field(default_factory=lambda: {"sessions_pre": 0, "correct_pre": 0, "answered_pre": 0, "sessions": 0, "days_active": set(),
                                              "help_used": 0, "wrong_help_seen": 0, "wrong_reason_seen": 0, "leaks_seen": 0,
                                              "leaks_blocked": 0, "copied": 0, "cost_usd": 0.0, "calls": 0, "fallbacks": 0,
                                              "latency_ms": 0.0, "items": 0, "correct": 0, "churn_day": None})


def make_students(cfg: dict, seed: int) -> list[Student]:
    r = random.Random(seed)
    names = list(cfg["courses"])
    out = []
    for i in range(cfg["students"]):
        sr = random.Random(r.getrandbits(64))
        course = sr.choices(names, weights=cfg["course_share"])[0]
        c = cfg["courses"][course]
        ability = sr.gauss(0, 1)
        skill: dict[str, float] = {}
        for t in c["topics"]:
            s = sigmoid(0.9 * ability + cfg["topic_offset"][t] + sr.gauss(0, 0.6))
            for q in cfg["prereqs"].get(t, []):
                if q in skill:
                    s = min(s, skill[q] + 0.25)
            skill[t] = s
        lo, hi = cfg["exam_day"]
        a, b = cfg["engagement"]["base_open"]
        out.append(Student(id=f"s{seed}-{i}", course=course, topics=list(c["topics"]), weights=dict(zip(c["topics"], c["weights"], strict=True)),
                           exam_day=sr.randint(lo, hi), skill=skill, floor={t: v * 0.6 for t, v in skill.items()},
                           base_open=sr.betavariate(a, b), items=sr.randint(*cfg["engagement"]["items"]), rng=sr))
    return out


def p_correct(cfg: dict, skill: float, d: float) -> float:
    a = cfg["answer"]
    return a["guess"] + (1 - a["guess"]) * sigmoid(a["slope"] * (skill - d))


def exam_score(cfg: dict, s: Student) -> float:
    d = cfg["exam"]["difficulty"]
    return 100 * sum(w * sigmoid(cfg["answer"]["slope"] * (s.skill[t] - d)) for t, w in s.weights.items())
