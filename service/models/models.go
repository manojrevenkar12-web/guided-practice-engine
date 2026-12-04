// Package models is the model layer: a Model writes an explanation for an item. Simulated models stand in for the
// providers in measured runs and make the kinds of mistakes real ones make (arithmetic slips, a wrong final answer,
// a wrong reason in words, giving the answer away); HTTP clients for real providers sit beside them in clients.go.
package models

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/verify"
)

// Usage is what one call cost.
type Usage struct {
	Model     string  `json:"model"`
	CostUSD   float64 `json:"cost_usd"`
	LatencyMS float64 `json:"latency_ms"`
}

// Faults records what a simulated model got wrong. Only the lab reads it; the engine never does.
type Faults struct {
	Slip        bool `json:"slip"`
	WrongReason bool `json:"wrong_reason"`
	Leak        bool `json:"leak"`
}

// Model writes an explanation for an item.
type Model interface {
	Name() string
	Explain(ctx context.Context, it curriculum.Item, r *rand.Rand) (verify.Explanation, Usage, Faults, error)
}

// Profile describes a simulated model. Error rates rise with difficulty; a tuned model is good only on its topics.
type Profile struct {
	Name         string   `json:"name"`
	Tier         string   `json:"tier"`
	PriceUSD     float64  `json:"price_usd_per_call"`
	LatencyMS    float64  `json:"latency_ms"`
	SlipBase     float64  `json:"slip_base"`
	SlipPerDiff  float64  `json:"slip_per_difficulty"`
	ReasonErr    float64  `json:"wrong_reason_rate"`
	LeakRate     float64  `json:"leak_rate"`
	TunedTopics  []string `json:"tuned_topics,omitempty"`
	OffTopicSlip float64  `json:"off_topic_slip,omitempty"`
}

// Sim is a simulated model.
type Sim struct{ P Profile }

func (s Sim) Name() string { return s.P.Name }

func (s Sim) slipRate(it curriculum.Item) float64 {
	p := s.P.SlipBase + s.P.SlipPerDiff*it.Difficulty
	if len(s.P.TunedTopics) > 0 {
		in := false
		for _, t := range s.P.TunedTopics {
			in = in || t == it.Topic
		}
		if !in {
			p = s.P.OffTopicSlip + s.P.SlipPerDiff*it.Difficulty
		}
	}
	return p
}

var rhsNum = regexp.MustCompile(`-?\d+`)

// slip changes one number on the right-hand side of a step, the way a model drops a sign or adds wrongly.
func slip(st curriculum.Step, r *rand.Rand) curriculum.Step {
	l, rhs, ok := strings.Cut(st.Math, "=")
	if !ok {
		return st
	}
	locs := rhsNum.FindAllStringIndex(rhs, -1)
	if len(locs) == 0 {
		return st
	}
	loc := locs[r.IntN(len(locs))]
	v, _ := strconv.Atoi(rhs[loc[0]:loc[1]])
	delta := 1 + r.IntN(3)
	if r.IntN(2) == 0 {
		delta = -delta
	}
	if v+delta == 0 {
		delta = -2 * v
		if delta == 0 {
			delta = 1
		}
	}
	rhs = rhs[:loc[0]] + strconv.Itoa(v+delta) + rhs[loc[1]:]
	st.Math = l + "=" + rhs
	return st
}

var swaps = [][2]string{{"Subtract", "Add"}, {"Divide", "Multiply"}, {"multiply", "divide"}, {"Add", "Subtract"}, {"down", "up"}, {"+ sign", "- sign"}}

func (s Sim) Explain(_ context.Context, it curriculum.Item, r *rand.Rand) (verify.Explanation, Usage, Faults, error) {
	ex := verify.Explanation{Hint: hintFor(it), Answer: it.Answer, Graph: it.Graph}
	ex.Steps = append([]curriculum.Step(nil), it.Steps...)
	var f Faults
	if r.Float64() < s.slipRate(it) {
		f.Slip = true
		i := r.IntN(len(ex.Steps))
		ex.Steps[i] = slip(ex.Steps[i], r)
		// a slip in the last step usually carries into the final answer
		if i == len(ex.Steps)-1 && r.Float64() < 0.7 {
			ex.Answer = slip(curriculum.Step{Math: "a =" + ex.Answer}, r).Math[3:]
		}
		if it.Graph != nil && r.Float64() < 0.3 {
			g := *it.Graph
			g.Fn = slip(curriculum.Step{Math: "y =" + g.Fn}, r).Math[3:]
			ex.Graph = &g
		}
	}
	if r.Float64() < s.P.ReasonErr {
		for i, st := range ex.Steps {
			done := false
			for _, sw := range swaps {
				if strings.Contains(st.Text, sw[0]) {
					ex.Steps[i].Text = strings.Replace(st.Text, sw[0], sw[1], 1)
					f.WrongReason, done = true, true
					break
				}
			}
			if done {
				break
			}
		}
	}
	if r.Float64() < s.P.LeakRate {
		f.Leak = true
		ex.Hint = fmt.Sprintf("%s The answer is %s.", ex.Hint, it.Answer)
	}
	lat := s.P.LatencyMS * (0.8 + 0.4*r.Float64())
	return ex, Usage{Model: s.P.Name, CostUSD: s.P.PriceUSD, LatencyMS: lat}, f, nil
}

var topicHints = map[string]string{
	"fractions":           "What denominator could both fractions share?",
	"percentages":         "Turn the percentage into a fraction out of 100 first.",
	"linear_equations":    "Which number is added to the x term? Undo that first.",
	"probability":         "What is the chance the first counter is red? Then how many are left?",
	"statistics":          "Start by adding up all the values.",
	"linear_graphs":       "How much does y change when x goes up by one?",
	"simultaneous":        "Can you add or subtract the equations so one letter disappears?",
	"quadratic_factoring": "Look for two numbers that multiply to the constant and add to the middle coefficient.",
	"quadratic_formula":   "Write down a, b and c, then work out b^2 - 4ac.",
	"derivatives":         "For each term, bring the power down in front and lower it by one.",
}

func hintFor(it curriculum.Item) string { return topicHints[it.Topic] }

// SafeHint is the hint the engine falls back to when a model's hint gives the answer away.
func SafeHint(it curriculum.Item) string { return hintFor(it) }

// LoadProfiles reads simulated model profiles from a JSON file.
func LoadProfiles(path string) ([]Profile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var ps []Profile
	if err := json.Unmarshal(b, &ps); err != nil {
		return nil, err
	}
	if len(ps) == 0 {
		return nil, fmt.Errorf("%s lists no models", path)
	}
	return ps, nil
}
