import json

import numpy as np
import pytest
from gpe_lab import ab
from gpe_lab.contract import evaluate
from gpe_lab.paths import world
from gpe_lab.sim import run, summarise
from gpe_lab.world import make_students, p_correct


def test_assignment_matches_the_go_engine():
    # experiment_test.go asserts the same bucket
    assert ab.bucket("practice-v1", "student-42") == 8524
    arms = [("status_quo", 0.5), ("guided", 0.5)]
    split = [ab.assign("practice-v1", f"s{i}", arms) for i in range(20000)]
    assert abs(split.count("guided") / 20000 - 0.5) < 0.015


def test_cuped_keeps_the_effect_and_shrinks_the_error():
    rng = np.random.default_rng(0)
    x = rng.normal(50, 10, 4000)
    arm = rng.random(4000) < 0.5
    y = 0.8 * x + rng.normal(0, 5, 4000) + 2.0 * arm
    r = ab.compare(y[arm], y[~arm], x[arm], x[~arm])
    assert r["ci"][0] < 2.0 < r["ci"][1]
    assert r["se"] < 0.6 * r["se_without_cuped"]
    assert ab.sample_size(10, 1) > ab.sample_size(10, 2) > 0


def test_world_is_reproducible_and_answers_follow_skill():
    cfg = world()
    cfg["students"] = 50
    a, b = make_students(cfg, 7), make_students(cfg, 7)
    assert [s.skill for s in a] == [s.skill for s in b]
    assert p_correct(cfg, 0.9, 0.3) > p_correct(cfg, 0.3, 0.3) > p_correct(cfg, 0.3, 0.9)


@pytest.fixture(scope="module")
def small_runs():
    cfg = world()
    cfg["students"] = 150
    cfg["exam_day"] = [12, 16]
    cfg["pre_days"] = 4
    return {d: summarise(run(cfg, 3, d)["rows"]) for d in ("status_quo", "guided")}


def test_guided_engine_shows_no_wrong_solutions_and_costs_less(small_runs):
    sq, g = small_runs["status_quo"], small_runs["guided"]
    assert g["wrong_solutions_per_1k_help"] < 1 < sq["wrong_solutions_per_1k_help"]
    assert g["leaks_per_1k_help"] == 0 < sq["leaks_per_1k_help"]
    assert g["cost_per_1k_help_usd"] < sq["cost_per_1k_help_usd"]


def test_same_students_under_every_design(small_runs):
    assert small_runs["status_quo"]["students"] == small_runs["guided"]["students"] == 150


def test_contract_reads_dotted_paths_and_ratios():
    report = {"a": {"b": [1.0, 3.0]}, "c": 2.0}
    checks = {"checks": [{"id": "x", "owner": "o", "claim": "c", "metric": "a.b.1", "op": "gt", "value": 2},
                         {"id": "y", "owner": "o", "claim": "c", "metric": "a.b.0", "ratio_to": "c", "op": "lt", "value": 0.4}]}
    r = evaluate(json.loads(json.dumps(report)), checks)
    assert [x["passed"] for x in r] == [True, False]
