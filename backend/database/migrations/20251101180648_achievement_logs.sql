-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS achievement_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    achievement_id UUID NOT NULL REFERENCES achievements(id),
    user_id UUID NOT NULL REFERENCES users(id),

    log_date DATE NOT NULL,
    completed BOOLEAN DEFAULT TRUE,    

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE achievement_logs;
-- +goose StatementEnd
