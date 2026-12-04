package cards

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/verify"
)

func TestGuardNeverShowsTheAnswerBeforeAnAttempt(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 1))
	for _, tp := range curriculum.Topics {
		it, _ := curriculum.Generate(tp.ID, 0.5, r)
		ex := verify.Explanation{Hint: "Hint. The answer is " + it.Answer, Steps: it.Steps, Answer: it.Answer, Graph: it.Graph}
		out := Render(it, ex, false, true)
		if !out.LeakBlocked {
			t.Fatalf("%s: leak not blocked", tp.ID)
		}
		for _, c := range out.Cards {
			if c.Kind == "answer" || strings.Contains(c.Body, it.Answer) || (c.Graph != nil && len(c.Graph.Points) > 0) {
				t.Fatalf("%s: answer visible before an attempt: %+v", tp.ID, c)
			}
		}
		full := Render(it, ex, true, true)
		if full.Cards[len(full.Cards)-1].Kind != "answer" {
			t.Fatalf("%s: after an attempt the answer card should come last", tp.ID)
		}
	}
}

func TestWithoutGuardTheLeakReachesTheStudent(t *testing.T) {
	r := rand.New(rand.NewPCG(2, 2))
	it, _ := curriculum.Generate("fractions", 0.3, r)
	ex := verify.Explanation{Hint: "It is " + it.Answer, Steps: it.Steps, Answer: it.Answer}
	if out := Render(it, ex, false, false); !out.LeakInOutput {
		t.Fatal("expected the leak to be reported")
	}
}

func TestQuizHasExactlyOneRightOption(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 3))
	for _, tp := range curriculum.Topics {
		it, _ := curriculum.Generate(tp.ID, 0.6, r)
		q := Quiz(it)
		right := 0
		for _, o := range q.Options {
			if o == it.Answer {
				right++
			}
		}
		if right != 1 || q.Options[q.Correct] != it.Answer {
			t.Fatalf("%s: quiz %+v", tp.ID, q)
		}
	}
}
