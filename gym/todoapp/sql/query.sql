-- name: CreateTodo :one
INSERT INTO todos (title, completed, created_at)
VALUES (?, ?, ?)
RETURNING id, title, completed, created_at;

-- name: GetTodo :one
SELECT id, title, completed, created_at
FROM todos
WHERE id = ? LIMIT 1;

-- name: ListTodos :many
SELECT id, title, completed, created_at
FROM todos
ORDER BY created_at DESC;

-- name: UpdateTodo :exec
UPDATE todos
SET title = ?, completed = ?
WHERE id = ?;

-- name: DeleteTodo :exec
DELETE FROM todos
WHERE id = ?;
