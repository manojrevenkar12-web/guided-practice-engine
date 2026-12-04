"""One simulated term: every day, each student may open the app; the engine serves a session; the student answers,
asks for help, learns, forgets and decides whether to come back. The lab, not the engine, owns the truth."""
from __future__ import annotations

import math
from statistics import mean

from gpe_lab.ab import assign
from gpe_lab.bridge import Engine
from gpe_lab.world import Student, exam_score, make_students, p_correct


def learn(cfg: dict, s: Student, topic: str, d: float, scale: float = 1.0) -> float:
    L = cfg["learning"]
    sk = s.skill[topic]
    fit = math.exp(-(((d - sk - L["fit_offset"]) / L["fit_width"]) ** 2))
    ready = 1.0
    for q in cfg["prereqs"].get(topic, []):
        if q in s.skill:
            ready = min(ready, min(1.0, s.skill[q] / L["prereq_ready"]))
    gain = L["rate"] * fit * ready * (1 - sk) * scale
    s.skill[topic] = min(0.999, sk + gain)
    return gain


def forget(cfg: dict, s: Student, day: int) -> None:
    f = cfg["learning"]["forget_per_day"]
    for t in s.topics:
        if s.last_practised.get(t, -999) < day:
            s.skill[t] = s.floor[t] + (s.skill[t] - s.floor[t]) * (1 - f)


class _Sink(dict):
    """Swallows counters during the pre-period so only experiment days are measured."""

    def __missing__(self, k):
        return 0


def session(cfg: dict, s: Student, day: int, items: list[dict], pre: bool) -> None:
    E = cfg["engagement"]
    log = _Sink() if pre else s.log
    L = cfg["learning"]
    r = s.rng
    attempts, right, gained, wrong_help = [], 0, 0.0, 0
    for it in items:
        t, d, h = it["topic"], it["difficulty"], it["help"]
        s.last_practised[t] = day
        asked_first = r.random() < E["ask_first"]
        used_help = False
        if asked_first:
            used_help = True
            b = h["before"]
            if b["leak_shown"]:
                # the hint gave the answer away: the student copies it, learns little, and the engine sees a right answer
                log["leaks_seen"] += 1
                log["copied"] += 1
                gained += learn(cfg, s, t, d, L["copied_gain_share"])
                attempts.append({"topic": t, "difficulty": d, "correct": True})
                right += 1
                log["cost_usd"] += h["cost_usd"]
                log["calls"] += h["calls"]
                log["help_used"] += 1
                continue
            if b["leak_blocked"]:
                log["leaks_blocked"] += 1
            if b["shown_wrong"]:
                wrong_help += 1
        pc = p_correct(cfg, s.skill[t], d) + (0.08 if asked_first and not h["before"]["shown_wrong"] else 0)
        ok = r.random() < min(0.99, pc)
        gained += learn(cfg, s, t, d)
        if not ok:
            used_help = True
            if h["shown_wrong"]:
                wrong_help += 1
                s.skill[t] = max(0.01, s.skill[t] - L["wrong_help_harm"])
            else:
                share = 0.5 if h["shown_wrong_reason"] else 1.0
                gained += learn(cfg, s, t, d, share * L["help_rate"] / L["rate"])
                if h["shown_wrong_reason"]:
                    log["wrong_reason_seen"] += 1
        if used_help:
            log["help_used"] += 1
            log["cost_usd"] += h["cost_usd"]
            log["calls"] += h["calls"]
            log["latency_ms"] += h["latency_ms"]
            log["fallbacks"] += int(h["fallback"])
        right += ok
        attempts.append({"topic": t, "difficulty": d, "correct": ok})
    n = max(1, len(items))
    acc = right / n
    log["wrong_help_seen"] += wrong_help
    if pre:
        s.log["sessions_pre"] += 1
        s.log["correct_pre"] += right
        s.log["answered_pre"] += len(items)
    else:
        s.log["sessions"] += 1
        s.log["days_active"].add(day)
        s.log["items"] += len(items)
        s.log["correct"] += right
    lo, hi = E["productive"]
    if lo <= acc <= hi:
        s.motivation += E["gain_productive"]
    elif acc < 0.35:
        s.motivation -= E["loss_frustrated"]
    elif acc > 0.95:
        s.motivation -= E["loss_bored"]
    s.motivation += 0.5 * gained - E["loss_wrong_help"] * wrong_help
    s.motivation = min(1.6, max(0.2, 0.995 * s.motivation + 0.005))
    s.pending, s.pending_day = attempts, day


def run(cfg: dict, seed: int, design: str | None = None, ab: bool = False) -> dict:
    """Run one term. design: every student on that design; ab: students split by the experiment hash."""
    E = cfg["engagement"]
    students = make_students(cfg, seed)
    arm = {}
    for s in students:
        arm[s.id] = assign(cfg["ab"]["experiment"], s.id, [tuple(a) for a in cfg["ab"]["arms"]]) if ab else design
    start_skill = {s.id: exam_score(cfg, s) for s in students}
    scores: dict[str, float] = {}
    last_day = max(s.exam_day for s in students)
    with Engine(seed) as eng:
        for day in range(-cfg["pre_days"], last_day + 1):
            pre = day < 0
            reqs, active = [], {}
            for s in students:
                if s.churned or s.id in scores:
                    continue
                forget(cfg, s, day)
                if day == s.exam_day:
                    scores[s.id] = exam_score(cfg, s)
                    continue
                urgency = 0 if pre else max(0.0, 1 - (s.exam_day - day) / 21)
                p_open = min(0.95, s.base_open * s.motivation * (1 + E["urgency"] * urgency))
                opens = s.rng.random() < p_open
                if not pre:
                    churn = E["churn_base"] + E["churn_low_motivation"] * max(0.0, 1 - s.motivation)
                    if s.rng.random() < churn:
                        s.churned = True
                        s.log["churn_day"] = day
                        scores[s.id] = None  # scored at exam day from skill below
                        continue
                if opens or s.pending:
                    reqs.append({"id": s.id, "design": "status_quo" if pre else arm[s.id], "attempts": s.pending,
                                 "attempt_day": s.pending_day, "course": s.topics, "exam_day": s.exam_day,
                                 "exam_weights": s.weights, "items": s.items if opens else 0})
                    s.pending = []
                    if opens:
                        active[s.id] = s
            if not reqs:
                continue
            res = eng.day(day, reqs)
            for sid, s in active.items():
                session(cfg, s, day, res.get(sid, []), pre)
    # churned students still sit the exam with whatever they know, decayed to their exam day
    by_id = {s.id: s for s in students}
    for sid, v in list(scores.items()):
        if v is None:
            s = by_id[sid]
            for d in range(s.log["churn_day"], s.exam_day):
                forget(cfg, s, d)
            scores[sid] = exam_score(cfg, s)
    for s in students:
        if s.id not in scores:
            scores[s.id] = exam_score(cfg, s)
    rows = []
    for s in students:
        lg = s.log
        rows.append({"id": s.id, "arm": arm[s.id], "course": s.course, "exam_day": s.exam_day, "score": scores[s.id],
                     "gain": scores[s.id] - start_skill[s.id], "start": start_skill[s.id],
                     "d7": any(7 <= d <= 13 for d in lg["days_active"]),
                     "w3": any(14 <= d <= 20 for d in lg["days_active"]), "sessions": lg["sessions"],
                     "sessions_pre": lg["sessions_pre"], "answered_pre": lg["answered_pre"],
                     "acc_pre": lg["correct_pre"] / lg["answered_pre"] if lg["answered_pre"] else 0.0,
                     "churned": lg["churn_day"] is not None, "help_used": lg["help_used"], "wrong_help_seen": lg["wrong_help_seen"],
                     "wrong_reason_seen": lg["wrong_reason_seen"], "leaks_seen": lg["leaks_seen"], "leaks_blocked": lg["leaks_blocked"],
                     "copied": lg["copied"], "cost_usd": lg["cost_usd"], "calls": lg["calls"], "fallbacks": lg["fallbacks"],
                     "latency_ms": lg["latency_ms"], "items": lg["items"], "accuracy": lg["correct"] / lg["items"] if lg["items"] else None})
    return {"seed": seed, "design": design, "ab": ab, "rows": rows}


def summarise(rows: list[dict]) -> dict:
    n = len(rows)
    help_used = sum(r["help_used"] for r in rows)
    sessions = sum(r["sessions"] for r in rows)
    accs = [r["accuracy"] for r in rows if r["accuracy"] is not None]
    return {
        "students": n,
        "exam_score": mean(r["score"] for r in rows),
        "gain": mean(r["gain"] for r in rows),
        "d7_retention": mean(r["d7"] for r in rows),
        "w3_retention": mean(r["w3"] for r in rows),
        "sessions_per_student": sessions / n,
        "churned": mean(r["churned"] for r in rows),
        "accuracy": mean(accs) if accs else 0.0,
        "help_per_session": help_used / max(1, sessions),
        "wrong_solutions_per_1k_help": 1000 * sum(r["wrong_help_seen"] for r in rows) / max(1, help_used),
        "wrong_reason_per_1k_help": 1000 * sum(r["wrong_reason_seen"] for r in rows) / max(1, help_used),
        "leaks_per_1k_help": 1000 * sum(r["leaks_seen"] for r in rows) / max(1, help_used),
        "leaks_blocked": sum(r["leaks_blocked"] for r in rows),
        "cost_per_1k_help_usd": 1000 * sum(r["cost_usd"] for r in rows) / max(1, help_used),
        "cost_per_student_usd": sum(r["cost_usd"] for r in rows) / n,
        "calls_per_help": sum(r["calls"] for r in rows) / max(1, help_used),
        "fallback_share": sum(r["fallbacks"] for r in rows) / max(1, help_used),
        "latency_ms_per_help": sum(r["latency_ms"] for r in rows) / max(1, help_used),
        "help_used": help_used,
        "sessions": sessions,
    }
