CREATE TABLE import_errors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT now(),
    admin_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    post_payload JSONB NOT NULL,
    error_text TEXT NOT NULL
);
