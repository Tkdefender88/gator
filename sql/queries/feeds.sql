-- name: CreateFeed :one
insert into feeds (name, url, user_id) values ($1, $2, $3) returning *;

-- name: ListFeeds :many

select f.name, f.url, u.name as user_name
from feeds f join users u on f.user_id = u.id;
