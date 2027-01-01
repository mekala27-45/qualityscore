package gates

import (
	"testing"

	"github.com/mekala27-45/qualityscore/internal/model"
	"github.com/mekala27-45/qualityscore/internal/sample"
)

func TestShipHoldAndCaution(t *testing.T) {
	tPolicy := model.DefaultThresholds()
	base := sample.Baseline()
	ship := Score(sample.Current(), &base, sample.History(), tPolicy)
	if ship.Verdict != "ship" || ship.Score != 94.16 || ship.Grade != "A" {
		t.Fatalf("ship card %+v", ship)
	}
	hold := Score(sample.Unsafe(), &base, nil, tPolicy)
	if hold.Verdict != "hold" {
		t.Fatalf("unsafe verdict %s", hold.Verdict)
	}
	slowPolicy := tPolicy
	slowPolicy.LatencyP95MaxMS = 1000
	caution := Score(sample.Current(), &base, nil, slowPolicy)
	if caution.Verdict != "ship with caution" {
		t.Fatalf("slow verdict %s reasons %v", caution.Verdict, caution.Reasons)
	}
}

func TestGradeBands(t *testing.T) {
	cases := map[float64]string{95: "A", 85: "B", 75: "C", 65: "D", 55: "F"}
	for score, want := range cases {
		if Grade(score) != want {
			t.Fatalf("grade %.0f = %s want %s", score, Grade(score), want)
		}
	}
}
