from __future__ import annotations

import argparse
import json
import sys

from gpe_lab.paths import REPORTS, contract


def main(argv: list[str] | None = None) -> None:
    p = argparse.ArgumentParser(prog="gpe-lab")
    sub = p.add_subparsers(dest="cmd", required=True)
    for name in ("dev", "heldout"):
        s = sub.add_parser(name)
        s.add_argument("--workers", type=int, default=2)
    sub.add_parser("report")
    sub.add_parser("check")
    a = p.parse_args(argv)
    if a.cmd == "dev":
        from gpe_lab.study import run_set
        r = run_set("dev", a.workers)
        for d, s in r["summary"].items():
            print(f"{d:16s} exam {s['exam_score']:.2f}  w3 {s['w3_retention']:.3f}  sessions {s['sessions_per_student']:.2f}  "
                  f"wrong/1k {s['wrong_solutions_per_1k_help']:.2f}  leaks/1k {s['leaks_per_1k_help']:.2f}  $/1k help {s['cost_per_1k_help_usd']:.3f}")
        for m, v in r["ab"]["pooled"].items():
            print(f"A/B {m:14s} {v['diff']:+.4f}  CI [{v['ci'][0]:+.4f}, {v['ci'][1]:+.4f}]")
    elif a.cmd == "heldout":
        from gpe_lab import lock
        from gpe_lab.study import run_set
        if lock.LOCK.exists():
            sys.exit("held-out already ran (reports/heldout.lock). It runs once; see AGENTS.md.")
        if not (REPORTS / "dev.json").exists():
            sys.exit("run dev first")
        contract()  # the contract must exist before held-out
        run_set("heldout", a.workers)
        lock.write()
        print("held-out done and locked")
    elif a.cmd == "report":
        from gpe_lab import report
        report.write()
    elif a.cmd == "check":
        from gpe_lab import contract as c
        from gpe_lab import lock
        problems = lock.check()
        p = REPORTS / "heldout.json"
        if p.exists():
            for r in c.evaluate(json.loads(p.read_text()), contract()):
                print(f"{'PASS' if r['passed'] else 'FAIL'} {r['id']}: {r['claim']} ({r['value']} vs {r['against']})")
                # a failed claim is a result, not a broken build: the lock already guarantees it cannot be edited away
                if not r["passed"]:
                    print(f"  claim {r['id']} did not hold on the held-out terms; the README reports it")
        for x in problems:
            print("PROBLEM", x)
        sys.exit(1 if problems else 0)


if __name__ == "__main__":
    main()
