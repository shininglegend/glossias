-- +goose Up
-- The importer creates a library row for every named resource before the
-- professor uploads a file or pastes a link. That placeholder has no source.
-- A bucket without a path, or a path without a bucket, is still rejected
-- unless a url or a story already identifies the media.

ALTER TABLE worksheet_media DROP CONSTRAINT worksheet_media_has_source;
ALTER TABLE worksheet_media
    ADD CONSTRAINT worksheet_media_has_source CHECK (
        (url IS NULL AND story_id IS NULL AND bucket IS NULL AND file_path IS NULL)
        OR url IS NOT NULL
        OR story_id IS NOT NULL
        OR (bucket IS NOT NULL AND file_path IS NOT NULL)
    );

-- +goose Down
DELETE FROM worksheet_media
WHERE url IS NULL AND story_id IS NULL AND bucket IS NULL AND file_path IS NULL;

ALTER TABLE worksheet_media DROP CONSTRAINT worksheet_media_has_source;
ALTER TABLE worksheet_media
    ADD CONSTRAINT worksheet_media_has_source CHECK (
        url IS NOT NULL OR story_id IS NOT NULL OR (bucket IS NOT NULL AND file_path IS NOT NULL)
    );
