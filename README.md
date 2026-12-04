# guided-practice-engine

Guided practice for an AI learning companion. A Go service on Postgres learns, from answers alone, how well each student
knows each topic; plans the days left before their exam; and serves practice with help written as chat cards (steps,
graphs, a "your turn" question) instead of a wall of text. Before any explanation reaches a student, every maths step,
the final answer and any graph are checked numerically, so a cheap or fine-tuned model can write it safely; the router
sends each topic to the cheapest model that passes the check. Before a student has tried, the help never gives the
answer away.

It is measured, not demoed: a lab of simulated students with true skill the engine cannot see runs four designs on the
same students and an A/B split with CUPED, on dev terms that chose the settings and held-out terms run once behind a lock.

![Guided practice console](docs/console.png)

## Results dashboard (held-out, generated)

Held-out: **3 simulated terms** (seeds 101, 102, 103) of 1,500 students each, run once and locked. Settings were chosen on 5 dev terms. Every number is measured against the students' true skill, which the engine never sees.

| | |
|---|---|
| Exam score, A/B test | **+1.29 points** (95% interval +0.45 to +2.12) on a base of 56.2 |
| Sessions per student, A/B test | +0.36 on a base of 16.6 (2.2%) |
| Wrong worked solutions shown | **86.7 → 0.04** per 1,000 help requests |
| Answer given away before an attempt | 47.2 → 0.0 per 1,000 help requests |
| Model cost per 1,000 help requests | **$3.00 → $1.38** (54% less); always using the frontier model would cost $12.31 |
| Time to a help reply | 1,239 ms → 776 ms |
| Students needed per arm to detect +1 exam point | 3,142 with CUPED, 5,222 without |
| Eval contract | 8 of 9 pre-registered claims hold; **did not hold: ab_sessions** |

### Every design on the same students

| Design | Exam score | Sessions per student | Week-3 active | Wrong solutions / 1k help | Answers leaked / 1k help | Cost / 1k help | Latency per help |
|---|---:|---:|---:|---:|---:|---:|---:|
| Generic quiz (today) | 56.1 | 16.5 | 81.9% | 86.7 | 47.2 | $3.00 | 1,239 ms |
| Guided practice | 57.8 | 17.0 | 81.9% | 0.0 | 0.0 | $1.38 | 776 ms |
| Guided, no step checker | 55.2 | 16.2 | 81.2% | 63.9 | 0.0 | $1.15 | 685 ms |
| Weakest topic first | 56.4 | 16.7 | 81.6% | 0.1 | 0.0 | $1.26 | 732 ms |

Retention barely moves: week-3 activity is 81.9% on the generic quiz and 81.9% with guided practice, inside the noise. The gain is in what students learn per session and in what each answer costs, not in bringing more students back: the A/B lift in sessions (+0.36, interval -0.12 to +0.84) was a pre-registered claim and did not clear zero. Without the checker, routing to cheaper models shows wrong solutions often enough to make scores worse than today's quiz.

### The A/B test (students split by the same hash the service uses)

| Metric | Control | Lift | 95% interval | Variance removed by CUPED | Seeds significant |
|---|---:|---:|---|---:|---:|
| Exam score (points) | 56.25 | **+1.29** | [+0.45, +2.12] | 40% | 2 of 3 |
| Sessions per student | 16.61 | **+0.36** | [-0.12, +0.84] | 38% | 1 of 3 |
| Active in days 7-13 | 0.857 | **-0.006** | [-0.026, +0.014] | 7% | 0 of 3 |
| Active in week 3 | 0.820 | **-0.000** | [-0.022, +0.022] | 3% | 0 of 3 |

Each seed is one term with half the students in each arm; the pooled interval weights seeds by their precision. CUPED uses the pre-period: accuracy in the 14 days before the split for exam score, and pre-period sessions for engagement. It never uses true skill.

### Which model writes each explanation

Calibrated on its own seed through the same checker, then fixed before the evaluation terms.

| Topic | Model | Passes the check first time | Price per call |
|---|---|---:|---:|
| derivatives | mid-b | 90% | $0.0022 |
| fractions | tuned-small | 97% | $0.0003 |
| linear_equations | tuned-small | 96% | $0.0003 |
| linear_graphs | mid-b | 91% | $0.0022 |
| percentages | tuned-small | 95% | $0.0003 |
| probability | tuned-small | 94% | $0.0003 |
| quadratic_factoring | mid-b | 93% | $0.0022 |
| quadratic_formula | mid-b | 90% | $0.0022 |
| simultaneous | mid-b | 90% | $0.0022 |
| statistics | tuned-small | 95% | $0.0003 |

| Policy | Expected cost per checked answer | First-pass rate |
|---|---:|---:|
| **Routed per topic** | **$0.0014** | |
| Always tuned-small | $0.0011 | 81% |
| Always small-a | $0.0012 | 79% |
| Always mid-b | $0.0025 | 91% |
| Always mid-a | $0.0033 | 92% |
| Always frontier-b | $0.0103 | 97% |
| Always frontier-a | $0.0123 | 97% |

The checker found every arithmetic slip the simulated models made (0.00% uncaught). It cannot see a wrong reason written in words when the maths is right: 12.1 per 1,000 help requests with guided practice. Those are counted, not hidden.

### Exam score by course

| Course | Generic quiz (today) | Guided practice | Guided, no step checker | Weakest topic first |
|---|---:|---:|---:|---:|
| foundation | 59.0 | 62.3 | 60.2 | 61.3 |
| higher | 54.7 | 55.4 | 52.7 | 53.4 |
| advanced | 51.2 | 50.8 | 47.1 | 49.3 |

### Eval contract (written after dev, before held-out)

| Check | Owner | Claim | Held-out | Against | |
|---|---|---|---:|---:|---|
| ab_exam_lift | Learning outcomes | In the A/B test, guided practice raises exam scores, with the 95% interval above zero | 0.454 | 0.000 | pass |
| designs_exam | Learning outcomes | On the same students, guided practice beats the generic quiz on exam score | 57.842 | 56.130 | pass |
| planner_beats_weakest | Personalisation | Planning for the exam beats drilling the weakest topic | 57.842 | 56.353 | pass |
| checker_matters | AI quality | Without the step checker, routing to cheaper models makes scores worse than with it | 55.245 | 57.842 | pass |
| wrong_solutions | AI quality | Students see fewer than 0.5 wrong worked solutions per 1,000 help requests | 0.040 | 0.500 | pass |
| answer_leaks | AI quality | Help never gives the answer away before the student has tried (fewer than 0.5 per 1,000) | 0.000 | 0.500 | pass |
| cost_cut | AI platform | Help costs less than 60% of today's single mid-size model | 0.459 | 0.600 | pass |
| latency_cut | AI platform | Help arrives faster than today's single mid-size model | 775.898 | 1,238.616 | pass |
| ab_sessions | Growth | In the A/B test, students in guided practice come back for more sessions (interval above zero) | -0.117 | 0.000 | **fail** |

### Dev terms (where settings were chosen)

| Design | Exam score | Sessions per student | Week-3 active | Wrong solutions / 1k help | Answers leaked / 1k help | Cost / 1k help | Latency per help |
|---|---:|---:|---:|---:|---:|---:|---:|
| Generic quiz (today) | 55.7 | 16.2 | 81.5% | 86.8 | 47.1 | $3.00 | 1,239 ms |
| Guided practice | 57.3 | 16.7 | 81.5% | 0.0 | 0.0 | $1.37 | 772 ms |
| Guided, no step checker | 54.8 | 16.0 | 80.9% | 62.4 | 0.0 | $1.14 | 682 ms |
| Weakest topic first | 55.9 | 16.6 | 81.4% | 0.1 | 0.0 | $1.26 | 729 ms |

## How it works

| Part | What it does | Where |
|---|---|---|
| Item generators | Ten school maths topics with prerequisites; each item comes with its exact answer and a worked solution | `service/curriculum` |
| Step checker | Parses each step; identities are tested at fixed sample points, equations at the solution; answer and graph compared | `service/expr`, `service/verify` |
| Models | Simulated models with measured error profiles, and HTTP clients for OpenAI-compatible APIs (OpenAI, Mistral, Gemini) and Anthropic, all speaking one card schema | `service/models` |
| Router | Calibrates each model per topic through the checker; picks the cheapest that passes ≥85% first time; retry, escalate, then the generator's own solution | `service/router`, `config/routing.json` |
| Knowledge tracing | BKT with difficulty-dependent slip and guess, and forgetting between days | `service/mastery` |
| Exam planner | Exam weight × gap × readiness, prerequisites first, spaced review, urgency as the exam nears; difficulty targets 75% success | `service/planner` |
| Cards and guard | Hint, steps, graph, answer and a "your turn" quiz; before an attempt only a nudge and the first move | `service/cards` |
| Experiments | FNV-1a hashed assignment shared with the lab; exposure logging | `service/experiment`, `service/api` |
| API | `POST /v1/students/{id}/session`, `/attempts`, `POST /v1/items/{id}/help`, `GET /v1/students/{id}/plan` | `service/api` |
| Postgres | Mastery, items and events; Dockerfile and Kubernetes manifest | `pgstore`, `deploy` |
| Lab | Simulated students, four designs, A/B with CUPED and sample sizes, eval contract and lock | `lab/gpe_lab` |

## Limits

- **The students are simulated.** How they learn, forget, ask for help and lose motivation are assumptions in
  `config/world.yml`; the engine is measured against them, not against real students.
- **The models are simulated in the measured runs.** Their error, leak and price profiles in `config/models.json` are
  assumptions, not measurements of any provider. The HTTP clients are tested against a fake server, not a live API.
- **The checker needs the truth.** It works for generated practice, where the exact answer is known. Help on a homework
  photo would need self-consistency checks instead, which are not built. It cannot judge a wrong reason in words.
- **Retention did not move** in these simulations; the measured gains are learning per session and cost per answer.
- **No Flutter screen.** The Flutter SDK could not be downloaded in the build environment, so the console is a React page.

## Run it

```bash
cd service && go test ./... && go build -o ../bin/gpe ./cmd/gpe && cd ..
bin/gpe serve -config config                    # the API on :8080 with an in-memory store
bin/gpe calibrate -config config -seed 7        # re-measure the models and rewrite the routing policy
pip install -e ".[dev]" && pytest -q && ruff check .
gpe-lab dev && gpe-lab heldout && gpe-lab report && gpe-lab check
cd web && npm ci && npm test && npm run dev
```

With Postgres: `cd pgstore && go mod tidy && DATABASE_URL=postgres://... go run ./cmd/gpe-pg`, or build `deploy/Dockerfile`.

See [AGENTS.md](AGENTS.md) for the invariants and [docs/adr](docs/adr) for the decisions.
