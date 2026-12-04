// Package planner decides what a student practises: which topics this session, at what difficulty, and a day-by-day
// plan to the exam. It sees only the mastery beliefs, the course, the exam date and the exam weights.
package planner

import (
	"math"
	"math/rand/v2"
	"sort"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/mastery"
)

// Mode is how topics are chosen.
type Mode string

const (
	Uniform Mode = "uniform" // today's generic quiz: any course topic, fixed difficulty
	Weakest Mode = "weakest" // lowest belief first, ignoring the exam
	Exam    Mode = "exam"    // exam value per item, prerequisites first, spaced review
)

// Request is one session to plan.
type Request struct {
	Course      []string           `json:"course"`
	ExamDay     int                `json:"exam_day"`
	Today       int                `json:"today"`
	ExamWeights map[string]float64 `json:"exam_weights"`
	Items       int                `json:"items"`
}

// Pick is one item to serve.
type Pick struct {
	Topic      string  `json:"topic"`
	Difficulty float64 `json:"difficulty"`
	Reason     string  `json:"reason"`
}

// Config holds the planner's settings.
type Config struct {
	Mode          Mode    `json:"mode"`
	Target        float64 `json:"target_success"`
	FixedDiff     float64 `json:"fixed_difficulty"`
	Diminish      float64 `json:"diminish"`
	ReviewAfter   int     `json:"review_after_days"`
	ReviewWeight  float64 `json:"review_weight"`
	PrereqGate    float64 `json:"prereq_gate"`
	ExamUrgency   float64 `json:"exam_urgency"`
	MinTopicShare float64 `json:"min_topic_share"`
}

// Default is the exam planner.
var Default = Config{Mode: Exam, Target: 0.7, FixedDiff: 0.5, Diminish: 0.55, ReviewAfter: 6, ReviewWeight: 0.35, PrereqGate: 0.45, ExamUrgency: 1.5}

func beliefs(p mastery.Params, st map[string]mastery.State, course []string, today int) map[string]float64 {
	b := map[string]float64{}
	// teaching order so prerequisites are known before their dependents
	for _, t := range curriculum.Topics {
		var pre []float64
		for _, q := range t.Prereqs {
			if v, ok := b[q]; ok {
				pre = append(pre, v)
			}
		}
		s := p.Decay(st[t.ID], today)
		b[t.ID] = p.Known(s, pre)
	}
	return b
}

func inCourse(course []string, id string) bool {
	for _, c := range course {
		if c == id {
			return true
		}
	}
	return false
}

// score is the value of one more item on topic t for the exam.
func (c Config) score(t curriculum.Topic, b map[string]float64, st map[string]mastery.State, req Request) (float64, string) {
	w := req.ExamWeights[t.ID]
	if w == 0 {
		w = 1 / float64(len(req.Course))
	}
	gap := 1 - b[t.ID]
	reason := "biggest exam gap"
	// a topic whose prerequisite is shaky is worth less now; its prerequisite gets the credit instead
	ready := 1.0
	for _, q := range t.Prereqs {
		if b[q] < c.PrereqGate {
			ready = math.Min(ready, 0.35)
		}
	}
	v := w * gap * ready
	// prerequisites carry part of their dependents' exam weight
	for _, u := range curriculum.Topics {
		for _, q := range u.Prereqs {
			if q == t.ID && inCourse(req.Course, u.ID) && b[t.ID] < c.PrereqGate {
				v += 0.6 * req.ExamWeights[u.ID] * (1 - b[u.ID])
				reason = "prerequisite for " + u.ID
			}
		}
	}
	s := st[t.ID]
	if s.Attempts > 0 && req.Today-s.LastDay >= c.ReviewAfter && b[t.ID] > 0.55 {
		v += c.ReviewWeight * w * b[t.ID]
		reason = "spaced review"
	}
	daysLeft := req.ExamDay - req.Today
	if daysLeft > 0 {
		v *= 1 + c.ExamUrgency/math.Sqrt(float64(daysLeft))
	}
	return v, reason
}

// Session picks the items for one session.
func Session(c Config, p mastery.Params, st map[string]mastery.State, req Request, r *rand.Rand) []Pick {
	if len(req.Course) == 0 || req.Items <= 0 {
		return nil
	}
	if c.Mode == Uniform {
		out := make([]Pick, req.Items)
		for i := range out {
			out[i] = Pick{Topic: req.Course[r.IntN(len(req.Course))], Difficulty: c.FixedDiff, Reason: "random course topic"}
		}
		return out
	}
	b := beliefs(p, st, req.Course, req.Today)
	type cand struct {
		id     string
		v      float64
		reason string
	}
	var cs []cand
	for _, t := range curriculum.Topics {
		if !inCourse(req.Course, t.ID) {
			continue
		}
		var v float64
		reason := "lowest mastery"
		if c.Mode == Weakest {
			v = 1 - b[t.ID]
		} else {
			v, reason = c.score(t, b, st, req)
		}
		cs = append(cs, cand{t.ID, v, reason})
	}
	out := make([]Pick, 0, req.Items)
	for len(out) < req.Items {
		sort.SliceStable(cs, func(i, j int) bool { return cs[i].v > cs[j].v })
		top := &cs[0]
		s := st[top.id]
		s = p.Decay(s, req.Today)
		if s.Attempts == 0 {
			s.P = b[top.id]
		}
		out = append(out, Pick{Topic: top.id, Difficulty: p.DifficultyFor(s, c.Target), Reason: top.reason})
		top.v *= c.Diminish
	}
	return out
}

// Day is one day of an exam plan.
type Day struct {
	Day    int      `json:"day"`
	Topics []string `json:"topics"`
}

// Plan lays out the days to the exam, simulating the expected belief growth so later days move on to other topics.
func Plan(c Config, p mastery.Params, st map[string]mastery.State, req Request, r *rand.Rand) []Day {
	cur := map[string]mastery.State{}
	for k, v := range st {
		cur[k] = v
	}
	var days []Day
	for d := req.Today; d < req.ExamDay; d++ {
		q := req
		q.Today = d
		picks := Session(c, p, cur, q, r)
		seen := map[string]bool{}
		var ts []string
		for _, pk := range picks {
			if !seen[pk.Topic] {
				seen[pk.Topic] = true
				ts = append(ts, pk.Topic)
			}
			s := p.Decay(cur[pk.Topic], d)
			// expected update at the target success rate
			if s.Attempts == 0 && s.P == 0 {
				s.P = p.Init
			}
			s.P += (1 - s.P) * p.Learn * 0.8
			s.LastDay, s.Attempts = d, s.Attempts+1
			cur[pk.Topic] = s
		}
		days = append(days, Day{Day: d, Topics: ts})
	}
	return days
}
