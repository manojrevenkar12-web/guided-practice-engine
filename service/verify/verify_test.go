package verify

import (
	"math/rand/v2"
	"testing"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
)

func reference(it curriculum.Item) Explanation {
	return Explanation{Hint: "Start with the first step.", Steps: it.Steps, Answer: it.Answer, Graph: it.Graph}
}

func TestEveryGeneratedReferenceSolutionPasses(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, tp := range curriculum.Topics {
		for i := 0; i < 300; i++ {
			d := float64(i%10) / 9
			it, err := curriculum.Generate(tp.ID, d, r)
			if err != nil {
				t.Fatal(err)
			}
			if rep := Check(it, reference(it)); !rep.OK {
				t.Fatalf("%s d=%.1f %q: reference failed: %v", tp.ID, d, it.Prompt, rep.Reasons)
			}
		}
	}
}

func TestArithmeticSlipIsCaught(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	it, _ := curriculum.Generate("linear_equations", 0.5, r)
	ex := reference(it)
	ex.Steps = append([]curriculum.Step(nil), ex.Steps...)
	ex.Steps[1].Math = ex.Steps[1].Math + " + 1"
	rep := Check(it, ex)
	if rep.OK || len(rep.FailedSteps) != 1 || rep.FailedSteps[0] != 1 {
		t.Fatalf("slip in step 2 not caught precisely: %+v", rep)
	}
}

func TestWrongAnswerAndWrongGraphAreCaught(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	it, _ := curriculum.Generate("linear_graphs", 0.3, r)
	ex := reference(it)
	ex.Answer = "y = 100x + 1"
	if Check(it, ex).OK {
		t.Fatal("wrong final answer passed")
	}
	ex = reference(it)
	g := *ex.Graph
	g.Fn = g.Fn + " + 1"
	ex.Graph = &g
	if Check(it, ex).OK {
		t.Fatal("shifted graph passed")
	}
}

func TestNumbers(t *testing.T) {
	got := Numbers("x = -3 or x = 5/2, f'(x) = 6x^2")
	want := []float64{-3, 2.5, 6}
	if !sameSet(got, want) {
		t.Fatalf("Numbers = %v", got)
	}
}
