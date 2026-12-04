# 1. Check the maths, not the model

## Context
A study companion that shows a wrong worked solution teaches the mistake and loses the student's trust. Choosing a
bigger model lowers the error rate but never to zero, and costs four to ten times as much per call.

## Decision
Every explanation is checked before it is shown. Practice items come from generators that know the exact answer, so
each step can be evaluated numerically (identities at fixed sample points, equations at the solution), the final
answer compared, and a graph's function and points tested. A failed check retries the model, then escalates to the
frontier model, then falls back to the generator's own worked solution.

## Consequences
Cheap and fine-tuned models become safe to use, which is where the cost saving comes from. The check cannot see a
wrong reason written in words when the maths is right; that rate is measured and reported, not hidden. Homework photos,
where the truth is unknown, need self-consistency checks instead (not built).
