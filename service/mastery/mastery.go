// Package mastery estimates what a student knows per topic from their answers alone: Bayesian knowledge tracing with
// difficulty-dependent slip and guess, and forgetting between days.
package mastery

import "math"

// Params are the tracing parameters, set in config and fitted on dev years.
type Params struct {
	Init       float64 `json:"init"`
	Learn      float64 `json:"learn"`
	ForgetDay  float64 `json:"forget_per_day"`
	SlipBase   float64 `json:"slip_base"`
	SlipDiff   float64 `json:"slip_per_difficulty"`
	GuessBase  float64 `json:"guess_base"`
	GuessDiff  float64 `json:"guess_per_difficulty"`
	PrereqPull float64 `json:"prereq_pull"`
}

// Default parameters.
var Default = Params{Init: 0.3, Learn: 0.12, ForgetDay: 0.015, SlipBase: 0.06, SlipDiff: 0.14, GuessBase: 0.3, GuessDiff: 0.25, PrereqPull: 0.5}

// State is the belief about one topic.
type State struct {
	P        float64 `json:"p"`
	LastDay  int     `json:"last_day"`
	Attempts int     `json:"attempts"`
	Correct  int     `json:"correct"`
}

func (p Params) slip(d float64) float64  { return p.SlipBase + p.SlipDiff*d }
func (p Params) guess(d float64) float64 { return math.Max(0.02, p.GuessBase-p.GuessDiff*d) }

// Decay applies forgetting up to day.
func (p Params) Decay(s State, day int) State {
	if s.Attempts == 0 || day <= s.LastDay {
		return s
	}
	s.P *= math.Pow(1-p.ForgetDay, float64(day-s.LastDay))
	s.LastDay = day
	return s
}

// Update folds in one answer at difficulty d on day.
func (p Params) Update(s State, day int, d float64, correct bool) State {
	if s.Attempts == 0 && s.P == 0 {
		s.P = p.Init
	}
	s = p.Decay(s, day)
	sl, g := p.slip(d), p.guess(d)
	var post float64
	if correct {
		post = s.P * (1 - sl) / (s.P*(1-sl) + (1-s.P)*g)
	} else {
		post = s.P * sl / (s.P*sl + (1-s.P)*(1-g))
	}
	s.P = post + (1-post)*p.Learn
	s.LastDay = day
	s.Attempts++
	if correct {
		s.Correct++
	}
	return s
}

// PCorrect predicts the chance of a right answer at difficulty d.
func (p Params) PCorrect(s State, d float64) float64 {
	k := s.P
	if s.Attempts == 0 && k == 0 {
		k = p.Init
	}
	return k*(1-p.slip(d)) + (1-k)*p.guess(d)
}

// DifficultyFor picks the difficulty whose predicted success is closest to target (the "productive struggle" band).
func (p Params) DifficultyFor(s State, target float64) float64 {
	best, bestGap := 0.5, math.Inf(1)
	for i := 0; i <= 18; i++ {
		d := 0.05 + 0.05*float64(i)
		if gap := math.Abs(p.PCorrect(s, d) - target); gap < bestGap {
			best, bestGap = d, gap
		}
	}
	return best
}

// Known returns the belief, with an unseen topic starting from Init pulled toward its prerequisites' beliefs.
func (p Params) Known(s State, prereqs []float64) float64 {
	if s.Attempts > 0 {
		return s.P
	}
	if len(prereqs) == 0 {
		return p.Init
	}
	m := 1.0
	for _, q := range prereqs {
		m = math.Min(m, q)
	}
	return p.Init * (1 - p.PrereqPull + p.PrereqPull*m/math.Max(p.Init, 0.01))
}
