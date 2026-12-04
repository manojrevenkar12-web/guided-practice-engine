# guided-practice-engine

Guided practice for an AI learning companion. A Go service on Postgres learns, from answers alone, how well each student
knows each topic; plans the days left before their exam; and serves practice with help written as chat cards (steps,
graphs, a "your turn" question) instead of a wall of text. Before any explanation reaches a student, every maths step,
the final answer and any graph are checked numerically, so a cheap or fine-tuned model can write it safely; the router
sends each topic to the cheapest model that passes the check. Before a student has tried, the help never gives the
answer away.

It is measured, not demoed: a lab of simulated students with true skill the engine cannot see runs four designs on the
same students and an A/B split with CUPED, on dev terms that chose the settings and held-out terms run once behind a lock.

{{SCREENSHOT}}

{{RESULTS}}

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
