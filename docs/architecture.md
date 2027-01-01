# Architecture notes

## Problem and user

A product team releasing an AI feature change has evaluation output spread
across accuracy reports, refusal checks, latency dashboards, and cost
tracking. The release call needs one record that a product manager, an
engineer, and a reviewer can all read the same way. qualityscore is that
record: one score, one verdict, and every gate and regression behind it.

## Decisions

Hard gates before score. A weighted score alone lets strong accuracy hide a
safety failure. The verdict checks hard gates first, so one critical safety
violation holds a release scoring above 90. The score still prints, because
the team needs to see how close the rest of the profile sits.

Refusal as F1, not accuracy. Most cases should not refuse, so refusal
accuracy looks fine even when the feature answers everything. Precision and
recall from the refused against should-refuse confusion counts punish both
over-refusal and under-refusal, and F1 keeps the gate to one number.

Fairness with a floor on evidence. A group with two scored cases can swing
the gap by 50 points on one label. Only groups with at least five scored
cases enter the gap, and fewer than two eligible groups drops the verdict to
ship with caution with the reason named, instead of reporting a clean 0.

Regression tolerance in points, latency and cost in share. Accuracy dropping
from 90 to 87 is the same product problem at any base rate, so quality
metrics compare in absolute points. Latency and cost compare as a share of
the baseline, because 200 ms matters at a 1 second p95 and not at 8 seconds.

Trend slope, not last step. One noisy run should not flip the verdict. A
least squares slope over every scored run names the direction, and only a
declining slope adds caution.

Nearest rank percentiles. The p95 is a latency a real case actually had,
which keeps the gate explainable in a release review. Interpolation would
report a value no case produced.

Strict input with full refusal lists. Unknown JSON fields, duplicate case
ids, out of range scores, and severity without violation all refuse, and
every problem prints at once so the export gets fixed in one pass. A
scorecard built on silently dropped cases is worse than no scorecard.

## Tradeoffs

Weights are opinionated defaults, not learned values. They put accuracy and
groundedness first because a support feature that answers wrong or ungrounded
fails its job even when it is fast and cheap. Teams override weights and
thresholds through config, and the config refuses weights that do not sum
to 1 so the score stays on a 0 to 100 scale.

The safety component falls 5 points per violation per hundred cases, capped
at 0. That curve is steep on purpose. The hard gate carries the real block;
the component exists so trend lines show safety damage before it repeats.

## Invariants

- Same input, same scorecard, byte for byte in JSON export.
- A critical safety violation always holds the release.
- The verdict never reads ship when a hard gate or major regression exists.
- Fairness gap only counts groups with at least five scored cases.
- Refused input produces no scorecard.
