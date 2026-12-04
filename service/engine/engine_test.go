package engine

import (
	"context"
	"math/rand/v2"
	"testing"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/mastery"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/models"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/planner"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/store"
)

func testEngine(verify, guard bool) *Engine {
	ms := map[string]models.Model{
		"sloppy":   models.Sim{P: models.Profile{Name: "sloppy", PriceUSD: 0.001, SlipBase: 0.6, LeakRate: 0.5}},
		"frontier": models.Sim{P: models.Profile{Name: "frontier", PriceUSD: 0.01, SlipBase: 0.02}},
	}
	return &Engine{
		D: Design{Name: "t", Planner: planner.Default, Fixed: "sloppy", Escalate: "frontier", Verify: verify, Guard: guard, MaxRetries: 2},
		P: mastery.Default, Models: ms, Store: store.NewMemory(1000), Seed: 1,
	}
}

func TestCheckedHelpNeverShowsASlip(t *testing.T) {
	e := testEngine(true, true)
	r := rand.New(rand.NewPCG(1, 2))
	wrong, fallbacks := 0, 0
	for i := 0; i < 500; i++ {
		it, _ := curriculum.Generate(curriculum.Topics[i%10].ID, 0.5, r)
		h, err := e.Help(context.Background(), it, true, r)
		if err != nil {
			t.Fatal(err)
		}
		if h.ShownWrong {
			wrong++
		}
		if h.Fallback {
			fallbacks++
		}
		if h.Calls > 3 {
			t.Fatal("more calls than retries allow")
		}
	}
	if wrong > 5 {
		t.Fatalf("checked help showed %d wrong solutions in 500", wrong)
	}
	unchecked := testEngine(false, true)
	w2 := 0
	for i := 0; i < 500; i++ {
		it, _ := curriculum.Generate(curriculum.Topics[i%10].ID, 0.5, r)
		h, _ := unchecked.Help(context.Background(), it, true, r)
		if h.ShownWrong {
			w2++
		}
	}
	if w2 < 200 {
		t.Fatalf("without the check a 60%% slip model should show many wrong solutions, got %d", w2)
	}
}

func TestRecordAndSessionUseTheStore(t *testing.T) {
	e := testEngine(true, true)
	ctx := context.Background()
	st, err := e.Record(ctx, "s1", 0, []Attempt{{"linear_equations", 0.5, false}, {"linear_equations", 0.4, false}})
	if err != nil || st["linear_equations"].Attempts != 2 {
		t.Fatalf("record: %v %+v", err, st)
	}
	req := planner.Request{Course: []string{"fractions", "linear_equations", "linear_graphs"}, ExamDay: 20, Today: 1, Items: 5,
		ExamWeights: map[string]float64{"fractions": 0.2, "linear_equations": 0.4, "linear_graphs": 0.4}}
	served, err := e.Session(ctx, "s1", req)
	if err != nil || len(served) != 5 {
		t.Fatalf("session: %v %d", err, len(served))
	}
	if _, err := e.Store.Item(ctx, served[0].Item.ID); err != nil {
		t.Fatal("served items must be stored for later help requests")
	}
	again, _ := e.Session(ctx, "s1", req)
	if again[0].Item.ID != served[0].Item.ID {
		t.Fatal("the same student, day and state should get the same session")
	}
}
