// Package curriculum holds the topics, their prerequisites and the item generators. A generator returns a problem with
// its exact solution and a reference worked solution; the reference is what a model's explanation is checked against.
package curriculum

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
)

// Topic is one unit of the maths course.
type Topic struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Prereqs  []string `json:"prereqs"`
	Graphing bool     `json:"graphing"`
}

// Topics in teaching order.
var Topics = []Topic{
	{ID: "fractions", Name: "Adding fractions"},
	{ID: "percentages", Name: "Percentages", Prereqs: []string{"fractions"}},
	{ID: "linear_equations", Name: "Linear equations", Prereqs: []string{"fractions"}},
	{ID: "probability", Name: "Probability", Prereqs: []string{"fractions"}},
	{ID: "statistics", Name: "Mean of a data set", Prereqs: []string{"percentages"}},
	{ID: "linear_graphs", Name: "Straight-line graphs", Prereqs: []string{"linear_equations"}, Graphing: true},
	{ID: "simultaneous", Name: "Simultaneous equations", Prereqs: []string{"linear_equations"}},
	{ID: "quadratic_factoring", Name: "Solving quadratics by factorising", Prereqs: []string{"linear_equations"}, Graphing: true},
	{ID: "quadratic_formula", Name: "The quadratic formula", Prereqs: []string{"quadratic_factoring"}, Graphing: true},
	{ID: "derivatives", Name: "Differentiating polynomials", Prereqs: []string{"linear_graphs"}},
}

// ByID looks a topic up.
func ByID(id string) (Topic, bool) {
	for _, t := range Topics {
		if t.ID == id {
			return t, true
		}
	}
	return Topic{}, false
}

// Step is one line of a worked solution. Kind "identity" must hold for every x (and y); kind "equation" must hold at the
// solution; Text is the explanation shown to the student.
type Step struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
	Math string `json:"math"`
}

// Graph is a plot spec rendered as a card: the function and the points the student should see on it.
type Graph struct {
	Fn     string       `json:"fn"`
	XMin   float64      `json:"x_min"`
	XMax   float64      `json:"x_max"`
	Points [][2]float64 `json:"points"`
}

// Item is one practice problem with its truth.
type Item struct {
	ID         string               `json:"id"`
	Topic      string               `json:"topic"`
	Difficulty float64              `json:"difficulty"`
	Prompt     string               `json:"prompt"`
	Answer     string               `json:"answer"`
	Values     []float64            `json:"values"`
	Solutions  []map[string]float64 `json:"solutions"`
	Steps      []Step               `json:"steps"`
	Graph      *Graph               `json:"graph,omitempty"`
}

func gcd(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	if a == 0 {
		return 1
	}
	return a
}

func frac(p, q int) string {
	if q < 0 {
		p, q = -p, -q
	}
	g := gcd(p, q)
	p, q = p/g, q/g
	if q == 1 {
		return fmt.Sprint(p)
	}
	return fmt.Sprintf("%d/%d", p, q)
}

// span scales a number range with difficulty: easy items use small positive numbers, hard ones larger and negative.
func span(r *rand.Rand, d float64, lo, hi int) int {
	top := lo + int(math.Round(float64(hi-lo)*(0.3+0.7*d)))
	v := lo + r.IntN(top-lo+1)
	if d > 0.55 && r.Float64() < d-0.4 {
		v = -v
	}
	if v == 0 {
		v = 1
	}
	return v
}

func pos(r *rand.Rand, lo, hi int) int { return lo + r.IntN(hi-lo+1) }

func sgn(v int) string {
	if v < 0 {
		return fmt.Sprintf("- %d", -v)
	}
	return fmt.Sprintf("+ %d", v)
}

// Generate makes an item for the topic at a difficulty in [0, 1].
func Generate(topic string, d float64, r *rand.Rand) (Item, error) {
	d = math.Max(0, math.Min(1, d))
	it := Item{Topic: topic, Difficulty: d}
	switch topic {
	case "fractions":
		b, dd := pos(r, 2, 4+int(8*d)), pos(r, 2, 4+int(8*d))
		a, c := pos(r, 1, b-1+1), pos(r, 1, dd)
		if d > 0.6 {
			c = -c
		}
		p, q := a*dd+c*b, b*dd
		it.Prompt = fmt.Sprintf("Work out %d/%d %s/%d.", a, b, sgn(c), dd)
		it.Answer = frac(p, q)
		it.Values = []float64{float64(p) / float64(q)}
		it.Steps = []Step{
			{"identity", fmt.Sprintf("Write both fractions over the common denominator %d.", q), fmt.Sprintf("%d/%d + (%d)/%d = %d/%d + (%d)/%d", a, b, c, dd, a*dd, q, c*b, q)},
			{"identity", "Add the numerators and keep the denominator.", fmt.Sprintf("%d/%d + (%d)/%d = %d/%d", a*dd, q, c*b, q, p, q)},
			{"identity", "Simplify by dividing top and bottom by their highest common factor.", fmt.Sprintf("%d/%d = %s", p, q, it.Answer)},
		}
	case "percentages":
		pc := []int{5, 10, 12, 15, 20, 25, 30, 35, 40, 60, 75, 120}[r.IntN(6+int(6*d))]
		n := 20 * pos(r, 1, 5+int(40*d))
		up := d > 0.5 && r.Float64() < 0.6
		if up {
			v := float64(n) * float64(100+pc) / 100
			it.Prompt = fmt.Sprintf("Increase %d by %d%%.", n, pc)
			it.Answer = fmt.Sprintf("%g", v)
			it.Values = []float64{v}
			it.Steps = []Step{
				{"identity", fmt.Sprintf("An increase of %d%% means %d%% of the original.", pc, 100+pc), fmt.Sprintf("%d * (100 + %d)/100 = %d * %d/100", n, pc, n, 100+pc)},
				{"identity", "Multiply.", fmt.Sprintf("%d * %d/100 = %g", n, 100+pc, v)},
			}
		} else {
			v := float64(n) * float64(pc) / 100
			it.Prompt = fmt.Sprintf("What is %d%% of %d?", pc, n)
			it.Answer = fmt.Sprintf("%g", v)
			it.Values = []float64{v}
			it.Steps = []Step{
				{"identity", "Percent means out of 100, so write it as a fraction of the amount.", fmt.Sprintf("%d/100 * %d = %d * %d/100", pc, n, pc, n)},
				{"identity", "Multiply and divide by 100.", fmt.Sprintf("%d * %d/100 = %g", pc, n, v)},
			}
		}
	case "linear_equations":
		a := span(r, d, 2, 9)
		x := span(r, d, 1, 12)
		b := span(r, d, 1, 20)
		c := a*x + b
		it.Prompt = fmt.Sprintf("Solve %dx %s = %d.", a, sgn(b), c)
		it.Answer = fmt.Sprintf("x = %d", x)
		it.Values = []float64{float64(x)}
		it.Solutions = []map[string]float64{{"x": float64(x)}}
		it.Steps = []Step{
			{"equation", fmt.Sprintf("Subtract %d from both sides.", b), fmt.Sprintf("%dx = %d - (%d)", a, c, b)},
			{"equation", "Work out the right-hand side.", fmt.Sprintf("%dx = %d", a, c-b)},
			{"equation", fmt.Sprintf("Divide both sides by %d.", a), fmt.Sprintf("x = %d/(%d)", c-b, a)},
			{"equation", "So the solution is", fmt.Sprintf("x = %d", x)},
		}
	case "probability":
		red, blue := pos(r, 2, 4+int(6*d)), pos(r, 2, 4+int(6*d))
		n := red + blue
		p, q := red*(red-1), n*(n-1)
		it.Prompt = fmt.Sprintf("A bag has %d red and %d blue counters. Two are taken without replacement. What is the probability both are red?", red, blue)
		it.Answer = frac(p, q)
		it.Values = []float64{float64(p) / float64(q)}
		it.Steps = []Step{
			{"identity", "Multiply the chance of red first by the chance of red second, with one red fewer.", fmt.Sprintf("%d/%d * %d/%d = %d/%d", red, n, red-1, n-1, p, q)},
			{"identity", "Simplify.", fmt.Sprintf("%d/%d = %s", p, q, it.Answer)},
		}
	case "statistics":
		k := 4 + int(4*d)
		xs := make([]int, k)
		sum := 0
		for i := range xs {
			xs[i] = span(r, d, 1, 40)
			sum += xs[i]
		}
		list, plus := "", ""
		for i, v := range xs {
			if i > 0 {
				list += ", "
				plus += " + "
			}
			list += fmt.Sprint(v)
			plus += fmt.Sprintf("(%d)", v)
		}
		it.Prompt = fmt.Sprintf("Find the mean of %s.", list)
		it.Answer = frac(sum, k)
		it.Values = []float64{float64(sum) / float64(k)}
		it.Steps = []Step{
			{"identity", "Add all the values.", fmt.Sprintf("%s = %d", plus, sum)},
			{"identity", fmt.Sprintf("Divide the total by how many values there are (%d).", k), fmt.Sprintf("%d/%d = %s", sum, k, it.Answer)},
		}
	case "linear_graphs":
		m := span(r, d, 1, 5)
		c := span(r, d, 1, 9)
		x1 := pos(r, 0, 2)
		x2 := x1 + pos(r, 1, 3)
		y1, y2 := m*x1+c, m*x2+c
		it.Prompt = fmt.Sprintf("Find the equation of the straight line through (%d, %d) and (%d, %d).", x1, y1, x2, y2)
		it.Answer = fmt.Sprintf("y = %dx %s", m, sgn(c))
		it.Values = []float64{float64(m), float64(c)}
		it.Steps = []Step{
			{"identity", "Gradient is the change in y over the change in x.", fmt.Sprintf("(%d - (%d))/(%d - %d) = %d", y2, y1, x2, x1, m)},
			{"identity", "Put one point into y = mx + c to find c.", fmt.Sprintf("%d - %d*%d = %d", y1, m, x1, c)},
			{"identity", "Write the equation; it must give y at both points.", fmt.Sprintf("%dx %s = %d(x) + (%d)", m, sgn(c), m, c)},
		}
		it.Graph = &Graph{Fn: fmt.Sprintf("%dx %s", m, sgn(c)), XMin: -5, XMax: 5, Points: [][2]float64{{float64(x1), float64(y1)}, {float64(x2), float64(y2)}}}
	case "simultaneous":
		x, y := span(r, d, 1, 9), span(r, d, 1, 9)
		a := pos(r, 1, 1+int(3*d))
		s, t := a*x+y, x-y
		it.Prompt = fmt.Sprintf("Solve %dx + y = %d and x - y = %d.", a, s, t)
		it.Answer = fmt.Sprintf("x = %d, y = %d", x, y)
		it.Values = []float64{float64(x), float64(y)}
		it.Solutions = []map[string]float64{{"x": float64(x), "y": float64(y)}}
		it.Steps = []Step{
			{"equation", "Add the two equations so y cancels.", fmt.Sprintf("%dx = %d + (%d)", a+1, s, t)},
			{"equation", fmt.Sprintf("Divide by %d.", a+1), fmt.Sprintf("x = %d", x)},
			{"equation", "Put x back into the second equation.", fmt.Sprintf("y = %d - (%d)", x, t)},
			{"equation", "So", fmt.Sprintf("y = %d", y)},
		}
	case "quadratic_factoring":
		r1, r2 := span(r, d, 1, 9), span(r, d, 1, 9)
		if r1 == r2 {
			r2++
		}
		b, c := -(r1 + r2), r1*r2
		it.Prompt = fmt.Sprintf("Solve x^2 %sx %s = 0.", sgn(b), sgn(c))
		lo, hi := r1, r2
		if lo > hi {
			lo, hi = hi, lo
		}
		it.Answer = fmt.Sprintf("x = %d or x = %d", lo, hi)
		it.Values = []float64{float64(lo), float64(hi)}
		it.Solutions = []map[string]float64{{"x": float64(r1)}, {"x": float64(r2)}}
		it.Steps = []Step{
			{"identity", fmt.Sprintf("Find two numbers that multiply to %d and add to %d, and factorise.", c, b), fmt.Sprintf("x^2 %sx %s = (x - (%d))(x - (%d))", sgn(b), sgn(c), r1, r2)},
			{"equation", "A product is zero when one of the brackets is zero.", fmt.Sprintf("(x - (%d))(x - (%d)) = 0", r1, r2)},
		}
		it.Graph = &Graph{Fn: fmt.Sprintf("x^2 %sx %s", sgn(b), sgn(c)), XMin: float64(lo - 3), XMax: float64(hi + 3), Points: [][2]float64{{float64(lo), 0}, {float64(hi), 0}}}
	case "quadratic_formula":
		a := pos(r, 1, 1+int(2*d))
		r1, r2 := span(r, d, 1, 7), span(r, d, 1, 7)
		if r1 == r2 {
			r2++
		}
		b, c := -a*(r1+r2), a*r1*r2
		disc := b*b - 4*a*c
		s := int(math.Round(math.Sqrt(float64(disc))))
		lo, hi := r1, r2
		if lo > hi {
			lo, hi = hi, lo
		}
		it.Prompt = fmt.Sprintf("Use the quadratic formula to solve %dx^2 %sx %s = 0.", a, sgn(b), sgn(c))
		it.Answer = fmt.Sprintf("x = %d or x = %d", lo, hi)
		it.Values = []float64{float64(lo), float64(hi)}
		it.Solutions = []map[string]float64{{"x": float64(r1)}, {"x": float64(r2)}}
		it.Steps = []Step{
			{"identity", "Work out the discriminant b^2 - 4ac.", fmt.Sprintf("(%d)^2 - 4*%d*(%d) = %d", b, a, c, disc)},
			{"identity", fmt.Sprintf("Its square root is %d. Take the + sign.", s), fmt.Sprintf("(-(%d) + %d)/(2*%d) = %d", b, s, a, hi)},
			{"identity", "Now take the - sign.", fmt.Sprintf("(-(%d) - %d)/(2*%d) = %d", b, s, a, lo)},
		}
		it.Graph = &Graph{Fn: fmt.Sprintf("%dx^2 %sx %s", a, sgn(b), sgn(c)), XMin: float64(lo - 2), XMax: float64(hi + 2), Points: [][2]float64{{float64(lo), 0}, {float64(hi), 0}}}
	case "derivatives":
		a, b, c := span(r, d, 1, 6), span(r, d, 1, 9), span(r, d, 1, 9)
		e := span(r, d, 1, 9)
		it.Prompt = fmt.Sprintf("Differentiate f(x) = %dx^3 %sx^2 %sx %s.", a, sgn(b), sgn(c), sgn(e))
		it.Answer = fmt.Sprintf("f'(x) = %dx^2 %sx %s", 3*a, sgn(2*b), sgn(c))
		it.Values = []float64{float64(3 * a), float64(2 * b), float64(c)}
		it.Steps = []Step{
			{"identity", "Bring each power down and reduce it by one; the constant disappears.", fmt.Sprintf("3*%dx^2 + 2*(%d)x + (%d) = %dx^2 %sx %s", a, b, c, 3*a, sgn(2*b), sgn(c))},
		}
	default:
		return Item{}, fmt.Errorf("unknown topic %q", topic)
	}
	it.ID = fmt.Sprintf("%s-%04x", topic, r.Uint32()&0xffff)
	return it, nil
}

// TopicIDs returns all topic ids, sorted.
func TopicIDs() []string {
	out := make([]string, len(Topics))
	for i, t := range Topics {
		out[i] = t.ID
	}
	sort.Strings(out)
	return out
}
