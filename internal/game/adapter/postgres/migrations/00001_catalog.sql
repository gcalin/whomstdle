-- +goose Up
CREATE TABLE people (
    id integer PRIMARY KEY CHECK (id >= 1),
    name text NOT NULL UNIQUE CHECK (name <> ''),
    aliases text[] NOT NULL DEFAULT '{}',
    --- One column per question
    alive text NOT NULL CHECK (alive <> ''),
    gender text NOT NULL CHECK (gender <> ''),
    field text NOT NULL CHECK (field <> ''),
    country text NOT NULL CHECK (country <> ''),
    birth_decade text NOT NULL CHECK (birth_decade <> ''),
    active_era text NOT NULL CHECK (active_era <> ''),
    languages text NOT NULL CHECK (languages <> ''),
    public_role text NOT NULL CHECK (public_role <> ''),
    awards text NOT NULL CHECK (awards <> ''),
    -- At least one hint, and no empty hint.
    hints text[] NOT NULL CHECK (cardinality(hints) >= 1 AND '' <> ALL (hints))
);

CREATE TABLE puzzles (
    number    integer PRIMARY KEY CHECK (number >= 1),
    person_id integer NOT NULL REFERENCES people (id)
);

-- +goose Down
DROP TABLE puzzles;
DROP TABLE people;
