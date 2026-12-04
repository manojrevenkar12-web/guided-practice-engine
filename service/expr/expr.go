// Package expr parses and evaluates the small maths language used in practice items and model-written steps:
// numbers, the variable x (and y), + - * / ^, unary minus, parentheses and implicit multiplication such as 3x or 2(x+1).
// The checker uses it to test a step numerically instead of trusting the text a model wrote.
package expr

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

// Node is a parsed expression.
type Node interface {
	Eval(env map[string]float64) (float64, error)
}

type num float64
type variable string
type unary struct{ x Node }
type binary struct {
	op   byte
	l, r Node
}

func (n num) Eval(map[string]float64) (float64, error) { return float64(n), nil }

func (v variable) Eval(env map[string]float64) (float64, error) {
	x, ok := env[string(v)]
	if !ok {
		return 0, fmt.Errorf("unbound variable %q", string(v))
	}
	return x, nil
}

func (u unary) Eval(env map[string]float64) (float64, error) {
	x, err := u.x.Eval(env)
	return -x, err
}

func (b binary) Eval(env map[string]float64) (float64, error) {
	l, err := b.l.Eval(env)
	if err != nil {
		return 0, err
	}
	r, err := b.r.Eval(env)
	if err != nil {
		return 0, err
	}
	switch b.op {
	case '+':
		return l + r, nil
	case '-':
		return l - r, nil
	case '*':
		return l * r, nil
	case '/':
		if r == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return l / r, nil
	case '^':
		return math.Pow(l, r), nil
	}
	return 0, fmt.Errorf("unknown operator %q", b.op)
}

type token struct {
	kind byte // 'n' number, 'v' variable, or the operator / parenthesis itself
	val  float64
	name string
}

func lex(s string) ([]token, error) {
	var out []token
	s = strings.ReplaceAll(s, "×", "*")
	s = strings.ReplaceAll(s, "÷", "/")
	s = strings.ReplaceAll(s, "−", "-")
	rs := []rune(s)
	for i := 0; i < len(rs); {
		c := rs[i]
		switch {
		case unicode.IsSpace(c):
			i++
		case unicode.IsDigit(c) || c == '.':
			j := i
			for j < len(rs) && (unicode.IsDigit(rs[j]) || rs[j] == '.') {
				j++
			}
			var v float64
			if _, err := fmt.Sscanf(string(rs[i:j]), "%g", &v); err != nil {
				return nil, fmt.Errorf("bad number %q", string(rs[i:j]))
			}
			out = append(out, token{kind: 'n', val: v})
			i = j
		case c == 'x' || c == 'y':
			out = append(out, token{kind: 'v', name: string(c)})
			i++
		case strings.ContainsRune("+-*/^()", c):
			out = append(out, token{kind: byte(c)})
			i++
		default:
			return nil, fmt.Errorf("unexpected character %q", c)
		}
	}
	// implicit multiplication: 3x, 2(x+1), (x+1)(x-1), x(x+1), 3 x
	var res []token
	for i, t := range out {
		if i > 0 {
			p := out[i-1]
			left := p.kind == 'n' || p.kind == 'v' || p.kind == ')'
			right := t.kind == 'n' || t.kind == 'v' || t.kind == '('
			if left && right {
				res = append(res, token{kind: '*'})
			}
		}
		res = append(res, t)
	}
	return res, nil
}

type parser struct {
	toks []token
	pos  int
}

func (p *parser) peek() byte {
	if p.pos < len(p.toks) {
		return p.toks[p.pos].kind
	}
	return 0
}

// Grammar: expr = term {(+|-) term}; term = unary {(*|/) unary}; unary = -unary | power; power = atom [^ unary]
func (p *parser) expr() (Node, error) {
	l, err := p.term()
	if err != nil {
		return nil, err
	}
	for p.peek() == '+' || p.peek() == '-' {
		op := p.peek()
		p.pos++
		r, err := p.term()
		if err != nil {
			return nil, err
		}
		l = binary{op, l, r}
	}
	return l, nil
}

func (p *parser) term() (Node, error) {
	l, err := p.unary()
	if err != nil {
		return nil, err
	}
	for p.peek() == '*' || p.peek() == '/' {
		op := p.peek()
		p.pos++
		r, err := p.unary()
		if err != nil {
			return nil, err
		}
		l = binary{op, l, r}
	}
	return l, nil
}

func (p *parser) unary() (Node, error) {
	if p.peek() == '-' {
		p.pos++
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		return unary{x}, nil
	}
	if p.peek() == '+' {
		p.pos++
		return p.unary()
	}
	return p.power()
}

func (p *parser) power() (Node, error) {
	b, err := p.atom()
	if err != nil {
		return nil, err
	}
	if p.peek() == '^' {
		p.pos++
		e, err := p.unary()
		if err != nil {
			return nil, err
		}
		return binary{'^', b, e}, nil
	}
	return b, nil
}

func (p *parser) atom() (Node, error) {
	if p.pos >= len(p.toks) {
		return nil, fmt.Errorf("unexpected end of expression")
	}
	t := p.toks[p.pos]
	p.pos++
	switch t.kind {
	case 'n':
		return num(t.val), nil
	case 'v':
		return variable(t.name), nil
	case '(':
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		if p.peek() != ')' {
			return nil, fmt.Errorf("missing )")
		}
		p.pos++
		return e, nil
	}
	return nil, fmt.Errorf("unexpected %q", string(t.kind))
}

// Parse turns text into an expression.
func Parse(s string) (Node, error) {
	toks, err := lex(s)
	if err != nil {
		return nil, err
	}
	if len(toks) == 0 {
		return nil, fmt.Errorf("empty expression")
	}
	p := &parser{toks: toks}
	n, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.pos != len(toks) {
		return nil, fmt.Errorf("unexpected text after position %d", p.pos)
	}
	return n, nil
}

// Equation is "left = right".
type Equation struct{ L, R Node }

// ParseEquation parses "a = b". A plain expression is treated as "expr = 0" only if allowBare is set.
func ParseEquation(s string) (Equation, error) {
	parts := strings.Split(s, "=")
	if len(parts) != 2 {
		return Equation{}, fmt.Errorf("want exactly one '=' in %q", s)
	}
	l, err := Parse(parts[0])
	if err != nil {
		return Equation{}, err
	}
	r, err := Parse(parts[1])
	if err != nil {
		return Equation{}, err
	}
	return Equation{l, r}, nil
}

// Residual is left minus right at env.
func (e Equation) Residual(env map[string]float64) (float64, error) {
	l, err := e.L.Eval(env)
	if err != nil {
		return 0, err
	}
	r, err := e.R.Eval(env)
	if err != nil {
		return 0, err
	}
	return l - r, nil
}

// Close compares with a tolerance relative to the size of the numbers.
func Close(a, b float64) bool {
	return math.Abs(a-b) <= 1e-6*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

// SamplePoints are fixed, awkward values of x so a wrong step rarely agrees by chance; fixed so checks are reproducible.
var SamplePoints = []float64{-3.71, -1.29, 0.37, 1.83, 2.61, 4.17, 7.33}

// Identity reports whether the two sides agree at every sample point (a numeric test of a ≡ b).
func (e Equation) Identity() (bool, error) {
	for _, x := range SamplePoints {
		r, err := e.Residual(map[string]float64{"x": x, "y": x / 2})
		if err != nil {
			return false, err
		}
		if !Close(r, 0) && math.Abs(r) > 1e-6 {
			return false, nil
		}
	}
	return true, nil
}

// HoldsAt reports whether the equation is satisfied at each of the given x values.
func (e Equation) HoldsAt(xs ...float64) (bool, error) {
	for _, x := range xs {
		r, err := e.Residual(map[string]float64{"x": x})
		if err != nil {
			return false, err
		}
		if math.Abs(r) > 1e-6 {
			return false, nil
		}
	}
	return true, nil
}
