// Command gpe-pg serves the API with Postgres storage: DATABASE_URL, CONFIG_DIR and ADDR from the environment.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/manojrevenkar12-web/guided-practice-engine/pgstore"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/api"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/config"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/engine"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func main() {
	ctx := context.Background()
	st, err := pgstore.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		log.Fatal(err)
	}
	l, err := config.Load(env("CONFIG_DIR", "config"))
	if err != nil {
		log.Fatal(err)
	}
	s := &api.Server{Engines: map[string]*engine.Engine{}, ExpID: l.File.Experiment.ID, Arms: l.File.Experiment.Arms, Store: st}
	for _, a := range l.File.Experiment.Arms {
		e, err := l.Engine(a.Name, st, 1)
		if err != nil {
			log.Fatal(err)
		}
		s.Engines[a.Name] = e
	}
	srv := &http.Server{Addr: env("ADDR", ":8080"), Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
