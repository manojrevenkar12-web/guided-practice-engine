# 2. Plan for the exam, not the weakest topic

## Context
"Practise your weakest topic" is the obvious personalisation rule. It ignores what the exam weighs, sends students to
topics whose prerequisites they lack, and lets strong topics fade before the exam.

## Decision
Knowledge tracing (BKT with difficulty-dependent slip and guess, and forgetting) estimates mastery from answers. The
planner values one more item on a topic by exam weight × gap × readiness, credits shaky prerequisites with part of
their dependents' weight, adds spaced review, and scales urgency with the days left. Difficulty targets a predicted
success rate.

## Dev choice
Target success was chosen on dev seeds 1-2 (exam score): 0.6 → 56.4, 0.7 → 56.5, 0.75 → 57.0, 0.8 → 57.7,
0.85 → 49.6. 0.8 scored highest but sits next to a cliff, so 0.75 was taken for margin.

## Consequences
Measured against weakest-first on the same students in the held-out years (see README).
