// Package cards turns a checked explanation into chat cards and applies the Socratic rule: before a student has tried,
// they get a nudge and the first move, never the answer.
package cards

import (
	"strings"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/models"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/verify"
)

// Card is one element in the chat: a hint, a worked step, a graph, a practice question or the answer.
type Card struct {
	Kind    string            `json:"kind"`
	Title   string            `json:"title,omitempty"`
	Body    string            `json:"body,omitempty"`
	Math    string            `json:"math,omitempty"`
	Graph   *curriculum.Graph `json:"graph,omitempty"`
	Options []string          `json:"options,omitempty"`
	Correct int               `json:"correct,omitempty"`
}

// Rendered is what the chat receives, with what the guard did.
type Rendered struct {
	Cards        []Card `json:"cards"`
	LeakBlocked  bool   `json:"leak_blocked"`
	LeakInOutput bool   `json:"leak_in_output"`
}

// leaks reports whether text gives the answer away: the answer itself, or a value of it that the question does not
// already contain (0 and ±1 are too common to count).
func leaks(text string, it curriculum.Item) bool {
	if strings.Contains(text, it.Answer) {
		return true
	}
	inPrompt := verify.Numbers(it.Prompt)
	for _, w := range verify.Numbers(text) {
		for _, v := range it.Values {
			if v == w && v != 0 && v != 1 && v != -1 && !containsNum(inPrompt, v) {
				return true
			}
		}
	}
	return false
}

func containsNum(xs []float64, v float64) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// Render builds the cards. attempted says whether the student has already answered; guard turns the Socratic rule on.
func Render(it curriculum.Item, ex verify.Explanation, attempted, guard bool) Rendered {
	var out Rendered
	hint := ex.Hint
	if !attempted && leaks(hint, it) {
		if guard {
			hint = models.SafeHint(it)
			out.LeakBlocked = true
		} else {
			out.LeakInOutput = true
		}
	}
	out.Cards = append(out.Cards, Card{Kind: "hint", Body: hint})
	if !attempted && guard {
		if len(ex.Steps) > 0 {
			first := ex.Steps[0]
			c := Card{Kind: "step", Title: "Your first move", Body: first.Text}
			if !leaks(first.Math, it) {
				c.Math = first.Math
			}
			out.Cards = append(out.Cards, c)
		}
		if it.Graph != nil && ex.Graph != nil {
			g := *ex.Graph
			g.Points = nil // the points are the answer for roots and lines
			out.Cards = append(out.Cards, Card{Kind: "graph", Title: "Sketch", Graph: &g})
		}
		return out
	}
	for _, s := range ex.Steps {
		out.Cards = append(out.Cards, Card{Kind: "step", Body: s.Text, Math: s.Math})
	}
	if ex.Graph != nil {
		out.Cards = append(out.Cards, Card{Kind: "graph", Graph: ex.Graph})
	}
	out.Cards = append(out.Cards, Card{Kind: "answer", Body: ex.Answer})
	return out
}

// Quiz makes a practice card from a fresh item with two common-mistake distractors; exactly one option is right.
func Quiz(it curriculum.Item) Card {
	opts := []string{it.Answer, mutate(it.Answer, 1), mutate(it.Answer, -2)}
	// rotate so the right answer is not always first
	k := int(it.Difficulty*10) % 3
	opts = append(opts[k:], opts[:k]...)
	return Card{Kind: "quiz", Title: "Your turn", Body: it.Prompt, Options: opts, Correct: (3 - k) % 3}
}

func mutate(ans string, d int) string {
	out, done := []rune{}, false
	for i, c := range []rune(ans) {
		if !done && c >= '0' && c <= '9' && (i == len(ans)-1 || ans[i+1] < '0' || ans[i+1] > '9') {
			c = rune('0' + (int(c-'0')+10+d)%10)
			done = true
		}
		out = append(out, c)
	}
	return string(out)
}
