"""Runs every design and the A/B test on a set of seeds and writes reports/{dev,heldout}.json."""
from __future__ import annotations

import json
from concurrent.futures import ProcessPoolExecutor
from datetime import UTC, datetime
from statistics import mean

import numpy as np

from gpe_lab import ab as abm
from gpe_lab.bridge import build
from gpe_lab.paths import CONFIG, REPORTS, world
from gpe_lab.sim import run, summarise

LABELS = {
    "status_quo": "Generic quiz: random course topic, fixed difficulty, one mid model, unchecked",
    "guided": "Guided practice: exam planner, mastery tracing, routed models, checked steps, Socratic guard",
    "guided_no_check": "Guided practice without the step checker",
    "weakest_first": "Guided practice that drills the weakest topic, ignoring the exam",
}


def _job(args):
    cfg, seed, design, ab = args
    return run(cfg, seed, design, ab)


def analyse_ab(rows: list[dict], cfg: dict) -> dict:
    t = [r for r in rows if r["arm"] == "guided"]
    c = [r for r in rows if r["arm"] == "status_quo"]

    def arr(rs, k):
        return np.array([float(r[k]) for r in rs])

    # CUPED covariate for exam score: accuracy in the pre-period, the only skill signal a real service has before the split
    seen = [r["acc_pre"] for r in rows if r["answered_pre"]]
    fill = float(np.mean(seen)) if seen else 0.0
    for r in rows:
        r["acc_pre_filled"] = r["acc_pre"] if r["answered_pre"] else fill

    out = {
        "exam_score": abm.compare(arr(t, "score"), arr(c, "score"), arr(t, "acc_pre_filled"), arr(c, "acc_pre_filled")),
        "sessions": abm.compare(arr(t, "sessions"), arr(c, "sessions"), arr(t, "sessions_pre"), arr(c, "sessions_pre")),
        "d7_retention": abm.compare(arr(t, "d7"), arr(c, "d7"), arr(t, "sessions_pre"), arr(c, "sessions_pre")),
        "w3_retention": abm.compare(arr(t, "w3"), arr(c, "w3"), arr(t, "sessions_pre"), arr(c, "sessions_pre")),
    }
    sd = float(np.std(abm.cuped(arr(t + c, "score"), arr(t + c, "acc_pre_filled"))))
    out["students_per_arm_for_1pt_score"] = abm.sample_size(sd, 1.0)
    sd_raw = float(np.std(arr(t + c, "score")))
    out["students_per_arm_for_1pt_score_without_cuped"] = abm.sample_size(sd_raw, 1.0)
    return out


def routing_summary() -> dict:
    rf = json.loads((CONFIG / "routing.json").read_text())
    stats, policy, esc, retries = rf["stats"], rf["policy"], rf["escalate"], rf["rule"]["retries"]
    by = {(s["model"], s["topic"]): s for s in stats}
    topics = sorted({s["topic"] for s in stats})
    models = sorted({s["model"] for s in stats})

    def exp_cost(s, e):
        c, p_fail = 0.0, 1.0
        for a in range(retries + 1):
            m = s if a < 2 else e
            c += p_fail * m["cost_per_call"]
            p_fail *= 1 - m["first_pass"]
        return c

    def policy_cost(pick):
        return mean(exp_cost(by[(pick(t), t)], by[(esc, t)]) for t in topics)

    single = {m: policy_cost(lambda t, m=m: m) for m in models}
    return {"policy": policy, "escalate": esc, "routed_cost_per_help": policy_cost(lambda t: policy[t]), "single_model_cost_per_help": single,
            "first_pass": {m: mean(by[(m, t)]["first_pass"] for t in topics) for m in models},
            "uncaught": {m: mean(by[(m, t)]["uncaught"] for t in topics) for m in models},
            "table": [{"topic": t, "model": policy[t], "first_pass": by[(policy[t], t)]["first_pass"], "cost_per_call": by[(policy[t], t)]["cost_per_call"]}
                      for t in topics]}


def run_set(which: str, workers: int = 2) -> dict:
    cfg = world()
    seeds = cfg[f"{which}_seeds"]
    build()
    jobs = [(cfg, s, d, False) for s in seeds for d in cfg["designs"]] + [(cfg, s, None, True) for s in seeds]
    with ProcessPoolExecutor(max_workers=workers) as ex:
        results = list(ex.map(_job, jobs))
    per = {d: [] for d in cfg["designs"]}
    abs_ = []
    for res in results:
        if res["ab"]:
            abs_.append({"seed": res["seed"], **analyse_ab(res["rows"], cfg)})
        else:
            per[res["design"]].append({"seed": res["seed"], **summarise(res["rows"])})
    summary = {}
    for d, rs in per.items():
        keys = [k for k in rs[0] if k != "seed"]
        summary[d] = {k: mean(r[k] for r in rs) for k in keys}
        summary[d]["label"] = LABELS[d]
        summary[d]["by_course"] = {}
    # per-course exam score for the main comparison
    for res in results:
        if res["ab"]:
            continue
        for course in cfg["courses"]:
            rows = [r for r in res["rows"] if r["course"] == course]
            summary[res["design"]]["by_course"].setdefault(course, []).append(mean(r["score"] for r in rows))
    for d in summary:
        summary[d]["by_course"] = {c: mean(v) for c, v in summary[d]["by_course"].items()}
    pooled = {}
    for metric in ["exam_score", "sessions", "d7_retention", "w3_retention"]:
        diffs = [a[metric]["diff"] for a in abs_]
        ses = [a[metric]["se"] for a in abs_]
        w = [1 / s ** 2 for s in ses]
        est = sum(d * wi for d, wi in zip(diffs, w, strict=True)) / sum(w)
        se = (1 / sum(w)) ** 0.5
        pooled[metric] = {"diff": est, "ci": [est - 1.96 * se, est + 1.96 * se], "control": mean(a[metric]["control"] for a in abs_),
                          "variance_reduction": mean(a[metric]["variance_reduction"] for a in abs_),
                          "seeds_significant": sum(a[metric]["p"] < 0.05 for a in abs_)}
    ab_out = {"per_seed": abs_, "pooled": pooled,
              "students_per_arm_for_1pt_score": mean(a["students_per_arm_for_1pt_score"] for a in abs_),
              "students_per_arm_for_1pt_score_without_cuped": mean(a["students_per_arm_for_1pt_score_without_cuped"] for a in abs_)}
    out = {"set": which, "seeds": seeds, "students_per_seed": cfg["students"], "designs": cfg["designs"], "labels": LABELS,
           "summary": summary, "per_seed": per, "ab": ab_out, "routing": routing_summary(),
           "run_at": datetime.now(UTC).isoformat(timespec="seconds")}
    REPORTS.mkdir(parents=True, exist_ok=True)
    (REPORTS / f"{which}.json").write_text(json.dumps(out, indent=1) + "\n", encoding="utf-8")
    return out
