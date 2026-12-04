package experiment

import (
	"fmt"
	"math"
	"testing"
)

func TestAssignmentIsStableAndBalanced(t *testing.T) {
	arms := []Arm{{"control", 0.5}, {"guided", 0.5}}
	n := map[string]int{}
	for i := 0; i < 20000; i++ {
		u := fmt.Sprintf("s%d", i)
		a := Assign("practice-v1", u, arms)
		if a != Assign("practice-v1", u, arms) {
			t.Fatal("assignment not stable")
		}
		n[a]++
	}
	if math.Abs(float64(n["guided"])/20000-0.5) > 0.015 {
		t.Fatalf("unbalanced split %v", n)
	}
}

func TestKnownBucketMatchesTheLab(t *testing.T) {
	// the Python lab asserts the same value
	if got := Bucket("practice-v1", "student-42"); got != 8524 {
		t.Fatalf("bucket %d, the lab expects 8524", got)
	}
}
