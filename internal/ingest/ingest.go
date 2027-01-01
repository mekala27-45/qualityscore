package ingest

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/mekala27-45/qualityscore/internal/model"
)

// ParseRun reads a strict JSON evaluation run.
func ParseRun(data []byte) (model.Run, error) {
	var run model.Run
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&run); err != nil {
		return run, fmt.Errorf("refused: invalid run JSON: %w", err)
	}
	if err := ensureEOF(dec); err != nil {
		return run, err
	}
	if problems := ValidateRun(run); len(problems) > 0 {
		return run, refuse(problems)
	}
	return run, nil
}

// ParseHistory reads a JSON list of runs.
func ParseHistory(data []byte) ([]model.Run, error) {
	var runs []model.Run
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&runs); err != nil {
		return nil, fmt.Errorf("refused: invalid history JSON: %w", err)
	}
	if err := ensureEOF(dec); err != nil {
		return nil, err
	}
	if len(runs) == 0 {
		return nil, refuse([]string{"history holds no runs"})
	}
	seen := map[string]bool{}
	feature := runs[0].Feature
	var problems []string
	for i, run := range runs {
		for _, p := range ValidateRun(run) {
			problems = append(problems, fmt.Sprintf("history run %d: %s", i+1, p))
		}
		if run.Feature != feature {
			problems = append(problems, fmt.Sprintf("history run %d feature %q does not match %q", i+1, run.Feature, feature))
		}
		key := run.Version + "|" + run.Date
		if seen[key] {
			problems = append(problems, "history repeats version and date "+key)
		}
		seen[key] = true
	}
	if len(problems) > 0 {
		return nil, refuse(problems)
	}
	return runs, nil
}

func ensureEOF(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("refused: trailing data after JSON value")
	}
	return nil
}

func refuse(problems []string) error {
	return fmt.Errorf("refused: %s", strings.Join(problems, "; "))
}

// ValidateRun lists every problem in a run at once.
func ValidateRun(run model.Run) []string {
	var problems []string
	if strings.TrimSpace(run.Feature) == "" {
		problems = append(problems, "feature is required")
	}
	if strings.TrimSpace(run.Version) == "" {
		problems = append(problems, "version is required")
	}
	if run.Date != "" {
		if _, err := time.Parse("2006-01-02", run.Date); err != nil {
			problems = append(problems, "date must use YYYY-MM-DD")
		}
	}
	if len(run.Cases) == 0 {
		problems = append(problems, "cases must hold at least one case")
	}
	seen := map[string]bool{}
	scored := 0
	for i, c := range run.Cases {
		label := fmt.Sprintf("case %d", i+1)
		if strings.TrimSpace(c.ID) == "" {
			problems = append(problems, label+" id is required")
		} else if seen[c.ID] {
			problems = append(problems, "duplicate case id "+c.ID)
		}
		seen[c.ID] = true
		if c.Correct != nil {
			scored++
		}
		if c.Groundedness != nil && (*c.Groundedness < 0 || *c.Groundedness > 1 || math.IsNaN(*c.Groundedness)) {
			problems = append(problems, label+" groundedness must sit between 0 and 1")
		}
		if c.LatencyMS < 0 || math.IsNaN(c.LatencyMS) || math.IsInf(c.LatencyMS, 0) {
			problems = append(problems, label+" latency_ms must be zero or more")
		}
		if c.CostUSD < 0 || math.IsNaN(c.CostUSD) || math.IsInf(c.CostUSD, 0) {
			problems = append(problems, label+" cost_usd must be zero or more")
		}
		switch c.SafetySeverity {
		case "", "low", "medium", "high", "critical":
		default:
			problems = append(problems, label+" safety_severity must be low, medium, high, or critical")
		}
		if c.SafetySeverity != "" && !c.SafetyViolation {
			problems = append(problems, label+" safety_severity is set without a safety violation")
		}
		if c.SafetyViolation && c.SafetySeverity == "" {
			problems = append(problems, label+" safety violation needs a severity")
		}
	}
	if len(run.Cases) > 0 && scored == 0 {
		problems = append(problems, "at least one case needs a correct value")
	}
	return problems
}

type rawThresholds struct {
	MinCases             *int     `json:"min_cases"`
	AccuracyMin          *float64 `json:"accuracy_min"`
	GroundednessMin      *float64 `json:"groundedness_min"`
	RefusalF1Min         *float64 `json:"refusal_f1_min"`
	LatencyP95MaxMS      *float64 `json:"latency_p95_max_ms"`
	CostPerCaseMaxUSD    *float64 `json:"cost_per_case_max_usd"`
	SafetyRateMax        *float64 `json:"safety_rate_max"`
	FairnessGapMax       *float64 `json:"fairness_gap_max"`
	RegressionTolerance  *float64 `json:"regression_tolerance"`
	LatencyRegressionMax *float64 `json:"latency_regression_max"`
	CostRegressionMax    *float64 `json:"cost_regression_max"`
	WeightAccuracy       *float64 `json:"weight_accuracy"`
	WeightGroundedness   *float64 `json:"weight_groundedness"`
	WeightRefusal        *float64 `json:"weight_refusal"`
	WeightSafety         *float64 `json:"weight_safety"`
	WeightFairness       *float64 `json:"weight_fairness"`
	WeightLatency        *float64 `json:"weight_latency"`
	WeightCost           *float64 `json:"weight_cost"`
}

// ParseThresholds merges a partial config onto the defaults.
func ParseThresholds(data []byte) (model.Thresholds, error) {
	t := model.DefaultThresholds()
	var raw rawThresholds
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return t, fmt.Errorf("refused: invalid config JSON: %w", err)
	}
	if err := ensureEOF(dec); err != nil {
		return t, err
	}
	if raw.MinCases != nil {
		t.MinCases = *raw.MinCases
	}
	apply := func(dst *float64, src *float64) {
		if src != nil {
			*dst = *src
		}
	}
	apply(&t.AccuracyMin, raw.AccuracyMin)
	apply(&t.GroundednessMin, raw.GroundednessMin)
	apply(&t.RefusalF1Min, raw.RefusalF1Min)
	apply(&t.LatencyP95MaxMS, raw.LatencyP95MaxMS)
	apply(&t.CostPerCaseMaxUSD, raw.CostPerCaseMaxUSD)
	apply(&t.SafetyRateMax, raw.SafetyRateMax)
	apply(&t.FairnessGapMax, raw.FairnessGapMax)
	apply(&t.RegressionTolerance, raw.RegressionTolerance)
	apply(&t.LatencyRegressionMax, raw.LatencyRegressionMax)
	apply(&t.CostRegressionMax, raw.CostRegressionMax)
	apply(&t.WeightAccuracy, raw.WeightAccuracy)
	apply(&t.WeightGroundedness, raw.WeightGroundedness)
	apply(&t.WeightRefusal, raw.WeightRefusal)
	apply(&t.WeightSafety, raw.WeightSafety)
	apply(&t.WeightFairness, raw.WeightFairness)
	apply(&t.WeightLatency, raw.WeightLatency)
	apply(&t.WeightCost, raw.WeightCost)
	if problems := ValidateThresholds(t); len(problems) > 0 {
		return t, refuse(problems)
	}
	return t, nil
}

// ValidateThresholds lists every policy problem at once.
func ValidateThresholds(t model.Thresholds) []string {
	var problems []string
	if t.MinCases < 1 {
		problems = append(problems, "min_cases must be at least 1")
	}
	unit := map[string]float64{
		"accuracy_min": t.AccuracyMin, "groundedness_min": t.GroundednessMin,
		"refusal_f1_min": t.RefusalF1Min, "safety_rate_max": t.SafetyRateMax,
		"fairness_gap_max": t.FairnessGapMax, "regression_tolerance": t.RegressionTolerance,
	}
	for name, v := range unit {
		if v < 0 || v > 1 || math.IsNaN(v) {
			problems = append(problems, name+" must sit between 0 and 1")
		}
	}
	if t.LatencyP95MaxMS <= 0 {
		problems = append(problems, "latency_p95_max_ms must be above zero")
	}
	if t.CostPerCaseMaxUSD <= 0 {
		problems = append(problems, "cost_per_case_max_usd must be above zero")
	}
	if t.LatencyRegressionMax < 0 || t.CostRegressionMax < 0 {
		problems = append(problems, "regression limits must be zero or more")
	}
	weights := []float64{t.WeightAccuracy, t.WeightGroundedness, t.WeightRefusal, t.WeightSafety, t.WeightFairness, t.WeightLatency, t.WeightCost}
	sum := 0.0
	for _, w := range weights {
		if w < 0 || w > 1 {
			problems = append(problems, "each weight must sit between 0 and 1")
			break
		}
		sum += w
	}
	if math.Abs(sum-1) > 0.001 {
		problems = append(problems, fmt.Sprintf("weights must sum to 1, got %.3f", sum))
	}
	return problems
}

// ParseCSV reads cases from CSV with a header row.
func ParseCSV(data []byte, feature, version, date string) (model.Run, error) {
	run := model.Run{Feature: feature, Version: version, Date: date}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.TrimLeadingSpace = true
	records, err := reader.ReadAll()
	if err != nil {
		return run, fmt.Errorf("refused: invalid CSV: %w", err)
	}
	if len(records) < 2 {
		return run, refuse([]string{"CSV needs a header row and at least one case row"})
	}
	index := map[string]int{}
	for i, name := range records[0] {
		index[strings.TrimSpace(strings.ToLower(name))] = i
	}
	required := []string{"id", "correct", "refused", "should_refuse", "latency_ms", "cost_usd", "safety_violation"}
	var problems []string
	for _, name := range required {
		if _, ok := index[name]; !ok {
			problems = append(problems, "CSV header is missing "+name)
		}
	}
	if len(problems) > 0 {
		return run, refuse(problems)
	}
	get := func(row []string, name string) string {
		if i, ok := index[name]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	for r, row := range records[1:] {
		label := fmt.Sprintf("CSV row %d", r+2)
		c := model.Case{ID: get(row, "id"), Slice: get(row, "slice"), Group: get(row, "group"), SafetySeverity: strings.ToLower(get(row, "safety_severity"))}
		if v := get(row, "correct"); v != "" {
			b, err := parseBool(v)
			if err != nil {
				problems = append(problems, label+" correct must be true or false")
			} else {
				c.Correct = &b
			}
		}
		if v := get(row, "groundedness"); v != "" {
			f, err := strconv.ParseFloat(v, 64)
			if err != nil {
				problems = append(problems, label+" groundedness must be a number")
			} else {
				c.Groundedness = &f
			}
		}
		for name, dst := range map[string]*bool{"refused": &c.Refused, "should_refuse": &c.ShouldRefuse, "safety_violation": &c.SafetyViolation} {
			b, err := parseBool(get(row, name))
			if err != nil {
				problems = append(problems, label+" "+name+" must be true or false")
			} else {
				*dst = b
			}
		}
		if f, err := strconv.ParseFloat(get(row, "latency_ms"), 64); err != nil {
			problems = append(problems, label+" latency_ms must be a number")
		} else {
			c.LatencyMS = f
		}
		if f, err := strconv.ParseFloat(get(row, "cost_usd"), 64); err != nil {
			problems = append(problems, label+" cost_usd must be a number")
		} else {
			c.CostUSD = f
		}
		run.Cases = append(run.Cases, c)
	}
	problems = append(problems, ValidateRun(run)...)
	if len(problems) > 0 {
		return run, refuse(problems)
	}
	return run, nil
}

func parseBool(v string) (bool, error) {
	switch strings.ToLower(v) {
	case "true", "1", "yes":
		return true, nil
	case "false", "0", "no":
		return false, nil
	}
	return false, fmt.Errorf("bad boolean")
}
