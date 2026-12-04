// Package config loads config/engine.json and config/models.json and builds engines from them.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/engine"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/experiment"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/mastery"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/models"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/router"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/store"
)

// Experiment is the live A/B test.
type Experiment struct {
	ID   string           `json:"id"`
	Arms []experiment.Arm `json:"arms"`
}

// File is config/engine.json.
type File struct {
	Mastery    mastery.Params           `json:"mastery"`
	Designs    map[string]engine.Design `json:"designs"`
	Rule       router.Rule              `json:"routing_rule"`
	Escalate   string                   `json:"escalate_model"`
	Experiment Experiment               `json:"experiment"`
}

// Loaded is everything needed to run.
type Loaded struct {
	File     File
	Profiles []models.Profile
	Models   map[string]models.Model
	Policy   map[string]string
}

// Load reads the config directory. routing.json is optional (written by `gpe calibrate`).
func Load(dir string) (*Loaded, error) {
	b, err := os.ReadFile(filepath.Join(dir, "engine.json"))
	if err != nil {
		return nil, err
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("engine.json: %w", err)
	}
	ps, err := models.LoadProfiles(filepath.Join(dir, "models.json"))
	if err != nil {
		return nil, err
	}
	l := &Loaded{File: f, Profiles: ps, Models: map[string]models.Model{}, Policy: map[string]string{}}
	for _, p := range ps {
		l.Models[p.Name] = models.Sim{P: p}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "routing.json")); err == nil {
		var rf struct {
			Policy map[string]string `json:"policy"`
		}
		if err := json.Unmarshal(b, &rf); err != nil {
			return nil, fmt.Errorf("routing.json: %w", err)
		}
		l.Policy = rf.Policy
	}
	for name, d := range f.Designs {
		d.Name = name
		f.Designs[name] = d
		for _, m := range []string{d.Fixed, d.Escalate} {
			if _, ok := l.Models[m]; m != "" && !ok {
				return nil, fmt.Errorf("design %s uses unknown model %q", name, m)
			}
		}
	}
	return l, nil
}

// Engine builds the engine for one design.
func (l *Loaded) Engine(design string, st store.Store, seed uint64) (*engine.Engine, error) {
	d, ok := l.File.Designs[design]
	if !ok {
		return nil, fmt.Errorf("unknown design %q", design)
	}
	d.Policy = l.Policy
	if d.Route && len(l.Policy) == 0 {
		return nil, fmt.Errorf("design %s routes but config/routing.json is missing: run gpe calibrate", design)
	}
	return &engine.Engine{D: d, P: l.File.Mastery, Models: l.Models, Store: st, Seed: seed}, nil
}
