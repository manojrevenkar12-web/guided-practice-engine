# SKILLS.md

## Add a topic
1. Add it to `curriculum.Topics` with its prerequisites, and a generator case in `curriculum.Generate` that returns the
   exact answer and a worked solution whose steps are `identity` or `equation`.
2. `go test ./verify/` checks 300 generated references per topic pass the checker; fix the generator until they do.
3. Add its prerequisite and starting offset to `config/world.yml`, recalibrate the router, rerun dev.

## Add or reprice a model
Add a profile to `config/models.json` (or an `HTTPModel` with its base URL and key), then
`bin/gpe calibrate -config config -seed 7`. The router only picks it where it passes the check often enough.

## Ship an experiment
Set the arms in `config/engine.json` (`experiment`). The service and the lab assign with the same hash; analyse with
`gpe_lab.ab.compare` using a pre-period covariate (CUPED) and size it with `ab.sample_size`.

## Connect a real model
`models.HTTPModel{Kind: "openai" | "anthropic", BaseURL, APIKey, Model, PriceUSD}` speaks the card schema in
`models.Prompt`; everything it returns goes through `verify.Check` like a simulated model.
