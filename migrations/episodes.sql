CREATE TABLE "episodes" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "title" varchar(100) NOT NULL,
  "manifest_object_key" TEXT,
  "status" TEXT NOT NULL,
  "duration" BIGINT,
  "is_deleted" BOOLEAN NOT NULL DEFAULT FALSE,
  "catalog_id" UUID NOT NULL,
  "created_at" TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  "updated_at" TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE "episodes" ADD CONSTRAINT "catalog_episodes" FOREIGN KEY ("catalog_id") REFERENCES "catalog" ("id");

