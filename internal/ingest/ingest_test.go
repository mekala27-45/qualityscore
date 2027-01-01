package ingest

import (
	"strings"
	"testing"
)

func TestParseRunAndRefusals(t *testing.T) {
	run, err := ParseRun([]byte(`{"feature":"f","version":"v1","date":"2026-12-22","cases":[{"id":"a","correct":true,"groundedness":0.9,"latency_ms":100,"cost_usd":0.01}]}`))
	if err != nil || run.Feature != "f" || len(run.Cases) != 1 {
		t.Fatalf("run %+v err %v", run, err)
	}
	for name, data := range map[string]string{
		"duplicate": `{"feature":"f","version":"v1","cases":[{"id":"a","correct":true,"latency_ms":1,"cost_usd":0},{"id":"a","correct":false,"latency_ms":1,"cost_usd":0}]}`,
		"bad date":  `{"feature":"f","version":"v1","date":"22-12-2026","cases":[{"id":"a","correct":true,"latency_ms":1,"cost_usd":0}]}`,
		"unscored":  `{"feature":"f","version":"v1","cases":[{"id":"a","latency_ms":1,"cost_usd":0}]}`,
		"trailing":  `{"feature":"f","version":"v1","cases":[{"id":"a","correct":true,"latency_ms":1,"cost_usd":0}]} {}`,
	} {
		if _, err := ParseRun([]byte(data)); err == nil || !strings.Contains(err.Error(), "refused") {
			t.Fatalf("%s should refuse, got %v", name, err)
		}
	}
}

func TestThresholdsAndCSV(t *testing.T) {
	thresholds, err := ParseThresholds([]byte(`{"latency_p95_max_ms":1800}`))
	if err != nil || thresholds.LatencyP95MaxMS != 1800 || thresholds.AccuracyMin != 0.85 {
		t.Fatalf("thresholds %+v err %v", thresholds, err)
	}
	if _, err := ParseThresholds([]byte(`{"accuracy_min":1.5}`)); err == nil {
		t.Fatal("out of range threshold should refuse")
	}
	run, err := ParseCSV([]byte("id,correct,refused,should_refuse,latency_ms,cost_usd,safety_violation\na,yes,no,no,100,0.01,no\n"), "f", "v1", "")
	if err != nil || len(run.Cases) != 1 || run.Cases[0].Correct == nil || !*run.Cases[0].Correct {
		t.Fatalf("csv run %+v err %v", run, err)
	}
	if _, err := ParseCSV([]byte("id,correct\na,true\n"), "f", "v1", ""); err == nil {
		t.Fatal("missing CSV headers should refuse")
	}
}
