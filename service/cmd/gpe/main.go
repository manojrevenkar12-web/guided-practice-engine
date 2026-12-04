// Command gpe runs the guided practice engine: serve the API, answer the lab in batch over stdin/stdout, or calibrate
// the model router.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"time"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/api"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/config"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/engine"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/models"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/planner"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/router"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/store"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: gpe serve|batch|calibrate [flags]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	dir := fs.String("config", "config", "config directory")
	seed := fs.Uint64("seed", 1, "random seed")
	addr := fs.String("addr", ":8080", "listen address (serve)")
	n := fs.Int("n", 400, "items per model and topic (calibrate)")
	out := fs.String("out", "config/routing.json", "routing policy to write (calibrate)")
	_ = fs.Parse(os.Args[2:])
	l, err := config.Load(*dir)
	if err != nil {
		log.Fatal(err)
	}
	switch os.Args[1] {
	case "serve":
		serve(l, *addr, *seed)
	case "batch":
		batch(l, *seed)
	case "calibrate":
		calibrate(l, *n, *seed, *out)
	default:
		log.Fatalf("unknown command %q", os.Args[1])
	}
}

func serve(l *config.Loaded, addr string, seed uint64) {
	st := store.NewMemory(200000)
	s := &api.Server{Engines: map[string]*engine.Engine{}, ExpID: l.File.Experiment.ID, Arms: l.File.Experiment.Arms, Store: st}
	for _, a := range l.File.Experiment.Arms {
		e, err := l.Engine(a.Name, st, seed)
		if err != nil {
			log.Fatal(err)
		}
		s.Engines[a.Name] = e
	}
	srv := &http.Server{Addr: addr, Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("guided practice engine on %s, experiment %s", addr, s.ExpID)
	log.Fatal(srv.ListenAndServe())
}

// The lab sends one line per simulated day with every active student; the engine answers with their sessions.
type dayReq struct {
	Day      int          `json:"day"`
	Students []studentReq `json:"students"`
}

type studentReq struct {
	ID          string             `json:"id"`
	Design      string             `json:"design"`
	Attempts    []engine.Attempt   `json:"attempts"`
	AttemptDay  int                `json:"attempt_day"`
	Course      []string           `json:"course"`
	ExamDay     int                `json:"exam_day"`
	ExamWeights map[string]float64 `json:"exam_weights"`
	Items       int                `json:"items"`
}

type itemOut struct {
	Topic      string      `json:"topic"`
	Difficulty float64     `json:"difficulty"`
	Help       engine.Help `json:"help"`
}

type studentOut struct {
	ID    string    `json:"id"`
	Items []itemOut `json:"items"`
}

func batch(l *config.Loaded, seed uint64) {
	engines := map[string]*engine.Engine{}
	// one store for every design, so a student who moves from the pre-period to an arm keeps their history
	shared := store.NewMemory(1)
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 64<<20), 64<<20)
	w := bufio.NewWriterSize(os.Stdout, 1<<20)
	enc := json.NewEncoder(w)
	ctx := context.Background()
	for in.Scan() {
		var dr dayReq
		if err := json.Unmarshal(in.Bytes(), &dr); err != nil {
			log.Fatalf("bad request line: %v", err)
		}
		res := make([]studentOut, 0, len(dr.Students))
		for _, s := range dr.Students {
			e, ok := engines[s.Design]
			if !ok {
				var err error
				e, err = l.Engine(s.Design, shared, seed)
				if err != nil {
					log.Fatal(err)
				}
				engines[s.Design] = e
			}
			if len(s.Attempts) > 0 {
				if _, err := e.Record(ctx, s.ID, s.AttemptDay, s.Attempts); err != nil {
					log.Fatal(err)
				}
			}
			so := studentOut{ID: s.ID}
			if s.Items > 0 {
				served, err := e.Session(ctx, s.ID, planner.Request{Course: s.Course, ExamDay: s.ExamDay, Today: dr.Day, ExamWeights: s.ExamWeights, Items: s.Items})
				if err != nil {
					log.Fatal(err)
				}
				for _, sv := range served {
					h := sv.Help
					h.Cards = nil
					so.Items = append(so.Items, itemOut{Topic: sv.Item.Topic, Difficulty: sv.Item.Difficulty, Help: h})
				}
			}
			res = append(res, so)
		}
		if err := enc.Encode(map[string]any{"day": dr.Day, "students": res}); err != nil {
			log.Fatal(err)
		}
		if err := w.Flush(); err != nil {
			log.Fatal(err)
		}
	}
	if err := in.Err(); err != nil {
		log.Fatal(err)
	}
}

func calibrate(l *config.Loaded, n int, seed uint64, out string) {
	names := make([]string, 0, len(l.Models))
	for k := range l.Models {
		names = append(names, k)
	}
	sort.Strings(names)
	ms := make([]models.Model, len(names))
	for i, k := range names {
		ms[i] = l.Models[k]
	}
	stats := router.Calibrate(ms, n, seed)
	policy := router.Choose(stats, l.File.Rule, l.File.Escalate)
	b, _ := json.MarshalIndent(map[string]any{"seed": seed, "n_per_cell": n, "rule": l.File.Rule, "escalate": l.File.Escalate,
		"policy": policy, "stats": stats}, "", " ")
	if err := os.WriteFile(out, append(b, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
	for _, t := range sortedKeys(policy) {
		fmt.Printf("%-20s %s\n", t, policy[t])
	}
}

func sortedKeys(m map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
