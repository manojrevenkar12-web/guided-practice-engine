package models

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/verify"
)

func TestSimulatedSlipsAreCaughtByTheChecker(t *testing.T) {
	m := Sim{P: Profile{Name: "sloppy", SlipBase: 1}}
	r := rand.New(rand.NewPCG(7, 8))
	caught, n := 0, 0
	for _, tp := range curriculum.Topics {
		for i := 0; i < 100; i++ {
			it, _ := curriculum.Generate(tp.ID, 0.5, r)
			ex, _, f, _ := m.Explain(context.Background(), it, r)
			if !f.Slip {
				t.Fatal("slip rate 1 should always slip")
			}
			n++
			if !verify.Check(it, ex).OK {
				caught++
			}
		}
	}
	if float64(caught)/float64(n) < 0.97 {
		t.Fatalf("checker caught only %d of %d slips", caught, n)
	}
}

func TestLeakPutsTheAnswerInTheHint(t *testing.T) {
	m := Sim{P: Profile{Name: "leaky", LeakRate: 1}}
	r := rand.New(rand.NewPCG(9, 10))
	it, _ := curriculum.Generate("percentages", 0.2, r)
	ex, _, f, _ := m.Explain(context.Background(), it, r)
	if !f.Leak || !strings.Contains(ex.Hint, it.Answer) {
		t.Fatalf("leak not in hint: %q", ex.Hint)
	}
}

func TestHTTPClientsParseTheCardSchema(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 12))
	it, _ := curriculum.Generate("linear_equations", 0.3, r)
	reply, _ := json.Marshal(verify.Explanation{Hint: "Undo the addition.", Steps: it.Steps, Answer: it.Answer})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/v1/messages":
			if req.Header.Get("x-api-key") != "k" {
				w.WriteHeader(401)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"content": []map[string]string{{"text": "```json\n" + string(reply) + "\n```"}}})
		case "/chat/completions":
			if req.Header.Get("Authorization") != "Bearer k" {
				w.WriteHeader(401)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]string{"content": string(reply)}}}})
		}
	}))
	defer srv.Close()
	for _, kind := range []string{"anthropic", "openai"} {
		m := HTTPModel{ModelName: kind, Kind: kind, BaseURL: srv.URL, APIKey: "k", Model: "m", PriceUSD: 0.01}
		ex, u, _, err := m.Explain(context.Background(), it, nil)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		if rep := verify.Check(it, ex); !rep.OK || u.CostUSD != 0.01 {
			t.Fatalf("%s: reply did not verify: %+v", kind, rep)
		}
	}
	bad := HTTPModel{ModelName: "x", Kind: "openai", BaseURL: srv.URL, APIKey: "wrong"}
	if _, _, _, err := bad.Explain(context.Background(), it, nil); err == nil {
		t.Fatal("expected an error on 401")
	}
}
