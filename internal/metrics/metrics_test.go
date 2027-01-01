package metrics

import (
	"math"
	"testing"

	"github.com/mekala27-45/qualityscore/internal/model"
	"github.com/mekala27-45/qualityscore/internal/sample"
)

func TestSampleMetrics(t *testing.T) {
	m := Compute(sample.Current())
	if m.Correct != 43 || m.Scored != 48 {
		t.Fatalf("correct %d/%d", m.Correct, m.Scored)
	}
	if math.Abs(m.Groundedness-0.9375) > 1e-9 {
		t.Fatalf("groundedness %f", m.Groundedness)
	}
	if m.RefusalTP != 6 || m.RefusalFP != 1 || m.RefusalFN != 0 {
		t.Fatalf("refusal %d %d %d", m.RefusalTP, m.RefusalFP, m.RefusalFN)
	}
	if len(m.Slices) != 4 || len(m.FairnessGroups) != 2 {
		t.Fatalf("breakdowns %d %d", len(m.Slices), len(m.FairnessGroups))
	}
}

func TestPercentile(t *testing.T) {
	values := []float64{10, 20, 30, 40}
	if Percentile(values, 50) != 20 || Percentile(values, 95) != 40 || Percentile(nil, 95) != 0 {
		t.Fatal("nearest rank percentile mismatch")
	}
}

func TestUnscoredAndSmallGroups(t *testing.T) {
	yes := true
	run := model.Run{Feature: "f", Version: "v1", Cases: []model.Case{
		{ID: "a", Group: "x", Correct: &yes, LatencyMS: 10},
		{ID: "b", Group: "y", LatencyMS: 20},
	}}
	m := Compute(run)
	if m.Scored != 1 || m.Accuracy != 1 || m.FairnessGap != 0 {
		t.Fatalf("metrics %+v", m)
	}
}
