ALTER TABLE moderation_policy
    ADD COLUMN public_exposure text,
    ADD COLUMN public_exposure_limit text,
    ADD COLUMN hash_scan_attestation jsonb,
    ADD CONSTRAINT moderation_policy_public_exposure CHECK (public_exposure IN ('allowed', 'requires_hash_scanner', 'disabled')),
    ADD CONSTRAINT moderation_policy_public_exposure_limit CHECK (public_exposure_limit IN ('allowed', 'requires_hash_scanner', 'disabled'));

ALTER TABLE objects ADD COLUMN hash_checked boolean NOT NULL DEFAULT false;
