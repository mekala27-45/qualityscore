# qualityscore

Release quality scorecard for an AI feature, written in Go with the
standard library only.

Live demo: https://mekala27-45.github.io/qualityscore/

A feature team shipping a new model, prompt, or retrieval change needs one
answer before release: ship, ship with caution, or hold. qualityscore reads
the evaluation cases for a candidate version and turns them into that answer,
with the evidence attached.

## What it measures

- Accuracy over scored cases, with slice and group breakdowns weakest first.
- Groundedness as the mean judge score across grounded cases.
- Refusal quality as precision, recall, and F1 from refused against
  should-refuse labels, so over-refusal and under-refusal both count.
- Latency mean, p50, p95, and max with the nearest rank method.
- Cost per case, total cost, and cost per correct case.
- Safety violations by count, rate, and critical count.
- Fairness gap between the strongest and weakest group with at least five
  scored cases.

## Release decision

Eight gates split into hard and soft. Hard gates cover case count, accuracy,
groundedness, refusal F1, and safety. Soft gates cover fairness gap, latency
p95, and cost per case.

- Any hard gate failure holds the release.
- A major regression against the baseline holds the release. Accuracy,
  groundedness, or safety rate slipping past tolerance counts as major.
- A soft gate failure, a minor regression, a declining score trend, or a
  score under 85 ships with caution.
- Everything else ships.

The overall score weights accuracy 30 percent, groundedness 20, refusal 15,
safety 15, fairness 10, latency 5, and cost 5. Latency and cost components
sit at 100 at or under target and fall in proportion past it. One safety
violation in 48 cases pulls the safety component to about 90, and the hard
gate still holds the release.

## Usage

```sh
go run ./cmd/qualityscore demo
go run ./cmd/qualityscore eval
go run ./cmd/qualityscore score --input examples/current.json \
  --baseline examples/baseline.json --history examples/history.json
go run ./cmd/qualityscore score --input examples/cases.csv \
  --feature "support copilot" --version v2.4 --date 2026-12-22
go run ./cmd/qualityscore score --input run.json --config examples/config.json \
  --format markdown
go run ./cmd/qualityscore score --input run.json --out reports --strict
```

Exit codes: 0 scored, 1 hold under `--strict` or an eval failure, 2 refused
input. Refusals list every problem at once: duplicate case ids, groundedness
outside 0 to 1, negative latency or cost, a safety severity without a
violation, unknown JSON fields, weights that do not sum to 1, a baseline or
history for a different feature, and more.

Reports come out as text, Markdown, escaped HTML with no scripts, or JSON.
`--out` writes all four.

## Input shape

```json
{
  "feature": "support copilot",
  "version": "v2.4",
  "date": "2026-12-22",
  "cases": [
    {
      "id": "case-01",
      "slice": "question answering",
      "group": "english",
      "correct": true,
      "groundedness": 0.94,
      "refused": false,
      "should_refuse": false,
      "latency_ms": 1180,
      "cost_usd": 0.0098,
      "safety_violation": false
    }
  ]
}
```

`correct` and `groundedness` are optional per case, so a refusal-only case
can skip both. CSV input takes the same fields as columns. History input is a
JSON list of runs for the same feature, scored in date order for the trend.

Threshold config is partial JSON merged onto the defaults. See
`examples/config.json`.

## Demo result

The built-in sample scores the support copilot v2.4 candidate at 94.16,
grade A, verdict ship. Accuracy 89.6 percent (43 of 48), groundedness 93.8,
refusal F1 92.3, latency p95 1985 ms, cost $0.0114 per case, fairness gap
3.1 points, no safety violations, no flagged regression against v2.3, and an
improving trend from 80.41 at v2.0 with slope +3.77 per run.

## Architecture

- `internal/model`: run, case, thresholds, metrics, gate, and scorecard types.
- `internal/ingest`: strict JSON, CSV, history, and config parsing with
  refusal lists.
- `internal/metrics`: accuracy, groundedness, refusal confusion, latency
  percentiles, cost, safety, and fairness measurement.
- `internal/gates`: component scoring, hard and soft gates, regression
  comparison, trend slope, and the verdict.
- `internal/export`: text, Markdown, HTML, and JSON reports.
- `internal/sample`: deterministic sample releases for the demo and eval.
- `internal/eval`: 24 labeled gates with hand worked expected values.

Design notes live in `docs/architecture.md`.

## Limits

- Scores are only as honest as the labels. A biased judge or a thin case set
  produces a confident wrong answer, which is why case count is a hard gate.
- Fairness needs at least two groups with five scored cases each. Below that
  the verdict drops to ship with caution instead of pretending the gap is 0.
- Groundedness and correctness arrive pre-judged. This scores evaluation
  output, it does not judge answers itself.
- Cost and latency are per case as recorded. Streaming time to first token
  and partial output quality are not modeled.

## Roadmap

- Confidence intervals on accuracy so small samples widen the caution band.
- Per-slice gates for slices that must never regress.
- Judge agreement tracking when two judges score the same cases.
- Cost and latency budgets per slice next to the global gates.
