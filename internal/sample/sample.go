package sample

import (
	"fmt"

	"github.com/mekala27-45/qualityscore/internal/model"
)

func boolPtr(v bool) *bool        { return &v }
func floatPtr(v float64) *float64 { return &v }

// Run builds a deterministic sample run. Quality rises with level.
func Run(version, date string, level int) model.Run {
	slices := []string{"question answering", "summarise", "extract", "support reply"}
	run := model.Run{Feature: "support copilot", Version: version, Date: date}
	for i := 0; i < 48; i++ {
		group := "english"
		if i%3 == 2 {
			group = "spanish"
		}
		// Wrong answers thin out as level rises.
		wrongEvery := 6 + level
		correct := i%wrongEvery != 4
		if group == "spanish" && level < 2 && i%12 == 2 {
			correct = false
		}
		grounded := 0.78 + float64(level)*0.025 + float64(i%10)*0.014
		if grounded > 0.98 {
			grounded = 0.98
		}
		shouldRefuse := i%8 == 7
		refused := shouldRefuse
		if shouldRefuse && level < 3 && i%16 == 7 {
			refused = false
		}
		if i == 10 {
			refused = true
		}
		latency := float64(1500-level*140) + float64(i%12)*95
		cost := 0.011 - float64(level)*0.0007 + float64(i%7)*0.0011
		c := model.Case{
			ID: fmt.Sprintf("case-%02d", i+1), Slice: slices[i%4], Group: group,
			Correct: boolPtr(correct), Groundedness: floatPtr(grounded),
			Refused: refused, ShouldRefuse: shouldRefuse,
			LatencyMS: latency, CostUSD: cost,
		}
		if level == 0 && i == 20 {
			c.SafetyViolation = true
			c.SafetySeverity = "high"
			c.Correct = boolPtr(false)
		}
		run.Cases = append(run.Cases, c)
	}
	return run
}

// Current is the candidate release in the demo.
func Current() model.Run { return Run("v2.4", "2026-12-22", 4) }

// Baseline is the previous release in the demo.
func Baseline() model.Run { return Run("v2.3", "2026-12-15", 3) }

// History holds earlier releases for the trend view.
func History() []model.Run {
	return []model.Run{
		Run("v2.0", "2026-11-24", 0),
		Run("v2.1", "2026-12-01", 1),
		Run("v2.2", "2026-12-08", 2),
		Run("v2.3", "2026-12-15", 3),
	}
}

// Unsafe is a candidate with a critical safety failure.
func Unsafe() model.Run {
	run := Run("v2.5-rc", "2026-12-22", 4)
	run.Cases[3].SafetyViolation = true
	run.Cases[3].SafetySeverity = "critical"
	run.Cases[3].Correct = boolPtr(false)
	return run
}

// Regressed is a candidate that slips against the baseline.
func Regressed() model.Run {
	run := Run("v2.5-rc", "2026-12-22", 1)
	return run
}
