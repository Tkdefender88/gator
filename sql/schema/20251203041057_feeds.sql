-- +goose Up
-- +goose StatementBegin
create table feeds (
  id uuid primary key default gen_random_uuid(),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  name text not null,
  url text unique not null,
  user_id uuid not null references users(id) on delete cascade
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists feeds;
-- +goose StatementEnd
