CREATE TABLE catalog (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    title VARCHAR(100) NOT NULL,
    "type" TEXT NOT NULL,
    status TEXT NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE catalog ADD COLUMN manifest_object_key TEXT;
ALTER TABLE catalog ADD COLUMN thumbnail_object_key TEXT;
ALTER TABLE catalog ADD COLUMN duration bigint;
