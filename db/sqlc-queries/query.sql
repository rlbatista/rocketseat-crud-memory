-- name: CreateUser :one
INSERT INTO public.users
(id, first_name, last_name, biography)
VALUES(gen_random_uuid(), $1, $2, $3)
RETURNING *;

-- name: ListUsers :many
SELECT id, first_name, last_name, biography
FROM public.users
ORDER BY first_name;

-- name: GetUserById :one
SELECT id, first_name, last_name, biography
FROM public.users
WHERE id = $1;

-- name: UpdateUser :one
UPDATE public.users
SET first_name=$2, last_name=$3, biography=$4
WHERE id=$1
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM public.users
WHERE id=$1;