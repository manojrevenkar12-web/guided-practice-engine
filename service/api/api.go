// Package api is the HTTP interface the app calls.
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/engine"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/experiment"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/planner"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/store"
)

// Server routes each student to the arm of the running experiment.
type Server struct {
	Engines map[string]*engine.Engine
	ExpID   string
	Arms    []experiment.Arm
	Store   store.Store
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (s *Server) arm(student string) (string, *engine.Engine) {
	a := experiment.Assign(s.ExpID, student, s.Arms)
	return a, s.Engines[a]
}

// Handler returns the routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /v1/experiments/{exp}/assignment/{student}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("exp") != s.ExpID {
			fail(w, 404, "no such experiment")
			return
		}
		a, _ := s.arm(r.PathValue("student"))
		writeJSON(w, 200, map[string]any{"experiment": s.ExpID, "arm": a, "bucket": experiment.Bucket(s.ExpID, r.PathValue("student"))})
	})
	mux.HandleFunc("POST /v1/students/{id}/attempts", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Day      int              `json:"day"`
			Attempts []engine.Attempt `json:"attempts"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Attempts) == 0 {
			fail(w, 400, "send {day, attempts: [{topic, difficulty, correct}]}")
			return
		}
		_, e := s.arm(r.PathValue("id"))
		st, err := e.Record(r.Context(), r.PathValue("id"), body.Day, body.Attempts)
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"mastery": st})
	})
	mux.HandleFunc("POST /v1/students/{id}/session", func(w http.ResponseWriter, r *http.Request) {
		var req planner.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Course) == 0 {
			fail(w, 400, "send {course, exam_day, today, exam_weights, items}")
			return
		}
		if req.Items <= 0 || req.Items > 30 {
			req.Items = 6
		}
		id := r.PathValue("id")
		a, e := s.arm(id)
		served, err := e.Session(r.Context(), id, req)
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		_ = s.Store.Log(r.Context(), store.Event{Kind: "exposure", Student: id, Day: req.Today, Arm: a, OK: true})
		type out struct {
			ID         string  `json:"id"`
			Topic      string  `json:"topic"`
			Difficulty float64 `json:"difficulty"`
			Prompt     string  `json:"prompt"`
			Reason     string  `json:"reason"`
		}
		items := make([]out, len(served))
		for i, sv := range served {
			items[i] = out{sv.Item.ID, sv.Item.Topic, sv.Item.Difficulty, sv.Item.Prompt, sv.Reason}
		}
		writeJSON(w, 200, map[string]any{"arm": a, "items": items})
	})
	mux.HandleFunc("POST /v1/items/{id}/help", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Student   string `json:"student"`
			Attempted bool   `json:"attempted"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Student == "" {
			fail(w, 400, "send {student, attempted}")
			return
		}
		it, err := s.Store.Item(r.Context(), r.PathValue("id"))
		if errors.Is(err, store.ErrNotFound) {
			fail(w, 404, "unknown item; ask for a session first")
			return
		}
		_, e := s.arm(body.Student)
		h, err := e.Help(r.Context(), it, body.Attempted, nil)
		if err != nil {
			fail(w, 502, err.Error())
			return
		}
		_ = s.Store.Log(r.Context(), store.Event{Kind: "help", Student: body.Student, Topic: it.Topic, Model: h.Model, CostUSD: h.CostUSD, OK: h.Verified})
		writeJSON(w, 200, map[string]any{"cards": h.Cards, "model": h.Model, "verified": h.Verified, "fallback": h.Fallback, "leak_blocked": h.LeakBlocked})
	})
	mux.HandleFunc("GET /v1/students/{id}/plan", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		today, err1 := strconv.Atoi(q.Get("today"))
		exam, err2 := strconv.Atoi(q.Get("exam_day"))
		if err1 != nil || err2 != nil || q.Get("course") == "" || exam <= today {
			fail(w, 400, "send ?today=&exam_day=&course=a,b,c with exam_day after today")
			return
		}
		items, _ := strconv.Atoi(q.Get("items"))
		if items <= 0 {
			items = 6
		}
		course := strings.Split(q.Get("course"), ",")
		weights := map[string]float64{}
		for _, c := range course {
			weights[c] = 1 / float64(len(course))
		}
		_, e := s.arm(r.PathValue("id"))
		days, err := e.Plan(r.Context(), r.PathValue("id"), planner.Request{Course: course, ExamDay: exam, Today: today, ExamWeights: weights, Items: items})
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"days": days})
	})
	return mux
}
