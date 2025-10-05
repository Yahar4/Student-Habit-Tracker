-- +goose Up
-- +goose StatementBegin
CREATE TABLE habits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    title VARCHAR(100),
    start_date DATE DEFAULT CURRENT_DATE,
    active BOOLEAN DEFAULT TRUE,

    current_streak INT DEFAULT 0,
    longest_streak INT DEFAULT 0,
    last_completed DATE,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ 
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE habits;
-- +goose StatementEnd
