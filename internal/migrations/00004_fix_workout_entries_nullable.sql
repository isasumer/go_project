-- +goose Up
-- +goose StatementBegin

ALTER TABLE workout_entries
    DROP COLUMN IF EXISTS distance_meters,
    DROP COLUMN IF EXISTS calories_burned,
    ALTER COLUMN reps DROP NOT NULL,
    ALTER COLUMN weight DROP NOT NULL,
    ALTER COLUMN duration_seconds DROP NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE workout_entries
    ADD COLUMN IF NOT EXISTS distance_meters DOUBLE PRECISION,
    ADD COLUMN IF NOT EXISTS calories_burned INTEGER,
    ALTER COLUMN reps SET NOT NULL,
    ALTER COLUMN weight SET NOT NULL,
    ALTER COLUMN duration_seconds SET NOT NULL;

-- +goose StatementEnd


