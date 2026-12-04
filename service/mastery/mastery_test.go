package mastery

import "testing"

func TestRightAnswersRaiseAndWrongAnswersLowerBelief(t *testing.T) {
	p := Default
	s := State{}
	for i := 0; i < 6; i++ {
		s = p.Update(s, 0, 0.6, true)
	}
	if s.P < 0.85 {
		t.Fatalf("six right answers at d=0.6 should give a high belief, got %.2f", s.P)
	}
	w := State{}
	for i := 0; i < 6; i++ {
		w = p.Update(w, 0, 0.3, false)
	}
	if w.P > 0.25 {
		t.Fatalf("six wrong answers on easy items should give a low belief, got %.2f", w.P)
	}
}

func TestEasyRightAnswersCountLessThanHardOnes(t *testing.T) {
	p := Default
	easy := p.Update(State{}, 0, 0.1, true)
	hard := p.Update(State{}, 0, 0.9, true)
	if hard.P <= easy.P {
		t.Fatalf("a right answer on a hard item should say more: easy %.3f hard %.3f", easy.P, hard.P)
	}
}

func TestForgettingAndDifficultyTargeting(t *testing.T) {
	p := Default
	s := State{}
	for i := 0; i < 5; i++ {
		s = p.Update(s, 0, 0.5, true)
	}
	later := p.Decay(s, 30)
	if later.P >= s.P {
		t.Fatal("belief should decay over 30 days")
	}
	weak, strong := State{P: 0.15, Attempts: 3}, State{P: 0.9, Attempts: 8}
	if p.DifficultyFor(weak, 0.7) >= p.DifficultyFor(strong, 0.7) {
		t.Fatal("a weaker student should get easier items")
	}
	if got := p.PCorrect(strong, p.DifficultyFor(strong, 0.7)); got < 0.6 || got > 0.8 {
		t.Fatalf("targeted item should be in the 0.6-0.8 band, got %.2f", got)
	}
}
