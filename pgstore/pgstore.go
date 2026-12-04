// Package pgstore is the Postgres implementation of store.Store. It is a separate module so the engine itself has no
// third-party dependencies; CI resolves pgx and runs these tests against a Postgres service container.
package pgstore

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/mastery"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/store"
)

// Store keeps mastery, items and events in Postgres.
type Store struct{ Pool *pgxpool.Pool }

var _ store.Store = (*Store)(nil)

// Open connects to Postgres.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{Pool: pool}, nil
}

// Migrate applies the schema; it is idempotent.
func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.Pool.Exec(ctx, store.Schema)
	return err
}

func (s *Store) Mastery(ctx context.Context, student string) (map[string]mastery.State, error) {
	rows, err := s.Pool.Query(ctx, `select topic, p, last_day, attempts, correct from mastery where student = $1`, student)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]mastery.State{}
	for rows.Next() {
		var topic string
		var st mastery.State
		if err := rows.Scan(&topic, &st.P, &st.LastDay, &st.Attempts, &st.Correct); err != nil {
			return nil, err
		}
		out[topic] = st
	}
	return out, rows.Err()
}

func (s *Store) SaveMastery(ctx context.Context, student string, m map[string]mastery.State) error {
	b := &pgx.Batch{}
	for topic, st := range m {
		b.Queue(`insert into mastery (student, topic, p, last_day, attempts, correct) values ($1, $2, $3, $4, $5, $6)
			on conflict (student, topic) do update set p = excluded.p, last_day = excluded.last_day,
			attempts = excluded.attempts, correct = excluded.correct`, student, topic, st.P, st.LastDay, st.Attempts, st.Correct)
	}
	return s.Pool.SendBatch(ctx, b).Close()
}

func (s *Store) SaveItem(ctx context.Context, it curriculum.Item) error {
	body, err := json.Marshal(it)
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `insert into items (id, topic, body) values ($1, $2, $3::jsonb)
		on conflict (id) do update set body = excluded.body`, it.ID, it.Topic, string(body))
	return err
}

func (s *Store) Item(ctx context.Context, id string) (curriculum.Item, error) {
	var body []byte
	var it curriculum.Item
	err := s.Pool.QueryRow(ctx, `select body from items where id = $1`, id).Scan(&body)
	if errors.Is(err, pgx.ErrNoRows) {
		return it, store.ErrNotFound
	}
	if err != nil {
		return it, err
	}
	return it, json.Unmarshal(body, &it)
}

func (s *Store) Log(ctx context.Context, e store.Event) error {
	_, err := s.Pool.Exec(ctx, `insert into events (kind, student, day, arm, topic, model, cost_usd, ok) values ($1, $2, $3, $4, $5, $6, $7, $8)`,
		e.Kind, e.Student, e.Day, e.Arm, e.Topic, e.Model, e.CostUSD, e.OK)
	return err
}
