-- +goose Up
-- The importer creates a library row for every named resource before the
-- professor uploads a file or pastes a link. That placeholder has no source.
-- 00033 already dropped worksheet_media_has_source so those library
-- placeholders exist. Put the check back in a form that still allows an
-- empty row, and still rejects a bucket without a path (or a path without a
-- bucket) unless a url or a story already identifies the media.

ALTER TABLE worksheet_media DROP CONSTRAINT IF EXISTS worksheet_media_has_source;
ALTER TABLE worksheet_media
    ADD CONSTRAINT worksheet_media_has_source CHECK (
        (url IS NULL AND story_id IS NULL AND bucket IS NULL AND file_path IS NULL)
        OR url IS NOT NULL
        OR story_id IS NOT NULL
        OR (bucket IS NOT NULL AND file_path IS NOT NULL)
    );

-- +goose Down
-- Return to 00033, which left the table with no source check. Do not restore
-- the strict check or delete empty rows: 00033's down is what puts the strict
-- check back, and library placeholders are those empty rows.
ALTER TABLE worksheet_media DROP CONSTRAINT IF EXISTS worksheet_media_has_source;
