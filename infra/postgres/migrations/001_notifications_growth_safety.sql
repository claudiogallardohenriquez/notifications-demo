-- Safe for repeated local runs. New indexes are built concurrently so reads
-- and writes can continue while an existing table is indexed.
CREATE INDEX CONCURRENTLY IF NOT EXISTS notifications_user_created_v2_idx
    ON notifications (user_id, created_at DESC, id DESC);
DROP INDEX CONCURRENTLY IF EXISTS notifications_user_created_idx;

CREATE INDEX CONCURRENTLY IF NOT EXISTS outbox_events_pending_v2_idx
    ON outbox_events (created_at, id) WHERE published_at IS NULL;
DROP INDEX CONCURRENTLY IF EXISTS outbox_events_pending_idx;

CREATE INDEX CONCURRENTLY IF NOT EXISTS processed_events_processed_at_idx
    ON processed_events (processed_at);

DO $$
DECLARE
    fk_is_restrict boolean;
BEGIN
    SELECT confdeltype = 'r' INTO fk_is_restrict
    FROM pg_constraint
    WHERE conname = 'outbox_events_aggregate_id_fkey'
      AND conrelid = 'outbox_events'::regclass;

    IF fk_is_restrict IS DISTINCT FROM true THEN
        ALTER TABLE outbox_events
            DROP CONSTRAINT IF EXISTS outbox_events_aggregate_id_fkey;
        ALTER TABLE outbox_events
            ADD CONSTRAINT outbox_events_aggregate_id_fkey
            FOREIGN KEY (aggregate_id) REFERENCES notifications(id)
            ON DELETE RESTRICT NOT VALID;
    END IF;
END $$;

ALTER TABLE outbox_events VALIDATE CONSTRAINT outbox_events_aggregate_id_fkey;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'notifications_metadata_object_check'
          AND conrelid = 'notifications'::regclass
    ) THEN
        ALTER TABLE notifications
            ADD CONSTRAINT notifications_metadata_object_check
            CHECK (jsonb_typeof(metadata) = 'object') NOT VALID;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'outbox_events_payload_object_check'
          AND conrelid = 'outbox_events'::regclass
    ) THEN
        ALTER TABLE outbox_events
            ADD CONSTRAINT outbox_events_payload_object_check
            CHECK (jsonb_typeof(payload) = 'object') NOT VALID;
    END IF;
END $$;

ALTER TABLE notifications VALIDATE CONSTRAINT notifications_metadata_object_check;
ALTER TABLE outbox_events VALIDATE CONSTRAINT outbox_events_payload_object_check;
