-- name: PersonFor :one
-- The person for puzzle $1, with every answer column. No row: no puzzle.
SELECT p.*
FROM puzzles z
JOIN people p ON p.id = z.person_id
WHERE z.number = $1;

-- name: Names :many
SELECT id, name, aliases FROM people WHERE id = ANY(@ids::integer[]);

-- name: AllNames :many
SELECT id, name, aliases FROM people;

-- name: LastPuzzle :one
-- 0 when no puzzle is scheduled.
SELECT coalesce(max(number), 0)::integer FROM puzzles;
