-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS achievement_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    achievement_id UUID NOT NULL REFERENCES achievements(id),

    log_date DATE NOT NULL,
    completed BOOLEAN DEFAULT TRUE,    

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    UNIQUE (achievement_id, log_date)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE achievement_logs;
-- +goose StatementEnd
