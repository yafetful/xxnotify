CREATE TABLE delivery_logs (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    channel_id   UUID        NOT NULL REFERENCES channels (id) ON DELETE CASCADE,
    channel_type VARCHAR(20) NOT NULL,
    message      TEXT        NOT NULL,
    has_media    BOOLEAN     NOT NULL DEFAULT FALSE,
    status       VARCHAR(10) NOT NULL CHECK (status IN ('success', 'failed')),
    error_msg    TEXT,
    duration_ms  INTEGER,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_delivery_logs_user_id    ON delivery_logs (user_id);
CREATE INDEX idx_delivery_logs_created_at ON delivery_logs (created_at);
