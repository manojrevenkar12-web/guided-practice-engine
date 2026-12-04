// Package router measures every model on every topic through the same check the engine uses, then picks, per topic, the
// cheapest model whose answers pass often enough. Calibration runs on its own seeds, never on the evaluation years.
package router

import (
	"context"
	"math/rand/v2"
	"sort"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/models"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/verify"
)

// Stat is one model on one topic.
type Stat struct {
	Model     string  `json:"model"`
	Topic     string  `json:"topic"`
	N         int     `json:"n"`
	FirstPass float64 `json:"first_pass"`
	Uncaught  float64 `json:"uncaught"`
	CostCall  float64 `json:"cost_per_call"`
	LatencyMS float64 `json:"latency_ms"`
}

// Calibrate measures first-pass rate and uncaught-error rate per model and topic.
func Calibrate(ms []models.Model, n int, seed uint64) []Stat {
	var out []Stat
	for mi, m := range ms {
		for ti, t := range curriculum.Topics {
			r := rand.New(rand.NewPCG(seed, uint64(mi*100+ti)))
			s := Stat{Model: m.Name(), Topic: t.ID, N: n}
			pass, uncaught := 0, 0
			for i := 0; i < n; i++ {
				it, _ := curriculum.Generate(t.ID, r.Float64(), r)
				ex, u, f, err := m.Explain(context.Background(), it, r)
				s.CostCall += u.CostUSD / float64(n)
				s.LatencyMS += u.LatencyMS / float64(n)
				if err != nil {
					continue
				}
				if verify.Check(it, ex).OK {
					pass++
					if f.Slip {
						uncaught++
					}
				}
			}
			s.FirstPass = float64(pass) / float64(n)
			s.Uncaught = float64(uncaught) / float64(n)
			out = append(out, s)
		}
	}
	return out
}

// Rule is the routing constraint.
type Rule struct {
	MinFirstPass float64 `json:"min_first_pass"`
	MaxUncaught  float64 `json:"max_uncaught"`
	Retries      int     `json:"retries"`
}

// ExpectedCost is the cost of one shown answer: the model is retried, then escalated to the fallback model.
func ExpectedCost(s Stat, escalate Stat, retries int) float64 {
	c, pFail := 0.0, 1.0
	for a := 0; a <= retries; a++ {
		if a < 2 {
			c += pFail * s.CostCall
			pFail *= 1 - s.FirstPass
		} else {
			c += pFail * escalate.CostCall
			pFail *= 1 - escalate.FirstPass
		}
	}
	return c
}

// Choose picks a model per topic; escalate is the model used on the last retry.
func Choose(stats []Stat, rule Rule, escalate string) map[string]string {
	by := map[string][]Stat{}
	esc := map[string]Stat{}
	for _, s := range stats {
		by[s.Topic] = append(by[s.Topic], s)
		if s.Model == escalate {
			esc[s.Topic] = s
		}
	}
	policy := map[string]string{}
	for topic, ss := range by {
		sort.Slice(ss, func(i, j int) bool {
			return ExpectedCost(ss[i], esc[topic], rule.Retries) < ExpectedCost(ss[j], esc[topic], rule.Retries)
		})
		policy[topic] = escalate
		for _, s := range ss {
			if s.FirstPass >= rule.MinFirstPass && s.Uncaught <= rule.MaxUncaught {
				policy[topic] = s.Model
				break
			}
		}
	}
	return policy
}
