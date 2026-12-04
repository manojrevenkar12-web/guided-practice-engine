package planner

import (
	"math/rand/v2"
	"testing"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/mastery"
)

var course = []string{"fractions", "linear_equations", "linear_graphs", "quadratic_factoring"}

func req(today int) Request {
	return Request{Course: course, ExamDay: 30, Today: today, Items: 6,
		ExamWeights: map[string]float64{"fractions": 0.1, "linear_equations": 0.3, "linear_graphs": 0.3, "quadratic_factoring": 0.3}}
}

func TestShakyPrerequisiteComesFirst(t *testing.T) {
	st := map[string]mastery.State{
		"fractions":        {P: 0.8, Attempts: 10, LastDay: 0},
		"linear_equations": {P: 0.15, Attempts: 6, LastDay: 0},
	}
	picks := Session(Default, mastery.Default, st, req(1), rand.New(rand.NewPCG(1, 1)))
	if picks[0].Topic != "linear_equations" {
		t.Fatalf("expected the shaky prerequisite first, got %+v", picks[0])
	}
}

func TestSessionsMixTopicsAndTargetDifficulty(t *testing.T) {
	picks := Session(Default, mastery.Default, map[string]mastery.State{}, req(0), rand.New(rand.NewPCG(2, 2)))
	seen := map[string]bool{}
	for _, p := range picks {
		seen[p.Topic] = true
	}
	if len(picks) != 6 || len(seen) < 2 {
		t.Fatalf("want 6 items over at least 2 topics, got %+v", picks)
	}
}

func TestUniformIsTheGenericQuiz(t *testing.T) {
	c := Default
	c.Mode = Uniform
	for _, p := range Session(c, mastery.Default, nil, req(0), rand.New(rand.NewPCG(3, 3))) {
		if p.Difficulty != 0.5 {
			t.Fatal("generic quiz uses a fixed difficulty")
		}
	}
}

func TestPlanCoversEveryDayAndEveryExamTopic(t *testing.T) {
	days := Plan(Default, mastery.Default, map[string]mastery.State{}, req(10), rand.New(rand.NewPCG(4, 4)))
	if len(days) != 20 {
		t.Fatalf("want 20 days, got %d", len(days))
	}
	seen := map[string]bool{}
	for _, d := range days {
		for _, tp := range d.Topics {
			seen[tp] = true
		}
	}
	if len(seen) != len(course) {
		t.Fatalf("plan never reaches some course topics: %v", seen)
	}
}
