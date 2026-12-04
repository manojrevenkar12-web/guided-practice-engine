package pgstore

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/config"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/engine"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/planner"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/store"
)

func open(t *testing.T) *Store {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("migrate is not idempotent: %v", err)
	}
	return s
}

func TestRoundTrips(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	it, _ := curriculum.Generate("quadratic_factoring", 0.5, rand.New(rand.NewPCG(1, 1)))
	if err := s.SaveItem(ctx, it); err != nil {
		t.Fatal(err)
	}
	got, err := s.Item(ctx, it.ID)
	if err != nil || got.Answer != it.Answer || got.Graph == nil || len(got.Steps) != len(it.Steps) {
		t.Fatalf("item round trip: %v %+v", err, got)
	}
	if _, err := s.Item(ctx, "missing"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := s.Log(ctx, store.Event{Kind: "exposure", Student: "s1", Arm: "guided", OK: true}); err != nil {
		t.Fatal(err)
	}
}

func TestEngineOnPostgres(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	l, err := config.Load("../config")
	if err != nil {
		t.Fatal(err)
	}
	e, err := l.Engine("guided", s, 1)
	if err != nil {
		t.Fatal(err)
	}
	st, err := e.Record(ctx, "pg-student", 0, []engine.Attempt{{Topic: "fractions", Difficulty: 0.4, Correct: true}})
	if err != nil || st["fractions"].Attempts < 1 {
		t.Fatalf("record: %v", err)
	}
	again, err := s.Mastery(ctx, "pg-student")
	if err != nil || again["fractions"].P != st["fractions"].P {
		t.Fatalf("mastery not persisted: %v %+v", err, again)
	}
	served, err := e.Session(ctx, "pg-student", planner.Request{Course: []string{"fractions", "percentages"}, ExamDay: 10, Today: 1, Items: 3,
		ExamWeights: map[string]float64{"fractions": 0.5, "percentages": 0.5}})
	if err != nil || len(served) != 3 {
		t.Fatalf("session: %v", err)
	}
	if _, err := s.Item(ctx, served[0].Item.ID); err != nil {
		t.Fatal("served item not stored")
	}
}
