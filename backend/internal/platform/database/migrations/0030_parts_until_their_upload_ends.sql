ALTER TABLE upload_reservations ADD COLUMN storing_upload_id uuid;
CREATE INDEX upload_reservations_storing_idx ON upload_reservations (storing_upload_id) WHERE storing_upload_id IS NOT NULL;

CREATE TABLE unsaved_parts (
    upload_id uuid NOT NULL REFERENCES multipart_uploads (id) ON DELETE CASCADE,
    number integer NOT NULL,
    bytes bigint NOT NULL,
    PRIMARY KEY (upload_id, number),
    CONSTRAINT unsaved_parts_bytes CHECK (bytes >= 0)
);

CREATE VIEW counted_parts AS
SELECT upload_id, number, max(bytes) AS bytes FROM (
    SELECT upload_id, number, size AS bytes FROM multipart_parts
    UNION ALL
    SELECT upload_id, number, bytes FROM unsaved_parts
) parts
GROUP BY upload_id, number;
