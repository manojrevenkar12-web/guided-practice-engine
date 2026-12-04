// Package store keeps what the engine knows about students. Memory is used by tests and the lab; Postgres
// (module ../pgstore) in deployment. Both satisfy Store.
package store

import (
	"context"
	"errors"
	"sync"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/mastery"
)

// ErrNotFound is returned for a missing item.
var ErrNotFound = errors.New("not found")

// Event is something worth counting: an exposure to an experiment arm, a help reply and what it cost.
type Event struct {
	Kind    string  `json:"kind"`
	Student string  `json:"student"`
	Day     int     `json:"day"`
	Arm     string  `json:"arm,omitempty"`
	Topic   string  `json:"topic,omitempty"`
	Model   string  `json:"model,omitempty"`
	CostUSD float64 `json:"cost_usd,omitempty"`
	OK      bool    `json:"ok"`
}

// Store is the engine's persistence.
type Store interface {
	Mastery(ctx context.Context, student string) (map[string]mastery.State, error)
	SaveMastery(ctx context.Context, student string, m map[string]mastery.State) error
	SaveItem(ctx context.Context, it curriculum.Item) error
	Item(ctx context.Context, id string) (curriculum.Item, error)
	Log(ctx context.Context, e Event) error
}

// Memory is an in-process store.
type Memory struct {
	mu      sync.Mutex
	mastery map[string]map[string]mastery.State
	items   map[string]curriculum.Item
	order   []string
	MaxItem int
	Events  map[string]int
}

// NewMemory makes an empty store keeping at most maxItems items.
func NewMemory(maxItems int) *Memory {
	return &Memory{mastery: map[string]map[string]mastery.State{}, items: map[string]curriculum.Item{}, MaxItem: maxItems, Events: map[string]int{}}
}

func (m *Memory) Mastery(_ context.Context, s string) (map[string]mastery.State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[string]mastery.State{}
	for k, v := range m.mastery[s] {
		out[k] = v
	}
	return out, nil
}

func (m *Memory) SaveMastery(_ context.Context, s string, st map[string]mastery.State) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := map[string]mastery.State{}
	for k, v := range st {
		cp[k] = v
	}
	m.mastery[s] = cp
	return nil
}

func (m *Memory) SaveItem(_ context.Context, it curriculum.Item) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[it.ID]; !ok {
		m.order = append(m.order, it.ID)
	}
	m.items[it.ID] = it
	for m.MaxItem > 0 && len(m.order) > m.MaxItem {
		delete(m.items, m.order[0])
		m.order = m.order[1:]
	}
	return nil
}

func (m *Memory) Item(_ context.Context, id string) (curriculum.Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[id]
	if !ok {
		return it, ErrNotFound
	}
	return it, nil
}

func (m *Memory) Log(_ context.Context, e Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Events[e.Kind]++
	return nil
}
