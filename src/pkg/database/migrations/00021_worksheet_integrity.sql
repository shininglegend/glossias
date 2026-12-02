-- +goose Up
-- Integrity fixes for the worksheet tables: a response cannot name a different
-- worksheet than its item, section dates can only name a real section, and
-- totals, dates, and confidence stay in range. Checked constraints are named
-- so the down migration can drop them.

ALTER TABLE worksheet_items
    ADD CONSTRAINT worksheet_items_id_worksheet_key UNIQUE (item_id, worksheet_id);

ALTER TABLE worksheet_responses DROP CONSTRAINT worksheet_responses_item_id_fkey;
ALTER TABLE worksheet_responses
    ADD CONSTRAINT worksheet_responses_item_worksheet_fkey
    FOREIGN KEY (item_id, worksheet_id)
    REFERENCES worksheet_items (item_id, worksheet_id) ON DELETE CASCADE;

ALTER TABLE worksheet_grading_log DROP CONSTRAINT worksheet_grading_log_item_id_fkey;
ALTER TABLE worksheet_grading_log
    ADD CONSTRAINT worksheet_grading_log_item_worksheet_fkey
    FOREIGN KEY (item_id, worksheet_id)
    REFERENCES worksheet_items (item_id, worksheet_id) ON DELETE CASCADE;

ALTER TABLE worksheet_section_dates DROP CONSTRAINT worksheet_section_dates_section_course_id_fkey;
ALTER TABLE worksheet_section_dates
    ADD CONSTRAINT worksheet_section_dates_section_course_id_fkey
    FOREIGN KEY (section_course_id)
    REFERENCES course_sections (section_course_id) ON DELETE CASCADE;

ALTER TABLE worksheets
    ADD CONSTRAINT worksheets_week_part_positive CHECK (week >= 1 AND part >= 1),
    ADD CONSTRAINT worksheets_expected_points_nonneg CHECK (expected_points IS NULL OR expected_points >= 0),
    ADD CONSTRAINT worksheets_due_after_open CHECK (due_at IS NULL OR available_from IS NULL OR due_at >= available_from);

ALTER TABLE worksheet_section_dates
    ADD CONSTRAINT worksheet_section_dates_due_after_open CHECK (due_at IS NULL OR available_from IS NULL OR due_at >= available_from);

ALTER TABLE worksheet_items
    ADD CONSTRAINT worksheet_items_points_nonneg CHECK (points >= 0),
    ADD CONSTRAINT worksheet_items_position_nonneg CHECK (position >= 0);

ALTER TABLE worksheet_responses
    ADD CONSTRAINT worksheet_responses_checks_nonneg CHECK (checks_used >= 0),
    ADD CONSTRAINT worksheet_responses_ai_confidence_range CHECK (ai_confidence IS NULL OR (ai_confidence >= 0 AND ai_confidence <= 1));

ALTER TABLE worksheet_scores
    ADD CONSTRAINT worksheet_scores_totals_sane CHECK (
        points >= 0 AND max_points >= 0 AND pending_count >= 0 AND points <= max_points
    );

ALTER TABLE worksheet_ai_verdicts
    ADD CONSTRAINT worksheet_ai_verdicts_confidence_range CHECK (confidence IS NULL OR (confidence >= 0 AND confidence <= 1));

ALTER TABLE worksheet_grading_log
    ADD CONSTRAINT worksheet_grading_log_confidence_range CHECK (confidence IS NULL OR (confidence >= 0 AND confidence <= 1));

ALTER TABLE worksheet_passages
    ADD CONSTRAINT worksheet_passages_has_text CHECK (story_id IS NOT NULL OR lines IS NOT NULL);

ALTER TABLE worksheet_media
    ADD CONSTRAINT worksheet_media_has_source CHECK (
        url IS NOT NULL OR story_id IS NOT NULL OR (bucket IS NOT NULL AND file_path IS NOT NULL)
    );

-- Nullable foreign keys are only looked up when set, so the index can skip the nulls.
DROP INDEX worksheet_media_story_idx;
CREATE INDEX worksheet_media_story_idx ON worksheet_media (story_id) WHERE story_id IS NOT NULL;
DROP INDEX worksheet_passages_story_idx;
CREATE INDEX worksheet_passages_story_idx ON worksheet_passages (story_id) WHERE story_id IS NOT NULL;
DROP INDEX worksheets_story_idx;
CREATE INDEX worksheets_story_idx ON worksheets (story_id) WHERE story_id IS NOT NULL;
DROP INDEX worksheet_items_parent_idx;
CREATE INDEX worksheet_items_parent_idx ON worksheet_items (parent_id) WHERE parent_id IS NOT NULL;
DROP INDEX worksheet_items_passage_idx;
CREATE INDEX worksheet_items_passage_idx ON worksheet_items (passage_id) WHERE passage_id IS NOT NULL;
DROP INDEX worksheet_revisions_saved_by_idx;
CREATE INDEX worksheet_revisions_saved_by_idx ON worksheet_revisions (saved_by) WHERE saved_by IS NOT NULL;
DROP INDEX worksheet_grading_log_prompt_idx;
CREATE INDEX worksheet_grading_log_prompt_idx ON worksheet_grading_log (prompt_id) WHERE prompt_id IS NOT NULL;

-- Top-level items have a null parent. NULLS NOT DISTINCT makes those share one position space.
CREATE UNIQUE INDEX worksheet_items_position_uniq
    ON worksheet_items (worksheet_id, parent_id, position) NULLS NOT DISTINCT
    WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS worksheet_items_position_uniq;

DROP INDEX worksheet_grading_log_prompt_idx;
CREATE INDEX worksheet_grading_log_prompt_idx ON worksheet_grading_log (prompt_id);
DROP INDEX worksheet_revisions_saved_by_idx;
CREATE INDEX worksheet_revisions_saved_by_idx ON worksheet_revisions (saved_by);
DROP INDEX worksheet_items_passage_idx;
CREATE INDEX worksheet_items_passage_idx ON worksheet_items (passage_id);
DROP INDEX worksheet_items_parent_idx;
CREATE INDEX worksheet_items_parent_idx ON worksheet_items (parent_id);
DROP INDEX worksheets_story_idx;
CREATE INDEX worksheets_story_idx ON worksheets (story_id);
DROP INDEX worksheet_passages_story_idx;
CREATE INDEX worksheet_passages_story_idx ON worksheet_passages (story_id);
DROP INDEX worksheet_media_story_idx;
CREATE INDEX worksheet_media_story_idx ON worksheet_media (story_id);

ALTER TABLE worksheet_media DROP CONSTRAINT worksheet_media_has_source;
ALTER TABLE worksheet_passages DROP CONSTRAINT worksheet_passages_has_text;
ALTER TABLE worksheet_grading_log DROP CONSTRAINT worksheet_grading_log_confidence_range;
ALTER TABLE worksheet_ai_verdicts DROP CONSTRAINT worksheet_ai_verdicts_confidence_range;
ALTER TABLE worksheet_scores DROP CONSTRAINT worksheet_scores_totals_sane;
ALTER TABLE worksheet_responses DROP CONSTRAINT worksheet_responses_ai_confidence_range;
ALTER TABLE worksheet_responses DROP CONSTRAINT worksheet_responses_checks_nonneg;
ALTER TABLE worksheet_items DROP CONSTRAINT worksheet_items_position_nonneg;
ALTER TABLE worksheet_items DROP CONSTRAINT worksheet_items_points_nonneg;
ALTER TABLE worksheet_section_dates DROP CONSTRAINT worksheet_section_dates_due_after_open;
ALTER TABLE worksheets DROP CONSTRAINT worksheets_due_after_open;
ALTER TABLE worksheets DROP CONSTRAINT worksheets_expected_points_nonneg;
ALTER TABLE worksheets DROP CONSTRAINT worksheets_week_part_positive;

ALTER TABLE worksheet_section_dates DROP CONSTRAINT worksheet_section_dates_section_course_id_fkey;
ALTER TABLE worksheet_section_dates
    ADD CONSTRAINT worksheet_section_dates_section_course_id_fkey
    FOREIGN KEY (section_course_id) REFERENCES courses (course_id) ON DELETE CASCADE;

ALTER TABLE worksheet_grading_log DROP CONSTRAINT worksheet_grading_log_item_worksheet_fkey;
ALTER TABLE worksheet_grading_log
    ADD CONSTRAINT worksheet_grading_log_item_id_fkey
    FOREIGN KEY (item_id) REFERENCES worksheet_items (item_id) ON DELETE CASCADE;

ALTER TABLE worksheet_responses DROP CONSTRAINT worksheet_responses_item_worksheet_fkey;
ALTER TABLE worksheet_responses
    ADD CONSTRAINT worksheet_responses_item_id_fkey
    FOREIGN KEY (item_id) REFERENCES worksheet_items (item_id) ON DELETE CASCADE;

ALTER TABLE worksheet_items DROP CONSTRAINT worksheet_items_id_worksheet_key;
