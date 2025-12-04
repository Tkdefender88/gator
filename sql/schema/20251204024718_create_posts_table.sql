-- +goose Up
-- +goose StatementBegin
create table posts (
  id uuid primary key default gen_random_uuid(),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  title text not null,
  url text not null unique,
  description text not null,
  published_at timestamptz not null,
  feed_id uuid not null references feeds(id) on delete cascade
);

create trigger update_posts_updated_at
  before update on posts
  for each row
  execute function update_updated_at_column();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop trigger update_posts_updated_at on posts;
drop table if exists posts;
-- +goose StatementEnd
