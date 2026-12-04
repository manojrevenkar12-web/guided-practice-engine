-- Postgres schema for the engine (applied by pgstore.Migrate).
create table if not exists mastery (
  student   text not null,
  topic     text not null,
  p         double precision not null,
  last_day  integer not null,
  attempts  integer not null,
  correct   integer not null,
  primary key (student, topic)
);
create table if not exists items (
  id         text primary key,
  topic      text not null,
  body       jsonb not null,
  created_at timestamptz not null default now()
);
create table if not exists events (
  id       bigserial primary key,
  kind     text not null,
  student  text not null,
  day      integer not null,
  arm      text,
  topic    text,
  model    text,
  cost_usd double precision,
  ok       boolean not null,
  at       timestamptz not null default now()
);
create index if not exists events_kind_at on events (kind, at);
