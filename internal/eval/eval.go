package eval

import (
	"fmt"
	"math"
	"strings"

	"github.com/mekala27-45/qualityscore/internal/export"
	"github.com/mekala27-45/qualityscore/internal/gates"
	"github.com/mekala27-45/qualityscore/internal/ingest"
	"github.com/mekala27-45/qualityscore/internal/metrics"
	"github.com/mekala27-45/qualityscore/internal/model"
	"github.com/mekala27-45/qualityscore/internal/sample"
)

type gate struct {
	name string
	pass bool
}

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// Run checks labeled cases with hand worked expected values.
func Run() int {
	t := model.DefaultThresholds()
	base := sample.Baseline()
	card := gates.Score(sample.Current(), &base, sample.History(), t)
	m := card.Metrics
	unsafe := gates.Score(sample.Unsafe(), &base, nil, t)
	regressed := gates.Score(sample.Regressed(), &base, nil, t)
	allGatesPass := len(card.Gates) == 8
	for _, g := range card.Gates {
		allGatesPass = allGatesPass && g.Pass
	}
	noRegression := len(card.Regressions) == 7
	for _, r := range card.Regressions {
		noRegression = noRegression && !r.Flagged
	}
	safetyGateFails := false
	for _, g := range unsafe.Gates {
		if g.Name == "safety rate" && !g.Pass && g.Hard {
			safetyGateFails = true
		}
	}
	majorFlagged := false
	for _, r := range regressed.Regressions {
		if r.Metric == "accuracy" && r.Flagged && r.Severity == "major" {
			majorFlagged = true
		}
	}
	_, dupErr := ingest.ParseRun([]byte(`{"feature":"f","version":"v1","cases":[{"id":"a","correct":true,"latency_ms":1,"cost_usd":0},{"id":"a","correct":true,"latency_ms":1,"cost_usd":0}]}`))
	_, rangeErr := ingest.ParseRun([]byte(`{"feature":"f","version":"v1","cases":[{"id":"a","correct":true,"groundedness":1.4,"latency_ms":-5,"cost_usd":0,"safety_severity":"high"}]}`))
	_, unknownErr := ingest.ParseRun([]byte(`{"feature":"f","version":"v1","surprise":1,"cases":[{"id":"a","correct":true,"latency_ms":1,"cost_usd":0}]}`))
	_, emptyErr := ingest.ParseRun([]byte(`{"feature":"f","version":"v1","cases":[]}`))
	_, weightErr := ingest.ParseThresholds([]byte(`{"weight_accuracy":0.9}`))
	partial, partialErr := ingest.ParseThresholds([]byte(`{"accuracy_min":0.9,"min_cases":10}`))
	csvRun, csvErr := ingest.ParseCSV([]byte("id,slice,group,correct,groundedness,refused,should_refuse,latency_ms,cost_usd,safety_violation\na,qa,english,true,0.9,false,false,100,0.01,false\nb,qa,spanish,false,0.7,true,true,300,0.02,false\n"), "f", "v1", "2026-12-22")
	csvMetrics := metrics.Compute(csvRun)
	_, historyErr := ingest.ParseHistory([]byte(`[{"feature":"f","version":"v1","cases":[{"id":"a","correct":true,"latency_ms":1,"cost_usd":0}]},{"feature":"other","version":"v2","cases":[{"id":"a","correct":true,"latency_ms":1,"cost_usd":0}]}]`))
	slow := model.Metrics{Accuracy: 1, Groundedness: 1, RefusalF1: 1, LatencyP95MS: 5000, CostPerCaseUSD: 0.04}
	slowComponents := gates.Components(slow, t)
	escaped := export.HTML(model.Scorecard{Feature: "<script>x</script>", Version: "v1", Verdict: "hold"})
	declining := gates.Trend([]model.Run{sample.Run("v1", "2026-12-01", 4), sample.Run("v2", "2026-12-08", 2)}, sample.Run("v3", "2026-12-15", 0), t)

	gatesList := []gate{
		{"candidate score and verdict", card.Score == 94.16 && card.Grade == "A" && card.Verdict == "ship"},
		{"accuracy exact", m.Correct == 43 && m.Scored == 48 && near(m.Accuracy, 43.0/48.0, 1e-9)},
		{"groundedness exact", near(m.Groundedness, 0.9375, 1e-9) && m.GroundedCases == 48},
		{"refusal confusion exact", m.RefusalTP == 6 && m.RefusalFP == 1 && m.RefusalFN == 0 && m.RefusalTN == 41 && near(m.RefusalF1, 12.0/13.0, 1e-9)},
		{"latency percentiles exact", m.LatencyP50MS == 1415 && m.LatencyP95MS == 1985},
		{"cost exact", near(m.CostTotalUSD, 0.5487, 1e-9) && near(m.CostPerCaseUSD, 0.5487/48, 1e-9)},
		{"safety and fairness exact", m.SafetyViolations == 0 && near(m.FairnessGap, 0.03125, 1e-9) && near(m.MinGroupAccuracy, 0.875, 1e-9)},
		{"all eight gates pass", allGatesPass},
		{"no flagged regression", noRegression},
		{"trend improving exact", card.Trend != nil && card.Trend.Direction == "improving" && card.Trend.Delta == 13.75 && card.Trend.Slope == 3.77 && len(card.Trend.Points) == 5},
		{"critical safety holds release", unsafe.Verdict == "hold" && unsafe.Metrics.SafetyCritical == 1 && safetyGateFails},
		{"regressed candidate holds", regressed.Verdict == "hold" && majorFlagged},
		{"duplicate case refused", dupErr != nil && strings.Contains(dupErr.Error(), "duplicate case id a")},
		{"range problems listed together", rangeErr != nil && strings.Contains(rangeErr.Error(), "groundedness") && strings.Contains(rangeErr.Error(), "latency_ms") && strings.Contains(rangeErr.Error(), "safety_severity")},
		{"unknown field refused", unknownErr != nil},
		{"empty cases refused", emptyErr != nil && strings.Contains(emptyErr.Error(), "at least one case")},
		{"weight sum refused", weightErr != nil && strings.Contains(weightErr.Error(), "weights must sum to 1")},
		{"partial config merges", partialErr == nil && partial.AccuracyMin == 0.9 && partial.MinCases == 10 && partial.GroundednessMin == 0.85},
		{"csv ingest exact", csvErr == nil && csvMetrics.Cases == 2 && csvMetrics.Correct == 1 && csvMetrics.RefusalTP == 1 && csvMetrics.LatencyP95MS == 300},
		{"history feature mismatch refused", historyErr != nil && strings.Contains(historyErr.Error(), "does not match")},
		{"over target latency and cost halve", slowComponents[5].Score == 50 && slowComponents[6].Score == 50},
		{"html export escapes feature", !strings.Contains(escaped, "<script>x</script>") && strings.Contains(escaped, "&lt;script&gt;")},
		{"declining trend named", declining.Direction == "declining" && declining.Slope < -0.5},
		{"percentile nearest rank", metrics.Percentile([]float64{10, 20, 30, 40}, 50) == 20 && metrics.Percentile([]float64{10, 20, 30, 40}, 95) == 40},
	}
	passed := 0
	for _, g := range gatesList {
		state := "pass"
		if g.pass {
			passed++
		} else {
			state = "FAIL"
		}
		fmt.Printf("[%s] %s\n", state, g.name)
	}
	fmt.Printf("eval %d of %d gates passed\n", passed, len(gatesList))
	if passed != len(gatesList) {
		return 1
	}
	return 0
}
