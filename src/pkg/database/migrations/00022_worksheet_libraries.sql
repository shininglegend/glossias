-- +goose Up
-- Shared libraries (W10).
--
-- worksheet_media_has_source forbade a named resource with no file or link.
-- The importer and quick entry create those empty rows, and the missing-media
-- view is the list of them, so the check cannot stay.
ALTER TABLE worksheet_media DROP CONSTRAINT worksheet_media_has_source;

-- Line labels and what the passage view shows. The stored text stays fully
-- marked; the viewer hides vowels or cantillation from these flags.
ALTER TABLE worksheet_passages
    ADD COLUMN numbering TEXT NOT NULL DEFAULT 'digit' CHECK (numbering IN ('digit', 'hebrew')),
    ADD COLUMN show_vowels BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN show_cantillation BOOLEAN NOT NULL DEFAULT false;

-- Characters, picture symbols, and person-cue labels, defined once per course.
-- media_id is not the leading column of another index, so it is indexed on its
-- own; course_id is covered by the unique key.
CREATE TABLE worksheet_legend (
    legend_id SERIAL PRIMARY KEY,
    course_id INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    name      TEXT NOT NULL,
    kind      TEXT NOT NULL CHECK (kind IN ('character', 'symbol', 'person_cue')),
    label     TEXT NOT NULL,
    media_id  INTEGER REFERENCES worksheet_media (media_id) ON DELETE SET NULL,
    position  INTEGER NOT NULL DEFAULT 0 CHECK (position >= 0),
    UNIQUE (course_id, name)
);

CREATE INDEX worksheet_legend_order_idx ON worksheet_legend (course_id, position, legend_id);
CREATE INDEX worksheet_legend_media_idx ON worksheet_legend (media_id) WHERE media_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS worksheet_legend_media_idx;
DROP TABLE IF EXISTS worksheet_legend;

ALTER TABLE worksheet_passages
    DROP COLUMN IF EXISTS show_cantillation,
    DROP COLUMN IF EXISTS show_vowels,
    DROP COLUMN IF EXISTS numbering;

-- NOT VALID: library placeholders (no url, story, or file) created since
-- 00022 would fail the strict check. Existing rows are left as they are; new
-- and updated rows must have a source again.
ALTER TABLE worksheet_media
    ADD CONSTRAINT worksheet_media_has_source CHECK (
        url IS NOT NULL OR story_id IS NOT NULL OR (bucket IS NOT NULL AND file_path IS NOT NULL)
    ) NOT VALID;
