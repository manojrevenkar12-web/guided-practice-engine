// Package experiment assigns students to arms by hashing, so an assignment is stable across devices and services and
// the lab can reproduce it exactly (the same function is in lab/gpe_lab/ab.py).
package experiment

import (
	"fmt"
	"hash/fnv"
)

// Arm is a variant with a share of traffic.
type Arm struct {
	Name   string  `json:"name"`
	Weight float64 `json:"weight"`
}

// Bucket maps an experiment and a unit to 0..9999.
func Bucket(exp, unit string) int {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s:%s", exp, unit)
	return int(h.Sum64() % 10000)
}

// Assign returns the arm for a unit.
func Assign(exp, unit string, arms []Arm) string {
	total := 0.0
	for _, a := range arms {
		total += a.Weight
	}
	b := float64(Bucket(exp, unit)) / 10000 * total
	acc := 0.0
	for _, a := range arms {
		acc += a.Weight
		if b < acc {
			return a.Name
		}
	}
	return arms[len(arms)-1].Name
}
