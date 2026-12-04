package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/config"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/engine"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/store"
)

func server(t *testing.T) *httptest.Server {
	l, err := config.Load("../../config")
	if err != nil {
		t.Fatal(err)
	}
	st := store.NewMemory(1000)
	s := &Server{Engines: map[string]*engine.Engine{}, ExpID: l.File.Experiment.ID, Arms: l.File.Experiment.Arms, Store: st}
	for _, a := range l.File.Experiment.Arms {
		e, err := l.Engine(a.Name, st, 1)
		if err != nil {
			t.Fatal(err)
		}
		s.Engines[a.Name] = e
	}
	return httptest.NewServer(s.Handler())
}

func post(t *testing.T, url string, body any, out any) int {
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		_ = json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func TestSessionThenHelpBeforeAndAfterAnAttempt(t *testing.T) {
	srv := server(t)
	defer srv.Close()
	// find a student in the guided arm
	student := ""
	for i := 0; i < 50 && student == ""; i++ {
		id := "s" + string(rune('a'+i))
		var a struct{ Arm string }
		resp, _ := http.Get(srv.URL + "/v1/experiments/practice-v1/assignment/" + id)
		_ = json.NewDecoder(resp.Body).Decode(&a)
		resp.Body.Close()
		if a.Arm == "guided" {
			student = id
		}
	}
	var sess struct {
		Arm   string
		Items []struct{ ID, Topic, Prompt, Reason string }
	}
	code := post(t, srv.URL+"/v1/students/"+student+"/session", map[string]any{
		"course": []string{"fractions", "linear_equations", "quadratic_factoring"}, "exam_day": 20, "today": 1, "items": 4,
		"exam_weights": map[string]float64{"fractions": 0.2, "linear_equations": 0.4, "quadratic_factoring": 0.4}}, &sess)
	if code != 200 || sess.Arm != "guided" || len(sess.Items) != 4 {
		t.Fatalf("session %d %+v", code, sess)
	}
	var before, after struct {
		Cards    []struct{ Kind, Body string }
		Verified bool
	}
	post(t, srv.URL+"/v1/items/"+sess.Items[0].ID+"/help", map[string]any{"student": student, "attempted": false}, &before)
	post(t, srv.URL+"/v1/items/"+sess.Items[0].ID+"/help", map[string]any{"student": student, "attempted": true}, &after)
	for _, c := range before.Cards {
		if c.Kind == "answer" {
			t.Fatal("answer card before an attempt")
		}
	}
	hasAnswer := false
	for _, c := range after.Cards {
		hasAnswer = hasAnswer || c.Kind == "answer"
	}
	if !before.Verified || !after.Verified || !hasAnswer {
		t.Fatalf("help not verified or answer missing: %+v %+v", before, after)
	}
}

func TestBadRequestsAndUnknownItems(t *testing.T) {
	srv := server(t)
	defer srv.Close()
	if c := post(t, srv.URL+"/v1/students/x/attempts", map[string]any{}, nil); c != 400 {
		t.Fatalf("empty attempts: %d", c)
	}
	if c := post(t, srv.URL+"/v1/items/nope/help", map[string]any{"student": "x"}, nil); c != 404 {
		t.Fatalf("unknown item: %d", c)
	}
	resp, _ := http.Get(srv.URL + "/v1/students/x/plan?today=5&exam_day=3&course=fractions")
	if resp.StatusCode != 400 {
		t.Fatalf("exam before today: %d", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/v1/students/x/plan?today=0&exam_day=10&course=fractions,linear_equations")
	var p struct{ Days []struct{ Topics []string } }
	_ = json.NewDecoder(resp.Body).Decode(&p)
	if len(p.Days) != 10 {
		t.Fatalf("plan days %d", len(p.Days))
	}
}
