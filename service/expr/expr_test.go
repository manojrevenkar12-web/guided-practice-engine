package expr

import "testing"

func TestEvalPrecedenceAndImplicitMultiplication(t *testing.T) {
	cases := map[string]float64{
		"2+3*4":      14,
		"(2+3)*4":    20,
		"2^3^2":      512,
		"-2^2":       -4,
		"3x+1":       7,
		"2(x+1)":     6,
		"(x+1)(x-1)": 3,
		"x/4 + 1/2":  1,
		"12 ÷ 3 × 2": 8,
	}
	for s, want := range cases {
		n, err := Parse(s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		got, err := n.Eval(map[string]float64{"x": 2})
		if err != nil || !Close(got, want) {
			t.Errorf("%s = %v (%v), want %v", s, got, err, want)
		}
	}
}

func TestIdentityAndRoots(t *testing.T) {
	e, _ := ParseEquation("(x+2)(x-3) = x^2 - x - 6")
	if ok, _ := e.Identity(); !ok {
		t.Fatal("expanded product should be an identity")
	}
	bad, _ := ParseEquation("(x+2)(x-3) = x^2 + x - 6")
	if ok, _ := bad.Identity(); ok {
		t.Fatal("wrong expansion passed the identity check")
	}
	eq, _ := ParseEquation("3x + 5 = 17")
	if ok, _ := eq.HoldsAt(4); !ok {
		t.Fatal("x=4 solves 3x+5=17")
	}
	if ok, _ := eq.HoldsAt(5); ok {
		t.Fatal("x=5 does not solve 3x+5=17")
	}
}

func TestParseErrors(t *testing.T) {
	for _, s := range []string{"", "2+", "(1+2", "2 $ 3", "1 = 2 = 3"} {
		if _, err := ParseEquation(s + " = 1"); err == nil && s != "" {
			t.Errorf("expected an error for %q", s)
		}
	}
	if _, err := Parse("1/0"); err != nil {
		t.Fatal("parsing 1/0 should succeed")
	}
	n, _ := Parse("1/0")
	if _, err := n.Eval(nil); err == nil {
		t.Fatal("evaluating 1/0 should fail")
	}
}
