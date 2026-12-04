package router

import (
	"testing"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/models"
)

func TestRouterPicksTheCheapestModelThatPasses(t *testing.T) {
	ms := []models.Model{
		models.Sim{P: models.Profile{Name: "frontier", PriceUSD: 0.01, SlipBase: 0.01}},
		models.Sim{P: models.Profile{Name: "cheap-bad", PriceUSD: 0.0001, SlipBase: 0.5}},
		models.Sim{P: models.Profile{Name: "cheap-good", PriceUSD: 0.001, SlipBase: 0.03}},
	}
	stats := Calibrate(ms, 200, 3)
	policy := Choose(stats, Rule{MinFirstPass: 0.85, MaxUncaught: 0.01, Retries: 2}, "frontier")
	for topic, m := range policy {
		if m != "cheap-good" {
			t.Fatalf("%s routed to %s", topic, m)
		}
	}
}

func TestExpectedCostIncludesRetriesAndEscalation(t *testing.T) {
	s := Stat{CostCall: 1, FirstPass: 0.5}
	esc := Stat{CostCall: 10, FirstPass: 1}
	// 1 + 0.5*1 + 0.25*10
	if got := ExpectedCost(s, esc, 2); got != 4 {
		t.Fatalf("expected cost %v", got)
	}
}
