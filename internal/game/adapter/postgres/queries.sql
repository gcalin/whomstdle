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

-- name: AllPeople :many
SELECT * FROM people;

-- name: UpsertPerson :exec
INSERT INTO people (id, name, aliases, alive, gender, field, country, birth_decade, active_era, languages, public_role, awards, hints)
VALUES (@id, @name, @aliases, @alive, @gender, @field, @country, @birth_decade, @active_era, @languages, @public_role, @awards, @hints)
ON CONFLICT (id) DO UPDATE SET
    name = excluded.name,
    aliases = excluded.aliases,
    alive = excluded.alive,
    gender = excluded.gender,
    field = excluded.field,
    country = excluded.country,
    birth_decade = excluded.birth_decade,
    active_era = excluded.active_era,
    languages = excluded.languages,
    public_role = excluded.public_role,
    awards = excluded.awards,
    hints = excluded.hints;

-- name: RecentPeople :many
-- The people of the last @n puzzles, oldest first.
SELECT person_id FROM (
    SELECT number, person_id FROM puzzles ORDER BY number DESC LIMIT @n::integer
) AS recent
ORDER BY number;

-- name: InsertPuzzle :exec
INSERT INTO puzzles (number, person_id) VALUES (@number, @person_id);
