-- +goose Up
-- +goose StatementBegin
create or replace function update_updated_at_column()
returns trigger as $$
begin
  new.updated_at = now();
  return new;
end;
$$ language plpgsql;

create trigger update_feeds_updated_at
  before update on feeds
  for each row
  execute function update_updated_at_column();

create trigger update_users_updated_at
  before update on users
  for each row
  execute function update_updated_at_column();

create trigger update_feed_follows_updated_at
  before update on feed_follows
  for each row
  execute function update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop trigger update_feeds_updated_at on feeds;
drop trigger update_users_updated_at on users;
drop trigger update_feed_follows_updated_at on feed_follows;
drop function update_updated_at_column;
-- +goose StatementEnd
