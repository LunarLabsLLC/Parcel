ALTER TABLE upload_reservations
    ADD COLUMN object_key text NOT NULL DEFAULT '',
    ADD COLUMN part_number integer,
    ADD COLUMN received_bytes bigint NOT NULL DEFAULT 0,
    ADD COLUMN started_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN progress_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN sent_by jsonb NOT NULL DEFAULT '{"type": "system", "id": null, "name": "Parcel"}',
    ADD COLUMN used_key jsonb,
    ADD COLUMN link_hash bytea,
    ADD COLUMN ended_by text,
    ADD CONSTRAINT upload_reservations_ended_by CHECK (ended_by IN ('organization', 'instance'));
CREATE INDEX upload_reservations_organization_idx ON upload_reservations (organization_id);
CREATE INDEX upload_reservations_link_idx ON upload_reservations (link_hash) WHERE link_hash IS NOT NULL;
