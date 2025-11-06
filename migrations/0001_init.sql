-- +goose Up
CREATE TABLE IF NOT EXISTS couriers (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    phone      TEXT NOT NULL UNIQUE,
    status     TEXT NOT NULL CHECK (status IN ('available','busy','paused')),
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS couriers_set_updated_at ON couriers;

CREATE TRIGGER couriers_set_updated_at
BEFORE UPDATE ON couriers
FOR EACH ROW EXECUTE PROCEDURE set_updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS couriers_set_updated_at ON couriers;

-- +goose StatementBegin
DROP FUNCTION IF EXISTS set_updated_at();
-- +goose StatementEnd

DROP TABLE IF EXISTS couriers;
