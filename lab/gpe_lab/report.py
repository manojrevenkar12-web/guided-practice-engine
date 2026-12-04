"""Writes README.md (from docs/README.template.md) and web/public/data/report.json from the dev and held-out reports."""
from __future__ import annotations

import json

from gpe_lab.contract import evaluate
from gpe_lab.paths import CONFIG, REPORTS, ROOT, WEB_DATA, contract

NAMES = {"status_quo": "Generic quiz (today)", "guided": "Guided practice", "guided_no_check": "Guided, no step checker",
         "weakest_first": "Weakest topic first"}


def load(name: str):
    p = REPORTS / f"{name}.json"
    return json.loads(p.read_text(encoding="utf-8")) if p.exists() else None


def n(x, d=0):
    return f"{x:,.{d}f}"


def pct(x, d=0):
    return f"{100 * x:.{d}f}%"


def usd(x, d=2):
    return f"${x:,.{d}f}"


def designs_table(r: dict) -> str:
    rows = ["| Design | Exam score | Sessions per student | Week-3 active | Wrong solutions / 1k help | Answers leaked / 1k help | "
            "Cost / 1k help | Latency per help |",
            "|---|---:|---:|---:|---:|---:|---:|---:|"]
    for d in r["designs"]:
        s = r["summary"][d]
        rows.append(f"| {NAMES[d]} | {n(s['exam_score'], 1)} | {n(s['sessions_per_student'], 1)} | {pct(s['w3_retention'], 1)} | "
                    f"{n(s['wrong_solutions_per_1k_help'], 1)} | {n(s['leaks_per_1k_help'], 1)} | {usd(s['cost_per_1k_help_usd'])} | "
                    f"{n(s['latency_ms_per_help'])} ms |")
    return "\n".join(rows)


def ab_table(r: dict) -> str:
    p = r["ab"]["pooled"]
    lab = {"exam_score": ("Exam score (points)", 2), "sessions": ("Sessions per student", 2), "d7_retention": ("Active in days 7-13", 3),
           "w3_retention": ("Active in week 3", 3)}
    rows = ["| Metric | Control | Lift | 95% interval | Variance removed by CUPED | Seeds significant |", "|---|---:|---:|---|---:|---:|"]
    for k, (label, d) in lab.items():
        v = p[k]
        rows.append(f"| {label} | {n(v['control'], d)} | **{v['diff']:+.{d}f}** | [{v['ci'][0]:+.{d}f}, {v['ci'][1]:+.{d}f}] | "
                    f"{pct(v['variance_reduction'])} | {v['seeds_significant']} of {len(r['seeds'])} |")
    return "\n".join(rows)


def routing_table(r: dict) -> str:
    ro = r["routing"]
    rows = ["| Topic | Model | Passes the check first time | Price per call |", "|---|---|---:|---:|"]
    for t in ro["table"]:
        rows.append(f"| {t['topic']} | {t['model']} | {pct(t['first_pass'])} | {usd(t['cost_per_call'], 4)} |")
    return "\n".join(rows)


def single_table(r: dict) -> str:
    ro = r["routing"]
    rows = ["| Policy | Expected cost per checked answer | First-pass rate |", "|---|---:|---:|",
            f"| **Routed per topic** | **{usd(ro['routed_cost_per_help'], 4)}** | |"]
    for m, c in sorted(ro["single_model_cost_per_help"].items(), key=lambda kv: kv[1]):
        rows.append(f"| Always {m} | {usd(c, 4)} | {pct(ro['first_pass'][m])} |")
    return "\n".join(rows)


def write() -> None:
    dev, h = load("dev"), load("heldout")
    tpl = (ROOT / "docs" / "README.template.md").read_text(encoding="utf-8")
    shot = "![Guided practice console](docs/console.png)" if (ROOT / "docs" / "console.png").exists() else ""
    tpl = tpl.replace("{{SCREENSHOT}}", shot)
    if not (dev and h):
        (ROOT / "README.md").write_text(tpl.replace("{{RESULTS}}", "_No held-out results yet: run `gpe-lab dev`, `gpe-lab heldout`, `gpe-lab report`._"),
                                        encoding="utf-8")
        return
    checks = evaluate(h, contract())
    s, sq, g = h["summary"], h["summary"]["status_quo"], h["summary"]["guided"]
    ab = h["ab"]["pooled"]
    ro = h["routing"]
    lines = [
        "## Results dashboard (held-out, generated)",
        "",
        f"Held-out: **{len(h['seeds'])} simulated terms** (seeds {', '.join(map(str, h['seeds']))}) of {n(h['students_per_seed'])} students each, "
        f"run once and locked. Settings were chosen on {len(dev['seeds'])} dev terms. Every number is measured against the students' true skill, "
        "which the engine never sees.",
        "",
        "| | |",
        "|---|---|",
        f"| Exam score, A/B test | **{ab['exam_score']['diff']:+.2f} points** (95% interval {ab['exam_score']['ci'][0]:+.2f} to "
        f"{ab['exam_score']['ci'][1]:+.2f}) on a base of {n(ab['exam_score']['control'], 1)} |",
        f"| Sessions per student, A/B test | {ab['sessions']['diff']:+.2f} on a base of {n(ab['sessions']['control'], 1)} "
        f"({pct(ab['sessions']['diff'] / ab['sessions']['control'], 1)}) |",
        f"| Wrong worked solutions shown | **{n(sq['wrong_solutions_per_1k_help'], 1)} → {n(g['wrong_solutions_per_1k_help'], 2)}** per 1,000 help requests |",
        f"| Answer given away before an attempt | {n(sq['leaks_per_1k_help'], 1)} → {n(g['leaks_per_1k_help'], 1)} per 1,000 help requests |",
        f"| Model cost per 1,000 help requests | **{usd(sq['cost_per_1k_help_usd'])} → {usd(g['cost_per_1k_help_usd'])}** "
        f"({pct(1 - g['cost_per_1k_help_usd'] / sq['cost_per_1k_help_usd'])} less); always using the frontier model would cost "
        f"{usd(1000 * ro['single_model_cost_per_help']['frontier-a'])} |",
        f"| Time to a help reply | {n(sq['latency_ms_per_help'])} ms → {n(g['latency_ms_per_help'])} ms |",
        f"| Students needed per arm to detect +1 exam point | {n(h['ab']['students_per_arm_for_1pt_score'])} with CUPED, "
        f"{n(h['ab']['students_per_arm_for_1pt_score_without_cuped'])} without |",
        f"| Eval contract | {sum(c['passed'] for c in checks)} of {len(checks)} pre-registered claims hold"
        + ("; **did not hold: " + ", ".join(c["id"] for c in checks if not c["passed"]) + "**" if not all(c["passed"] for c in checks) else "") + " |",
        "",
        "### Every design on the same students",
        "",
        designs_table(h),
        "",
        f"Retention barely moves: week-3 activity is {pct(sq['w3_retention'], 1)} on the generic quiz and {pct(g['w3_retention'], 1)} with "
        "guided practice, inside the noise. The gain is in what students learn per session and in what each answer costs, not in "
        f"bringing more students back: the A/B lift in sessions ({ab['sessions']['diff']:+.2f}, interval {ab['sessions']['ci'][0]:+.2f} to "
        f"{ab['sessions']['ci'][1]:+.2f}) was a pre-registered claim and did not clear zero. "
        "Without the checker, routing to cheaper models shows wrong solutions often enough to make "
        "scores worse than today's quiz.",
        "",
        "### The A/B test (students split by the same hash the service uses)",
        "",
        ab_table(h),
        "",
        "Each seed is one term with half the students in each arm; the pooled interval weights seeds by their precision. CUPED uses the "
        "pre-period: accuracy in the 14 days before the split for exam score, and pre-period sessions for engagement. It never uses "
        "true skill.",
        "",
        "### Which model writes each explanation",
        "",
        "Calibrated on its own seed through the same checker, then fixed before the evaluation terms.",
        "",
        routing_table(h),
        "",
        single_table(h),
        "",
        f"The checker found every arithmetic slip the simulated models made ({pct(max(ro['uncaught'].values()), 2)} uncaught). It cannot see a "
        f"wrong reason written in words when the maths is right: {n(g['wrong_reason_per_1k_help'], 1)} per 1,000 help requests with "
        "guided practice. Those are counted, not hidden.",
        "",
        "### Exam score by course",
        "",
        "| Course | " + " | ".join(NAMES[d] for d in h["designs"]) + " |",
        "|---|" + "---:|" * len(h["designs"]),
        *[f"| {c} | " + " | ".join(n(s[d]["by_course"][c], 1) for d in h["designs"]) + " |" for c in s["status_quo"]["by_course"]],
        "",
        "### Eval contract (written after dev, before held-out)",
        "",
        "| Check | Owner | Claim | Held-out | Against | |",
        "|---|---|---|---:|---:|---|",
        *[f"| {c['id']} | {c['owner']} | {c['claim']} | {n(c['value'], 3)} | {n(c['against'], 3)} | {'pass' if c['passed'] else '**fail**'} |"
          for c in checks],
        "",
        "### Dev terms (where settings were chosen)",
        "",
        designs_table(dev),
    ]
    (ROOT / "README.md").write_text(tpl.replace("{{RESULTS}}", "\n".join(lines)), encoding="utf-8")
    rf = json.loads((CONFIG / "routing.json").read_text())
    web = {"generated_from": "reports/heldout.json", "seeds": h["seeds"], "students_per_seed": h["students_per_seed"], "designs": h["designs"],
           "names": NAMES, "summary": s, "ab": h["ab"], "routing": ro, "routing_stats": rf["stats"], "contract": checks,
           "dev_summary": dev["summary"]}
    WEB_DATA.mkdir(parents=True, exist_ok=True)
    (WEB_DATA / "report.json").write_text(json.dumps(web, indent=1) + "\n", encoding="utf-8")
