-- name: CreateUser :one
insert into users (id, name, created_at, updated_at) values ($1, $2, $3, $4) returning *;

-- name: GetUser :one
select * from users where name = $1;

-- name: ResetDB :exec
delete from users where true;

-- name: ListUsers :many
select name from users;

