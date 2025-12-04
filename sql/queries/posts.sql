-- name: CreatePost :one
insert into posts 
  (title, url, description, published_at, feed_id)
  values ($1, $2, $3, $4, $5) returning *;

-- name: GetPostsForUser :many

select p.*, f.name as feed_name
from posts p
join feed_follows ff on p.feed_id = ff.feed_id
join feeds f on p.feed_id = f.id
where ff.user_id = $1
order by p.published_at desc
limit $2;
