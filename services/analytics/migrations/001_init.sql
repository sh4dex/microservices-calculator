-- Run at every start, so each statement must be safe to repeat.
-- shortcut: one repeatable script; adopt golang-migrate when the schema has to change.

-- A single row holding the number of calculations.
CREATE TABLE IF NOT EXISTS calculations (
    id    smallint PRIMARY KEY CHECK (id = 1),
    count bigint   NOT NULL
);
INSERT INTO calculations (id, count) VALUES (1, 0) ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS operations (
    name  text   PRIMARY KEY,
    count bigint NOT NULL
);

-- Calculations already counted, so a redelivered event is not counted twice.
CREATE TABLE IF NOT EXISTS processed_calculations (
    id         uuid        PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now()
);
