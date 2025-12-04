-- name: CreateFeed :one
insert into feeds (name, url, user_id) values ($1, $2, $3) returning *;

-- name: ListFeeds :many

select f.name, f.url, u.name as user_name
from feeds f join users u on f.user_id = u.id;

-- name: CreateFeedFollow :one
with inserted_feed_follow as (
  insert into feed_follows (feed_id, user_id) values ($1, $2) returning *
) select
  inserted_feed_follow.*,
  feeds.name as feed_name,
  users.name as user_name
from inserted_feed_follow
inner join feeds on inserted_feed_follow.feed_id = feeds.id
inner join users on inserted_feed_follow.user_id = users.id;

-- name: GetFeedByURL :one
select * from feeds where url = $1;

-- name: GetFollowsByUser :many
select f.id as feed_id, u.id as user_id, u.name as user_name, f.name as feed_name, f.url as feed_url
from feed_follows ff
inner join feeds f on ff.feed_id = f.id
inner join users u on ff.user_id = u.id
where ff.user_id = $1;

-- name: RemoveFeedFollow :exec
delete from feed_follows where feed_id = $1 and user_id = $2;

-- name: MarkFeedFetched :exec
update feeds set last_fetched = $1 where id = $2;

-- name: GetNextFeedToFetch :one
select * from feeds order by last_fetched nulls first limit 1;
