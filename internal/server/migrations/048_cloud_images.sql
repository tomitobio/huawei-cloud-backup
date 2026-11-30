-- IMS images created from exported backups, and the ECS created from them.
CREATE TABLE cloud_images (
    id            BIGSERIAL PRIMARY KEY,
    export_run_id BIGINT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    target_id     BIGINT NOT NULL REFERENCES storage_targets(id) ON DELETE CASCADE,
    region        TEXT NOT NULL,
    bucket        TEXT NOT NULL,
    object        TEXT NOT NULL,
    name          TEXT NOT NULL,
    image_id      TEXT NOT NULL DEFAULT '',
    job_id        TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL DEFAULT 'creating', -- creating|active|failed
    error         TEXT NOT NULL DEFAULT '',
    percent       DOUBLE PRECISION NOT NULL DEFAULT 0,
    ecs_id        TEXT NOT NULL DEFAULT '',
    ecs_name      TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX cloud_images_export_run ON cloud_images (export_run_id);
