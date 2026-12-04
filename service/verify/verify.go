// Package verify checks a model-written explanation against the item's truth before a student sees it: every step is
// evaluated numerically, the final answer is compared with the exact solution, and a graph must pass through its points.
package verify

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/expr"
)

// Explanation is what a model returns for an item: a first nudge, worked steps, the final answer and an optional graph.
type Explanation struct {
	Hint   string            `json:"hint"`
	Steps  []curriculum.Step `json:"steps"`
	Answer string            `json:"answer"`
	Graph  *curriculum.Graph `json:"graph,omitempty"`
}

// Report says whether the explanation may be shown, and why not.
type Report struct {
	OK          bool     `json:"ok"`
	FailedSteps []int    `json:"failed_steps"`
	Reasons     []string `json:"reasons"`
}

func (r *Report) fail(i int, why string) {
	r.OK = false
	if i >= 0 {
		r.FailedSteps = append(r.FailedSteps, i)
	}
	r.Reasons = append(r.Reasons, why)
}

var numRe = regexp.MustCompile(`-?\d+(?:\.\d+)?(?:/\d+)?`)

// Numbers pulls the numeric values out of an answer such as "x = 3 or x = -2" or "7/12".
func Numbers(s string) []float64 {
	// drop exponents like x^2 so the 2 is not read as a value
	s = regexp.MustCompile(`\^\d+`).ReplaceAllString(s, "")
	// "y = -2x - 4" means c = -4: attach a spaced sign to the number after it
	s = regexp.MustCompile(`([+-])\s+(\d)`).ReplaceAllString(s, "$1$2")
	var out []float64
	for _, m := range numRe.FindAllString(s, -1) {
		if p, q, ok := strings.Cut(m, "/"); ok {
			a, _ := strconv.ParseFloat(p, 64)
			b, _ := strconv.ParseFloat(q, 64)
			if b != 0 {
				out = append(out, a/b)
			}
			continue
		}
		v, _ := strconv.ParseFloat(m, 64)
		out = append(out, v)
	}
	return out
}

func sameSet(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	used := make([]bool, len(b))
	for _, x := range a {
		found := false
		for j, y := range b {
			if !used[j] && expr.Close(x, y) {
				used[j], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func holdsAtSolutions(e expr.Equation, sols []map[string]float64) (bool, error) {
	if len(sols) == 0 {
		return false, fmt.Errorf("no solution to check an equation step against")
	}
	for _, env := range sols {
		r, err := e.Residual(env)
		if err != nil {
			return false, err
		}
		if math.Abs(r) > 1e-6 {
			return false, nil
		}
	}
	return true, nil
}

// Check verifies an explanation for an item whose truth is known.
func Check(it curriculum.Item, ex Explanation) Report {
	r := Report{OK: true}
	if len(ex.Steps) == 0 {
		r.fail(-1, "no steps")
	}
	for i, s := range ex.Steps {
		eq, err := expr.ParseEquation(s.Math)
		if err != nil {
			r.fail(i, fmt.Sprintf("step %d does not parse: %v", i+1, err))
			continue
		}
		var ok bool
		switch s.Kind {
		case "identity":
			ok, err = eq.Identity()
		case "equation":
			// an equation step in a quadratic may hold at only one root; the item marks which steps must hold at all
			ok, err = holdsAtSolutions(eq, it.Solutions)
		default:
			err = fmt.Errorf("unknown step kind %q", s.Kind)
		}
		if err != nil {
			r.fail(i, fmt.Sprintf("step %d: %v", i+1, err))
		} else if !ok {
			r.fail(i, fmt.Sprintf("step %d is wrong: %s", i+1, s.Math))
		}
	}
	if got := Numbers(ex.Answer); !sameSet(got, it.Values) {
		r.fail(-1, fmt.Sprintf("final answer %q does not match the solution", ex.Answer))
	}
	if it.Graph != nil {
		if ex.Graph == nil {
			r.fail(-1, "graph missing")
		} else if why := checkGraph(*it.Graph, *ex.Graph); why != "" {
			r.fail(-1, why)
		}
	}
	return r
}

func checkGraph(truth, g curriculum.Graph) string {
	f, err := expr.Parse(g.Fn)
	if err != nil {
		return "graph function does not parse"
	}
	t, _ := expr.Parse(truth.Fn)
	for _, x := range expr.SamplePoints {
		a, err1 := f.Eval(map[string]float64{"x": x})
		b, err2 := t.Eval(map[string]float64{"x": x})
		if err1 != nil || err2 != nil || !expr.Close(a, b) {
			return "graph shows a different function"
		}
	}
	for _, p := range g.Points {
		y, err := f.Eval(map[string]float64{"x": p[0]})
		if err != nil || !expr.Close(y, p[1]) {
			return fmt.Sprintf("point (%g, %g) is not on the graph", p[0], p[1])
		}
	}
	if g.XMin >= g.XMax {
		return "graph has an empty x range"
	}
	return ""
}
