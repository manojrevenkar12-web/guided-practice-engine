# AGENTS.md

Rules for anyone, person or agent, changing this repository.

## What this is

A guided practice engine for an AI learning companion (Go, `service/`), a Postgres store (`pgstore/`), and a lab
(Python, `lab/`) that measures it on simulated students whose true skill the engine never sees.

## Invariants

1. **The engine sees answers, never skill.** `service/` reads only attempts (topic, difficulty, right or wrong). True
   skill lives in `lab/gpe_lab/world.py`, on the other side of a process boundary (`gpe batch` over a pipe).
2. **No unchecked maths reaches a student.** With `verify` on, every step, the final answer and any graph are checked
   numerically against the item's truth; after the retries, the generator's own worked solution is shown instead.
3. **No answer before an attempt.** With `guard` on, a student who has not tried gets a nudge and the first move only.
4. **The router chooses from measurements.** `config/routing.json` is written by `gpe calibrate` on its own seed (7),
   never by hand and never from evaluation years.
5. **Lab and service assign arms the same way.** FNV-1a on `experiment:student`; a test on each side pins bucket 8524.
6. **Held-out runs once.** `gpe-lab heldout` refuses when `reports/heldout.lock` exists; `gpe-lab check` fails if the
   held-out report, a config or any engine or simulation source changed afterwards.
7. **Reports are generated.** README.md and `web/public/data/report.json` come from `gpe-lab report`; CI regenerates
   the README and fails on a difference.
8. **The engine has no third-party Go dependencies.** Postgres lives in the separate `pgstore` module.

## Commands

```bash
cd service && go test ./... && go build -o ../bin/gpe ./cmd/gpe && cd ..
bin/gpe calibrate -config config -n 400 -seed 7 -out config/routing.json
pip install -e ".[dev]" && pytest -q && ruff check .
gpe-lab dev && gpe-lab heldout && gpe-lab report && gpe-lab check
cd web && npm ci && npm test && npm run build
```
