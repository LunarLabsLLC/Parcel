ALTER TABLE multipart_uploads
    ALTER COLUMN completing_until TYPE timestamptz[] USING array_remove(ARRAY[completing_until], NULL),
    ALTER COLUMN completing_until SET DEFAULT '{}',
    ALTER COLUMN completing_until SET NOT NULL;
