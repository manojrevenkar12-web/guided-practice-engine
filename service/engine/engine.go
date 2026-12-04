// Package engine ties the parts together: record answers, plan sessions, and write help that has been checked,
// routed to the cheapest model that passes, and rendered under the Socratic rule.
package engine

import (
	"context"
	"fmt"
	"hash/fnv"
	"math/rand/v2"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/cards"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/mastery"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/models"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/planner"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/store"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/verify"
)

// Design is a set of switches; the lab compares designs on the same students.
type Design struct {
	Name       string            `json:"name"`
	Planner    planner.Config    `json:"planner"`
	Route      bool              `json:"route"`
	Fixed      string            `json:"fixed_model"`
	Escalate   string            `json:"escalate_model"`
	Verify     bool              `json:"verify"`
	Guard      bool              `json:"guard"`
	MaxRetries int               `json:"max_retries"`
	Policy     map[string]string `json:"-"`
}

// Engine serves one design.
type Engine struct {
	D      Design
	P      mastery.Params
	Models map[string]models.Model
	Store  store.Store
	Seed   uint64
}

// Attempt is one answer.
type Attempt struct {
	Topic      string  `json:"topic"`
	Difficulty float64 `json:"difficulty"`
	Correct    bool    `json:"correct"`
}

func (e *Engine) rng(parts ...string) *rand.Rand {
	h := fnv.New64a()
	for _, p := range parts {
		fmt.Fprint(h, p, "|")
	}
	return rand.New(rand.NewPCG(e.Seed, h.Sum64()))
}

// Record folds answers into the student's mastery.
func (e *Engine) Record(ctx context.Context, student string, day int, as []Attempt) (map[string]mastery.State, error) {
	st, err := e.Store.Mastery(ctx, student)
	if err != nil {
		return nil, err
	}
	for _, a := range as {
		st[a.Topic] = e.P.Update(st[a.Topic], day, a.Difficulty, a.Correct)
	}
	return st, e.Store.SaveMastery(ctx, student, st)
}

// Served is an item ready for the student, with its help prepared.
type Served struct {
	Item   curriculum.Item `json:"item"`
	Reason string          `json:"reason"`
	Help   Help            `json:"help"`
}

// Session plans and generates the items for one session; help is prepared for each item and billed only if used.
func (e *Engine) Session(ctx context.Context, student string, req planner.Request) ([]Served, error) {
	st, err := e.Store.Mastery(ctx, student)
	if err != nil {
		return nil, err
	}
	r := e.rng("session", student, fmt.Sprint(req.Today))
	picks := planner.Session(e.D.Planner, e.P, st, req, r)
	out := make([]Served, 0, len(picks))
	for _, pk := range picks {
		it, err := curriculum.Generate(pk.Topic, pk.Difficulty, r)
		if err != nil {
			return nil, err
		}
		if err := e.Store.SaveItem(ctx, it); err != nil {
			return nil, err
		}
		h, err := e.Help(ctx, it, true, e.rng("help", it.ID, student, fmt.Sprint(req.Today)))
		if err != nil {
			return nil, err
		}
		out = append(out, Served{Item: it, Reason: pk.Reason, Help: h})
	}
	return out, nil
}

// Help is a reply to "help me with this", with what it cost and what it got wrong (the last only known in simulation).
type Help struct {
	Cards       []cards.Card `json:"cards"`
	Model       string       `json:"model"`
	Calls       int          `json:"calls"`
	CostUSD     float64      `json:"cost_usd"`
	LatencyMS   float64      `json:"latency_ms"`
	Verified    bool         `json:"verified"`
	Fallback    bool         `json:"fallback"`
	Rejected    int          `json:"rejected"`
	LeakBlocked bool         `json:"leak_blocked"`
	// truth from a simulated model, for the lab only
	ShownWrong       bool `json:"shown_wrong"`
	ShownWrongReason bool `json:"shown_wrong_reason"`
	LeakShown        bool `json:"leak_shown"`
	// the same help asked for before the student tried
	Before struct {
		LeakShown   bool `json:"leak_shown"`
		LeakBlocked bool `json:"leak_blocked"`
		ShownWrong  bool `json:"shown_wrong"`
	} `json:"before"`
}

func (e *Engine) modelFor(topic string, attempt int) (models.Model, error) {
	name := e.D.Fixed
	if e.D.Route {
		if p, ok := e.D.Policy[topic]; ok {
			name = p
		}
	}
	if attempt >= 2 && e.D.Escalate != "" {
		name = e.D.Escalate
	}
	m, ok := e.Models[name]
	if !ok {
		return nil, fmt.Errorf("model %q is not configured", name)
	}
	return m, nil
}

// Help writes help for an item. attempted says whether the student already answered.
func (e *Engine) Help(ctx context.Context, it curriculum.Item, attempted bool, r *rand.Rand) (Help, error) {
	if r == nil {
		r = e.rng("help", it.ID, fmt.Sprint(attempted))
	}
	var h Help
	var accepted *verify.Explanation
	var faults models.Faults
	for a := 0; a <= e.D.MaxRetries; a++ {
		m, err := e.modelFor(it.Topic, a)
		if err != nil {
			return h, err
		}
		ex, u, f, err := m.Explain(ctx, it, r)
		h.Calls++
		h.CostUSD += u.CostUSD
		h.LatencyMS += u.LatencyMS
		h.Model = m.Name()
		if err != nil {
			h.Rejected++
			continue
		}
		if !e.D.Verify {
			accepted, faults = &ex, f
			break
		}
		if rep := verify.Check(it, ex); rep.OK {
			accepted, faults, h.Verified = &ex, f, true
			break
		}
		h.Rejected++
	}
	if accepted == nil {
		// every model attempt failed the check: show the generator's own worked solution, which is right by construction
		ref := verify.Explanation{Hint: models.SafeHint(it), Steps: it.Steps, Answer: it.Answer, Graph: it.Graph}
		accepted, faults, h.Fallback, h.Verified = &ref, models.Faults{}, true, true
		h.Model = "reference"
	}
	out := cards.Render(it, *accepted, attempted, e.D.Guard)
	h.Cards = out.Cards
	h.LeakBlocked = out.LeakBlocked
	h.LeakShown = out.LeakInOutput
	h.ShownWrong = faults.Slip
	h.ShownWrongReason = faults.WrongReason
	if !attempted {
		// before an attempt the guard shows only the first move; a slip later in the solution does not reach the student
		h.ShownWrong = faults.Slip && !e.D.Guard
	}
	before := cards.Render(it, *accepted, false, e.D.Guard)
	h.Before.LeakShown, h.Before.LeakBlocked = before.LeakInOutput, before.LeakBlocked
	h.Before.ShownWrong = faults.Slip && !e.D.Guard
	if it.ID != "" {
		h.Cards = append(h.Cards, cards.Quiz(mustGenerate(it.Topic, it.Difficulty, r)))
	}
	return h, nil
}

func mustGenerate(topic string, d float64, r *rand.Rand) curriculum.Item {
	it, err := curriculum.Generate(topic, d, r)
	if err != nil {
		panic(err)
	}
	return it
}

// Plan returns the day-by-day plan to the exam.
func (e *Engine) Plan(ctx context.Context, student string, req planner.Request) ([]planner.Day, error) {
	st, err := e.Store.Mastery(ctx, student)
	if err != nil {
		return nil, err
	}
	return planner.Plan(e.D.Planner, e.P, st, req, e.rng("plan", student, fmt.Sprint(req.Today))), nil
}
