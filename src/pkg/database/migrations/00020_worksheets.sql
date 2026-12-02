-- +goose Up
-- Worksheet module. Table shapes follow WORKSHEETS.md "Data model".
-- Foreign-key columns that are not already the leading column of an index
-- are indexed so ON DELETE CASCADE does not scan the child table.

CREATE TABLE worksheet_media (
    media_id  SERIAL PRIMARY KEY,
    course_id INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    name      TEXT NOT NULL,
    kind      TEXT NOT NULL CHECK (kind IN ('youtube', 'populi', 'video', 'audio', 'image',
                                            'flashcards', 'reading', 'link', 'glossias_story')),
    url       TEXT,
    bucket    TEXT,
    file_path TEXT,
    story_id  INTEGER REFERENCES stories (story_id) ON DELETE SET NULL,
    UNIQUE (course_id, name)
);

CREATE INDEX worksheet_media_story_idx ON worksheet_media (story_id);

CREATE TABLE worksheet_passages (
    passage_id    SERIAL PRIMARY KEY,
    course_id     INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    story_id      INTEGER REFERENCES stories (story_id) ON DELETE SET NULL,
    lines         JSONB,
    language_code TEXT NOT NULL,
    UNIQUE (course_id, name)
);

CREATE INDEX worksheet_passages_story_idx ON worksheet_passages (story_id);

CREATE TABLE worksheets (
    worksheet_id    SERIAL PRIMARY KEY,
    course_id       INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    code            TEXT NOT NULL,
    week            INTEGER NOT NULL,
    part            INTEGER NOT NULL,
    title           TEXT,
    language_code   TEXT NOT NULL,
    story_id        INTEGER REFERENCES stories (story_id) ON DELETE SET NULL,
    expected_points NUMERIC,
    status          TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    available_from  TIMESTAMPTZ,
    due_at          TIMESTAMPTZ,
    settings        JSONB NOT NULL DEFAULT '{}',
    version         INTEGER NOT NULL DEFAULT 1,
    source_ref      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (course_id, code)
);

CREATE INDEX worksheets_course_order_idx ON worksheets (course_id, week, part);
CREATE INDEX worksheets_story_idx ON worksheets (story_id);

-- section_course_id is a course that is a section (course_sections.section_course_id).
CREATE TABLE worksheet_section_dates (
    section_course_id INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    worksheet_id      INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    available_from    TIMESTAMPTZ,
    due_at            TIMESTAMPTZ,
    PRIMARY KEY (section_course_id, worksheet_id)
);

CREATE INDEX worksheet_section_dates_worksheet_idx ON worksheet_section_dates (worksheet_id);

CREATE TABLE worksheet_items (
    item_id        SERIAL PRIMARY KEY,
    worksheet_id   INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    parent_id      INTEGER REFERENCES worksheet_items (item_id) ON DELETE CASCADE,
    position       INTEGER NOT NULL,
    type           TEXT NOT NULL,
    schema_version INTEGER NOT NULL DEFAULT 1,
    config         JSONB NOT NULL,
    answer_key     JSONB,
    points         NUMERIC NOT NULL DEFAULT 0,
    grading        TEXT NOT NULL CHECK (grading IN ('auto', 'auto_then_ai', 'ai', 'teacher',
                                                    'completion', 'none')),
    graded_marks   TEXT[],
    passage_id     INTEGER REFERENCES worksheet_passages (passage_id) ON DELETE SET NULL,
    review_flags   TEXT[] NOT NULL DEFAULT '{}',
    deleted_at     TIMESTAMPTZ
);

CREATE INDEX worksheet_items_order_idx ON worksheet_items (worksheet_id, parent_id, position)
    WHERE deleted_at IS NULL;
CREATE INDEX worksheet_items_parent_idx ON worksheet_items (parent_id);
CREATE INDEX worksheet_items_passage_idx ON worksheet_items (passage_id);

CREATE TABLE worksheet_templates (
    template_id SERIAL PRIMARY KEY,
    course_id   INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    kind        TEXT NOT NULL CHECK (kind IN ('worksheet', 'item')),
    name        TEXT NOT NULL,
    body        JSONB NOT NULL,
    UNIQUE (course_id, kind, name)
);

CREATE TABLE worksheet_revisions (
    revision_id  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    worksheet_id INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    snapshot     JSONB NOT NULL,
    reason       TEXT NOT NULL CHECK (reason IN ('autosave', 'publish', 'restore', 'import')),
    saved_by     TEXT REFERENCES users (user_id) ON DELETE SET NULL,
    saved_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX worksheet_revisions_worksheet_idx ON worksheet_revisions (worksheet_id, saved_at DESC);
CREATE INDEX worksheet_revisions_saved_by_idx ON worksheet_revisions (saved_by);

CREATE TABLE worksheet_charts (
    chart_id   SERIAL PRIMARY KEY,
    course_id  INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    chart_key  TEXT NOT NULL,
    definition JSONB NOT NULL,
    answer_key JSONB NOT NULL,
    UNIQUE (course_id, chart_key)
);

CREATE TABLE worksheet_responses (
    user_id        TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    item_id        INTEGER NOT NULL REFERENCES worksheet_items (item_id) ON DELETE CASCADE,
    part_key       TEXT NOT NULL DEFAULT '',
    worksheet_id   INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    value          JSONB NOT NULL,
    state          TEXT NOT NULL DEFAULT 'saved'
                   CHECK (state IN ('saved', 'correct', 'partial', 'incorrect',
                                    'pending_ai', 'pending_teacher')),
    verdict_source TEXT CHECK (verdict_source IN ('auto', 'ai', 'teacher', 'completion')),
    ai_confidence  REAL,
    feedback       TEXT,
    points_awarded NUMERIC,
    checks_used    INTEGER NOT NULL DEFAULT 0,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    graded_at      TIMESTAMPTZ,
    PRIMARY KEY (user_id, item_id, part_key)
);

CREATE INDEX worksheet_responses_sheet_user_idx ON worksheet_responses (worksheet_id, user_id);
CREATE INDEX worksheet_responses_item_idx ON worksheet_responses (item_id);
CREATE INDEX worksheet_responses_review_idx ON worksheet_responses (item_id)
    WHERE state = 'pending_teacher';

CREATE TABLE worksheet_chart_cells (
    user_id    TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    chart_id   INTEGER NOT NULL REFERENCES worksheet_charts (chart_id) ON DELETE CASCADE,
    row_key    TEXT NOT NULL,
    col_key    TEXT NOT NULL,
    value      TEXT NOT NULL,
    correct    BOOLEAN,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, chart_id, row_key, col_key)
);

CREATE INDEX worksheet_chart_cells_chart_idx ON worksheet_chart_cells (chart_id);

CREATE TABLE worksheet_events (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      TEXT NOT NULL,
    worksheet_id INTEGER NOT NULL,
    item_id      INTEGER,
    part_key     TEXT,
    event        TEXT NOT NULL CHECK (event IN ('check', 'submit', 'ai_grade', 'teacher_grade',
                                                'regrade', 'dispute')),
    value        JSONB,
    actor_id     TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX worksheet_events_sheet_idx ON worksheet_events (worksheet_id, created_at);

CREATE TABLE worksheet_scores (
    user_id       TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    worksheet_id  INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    status        TEXT NOT NULL CHECK (status IN ('in_progress', 'submitted', 'graded')),
    points        NUMERIC NOT NULL DEFAULT 0,
    max_points    NUMERIC NOT NULL DEFAULT 0,
    pending_count INTEGER NOT NULL DEFAULT 0,
    submitted_at  TIMESTAMPTZ,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, worksheet_id)
);

CREATE INDEX worksheet_scores_worksheet_idx ON worksheet_scores (worksheet_id);

CREATE TABLE worksheet_ai_verdicts (
    item_id           INTEGER NOT NULL REFERENCES worksheet_items (item_id) ON DELETE CASCADE,
    part_key          TEXT NOT NULL,
    normalized_answer TEXT NOT NULL,
    verdict           TEXT NOT NULL CHECK (verdict IN ('correct', 'partially_correct', 'incorrect')),
    confidence        REAL,
    feedback          TEXT,
    prompt_version    INTEGER,
    PRIMARY KEY (item_id, part_key, normalized_answer)
);

-- Versioned worksheet grader prompt, mirroring produce_grading_prompts.
-- Versions are append-only; worksheet_grading_active_prompt points at the one in use.
CREATE TABLE worksheet_grading_prompts (
    id          SERIAL PRIMARY KEY,
    prompt_text TEXT NOT NULL,
    note        TEXT,
    created_by  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE worksheet_grading_active_prompt (
    singleton    BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (singleton),
    prompt_id    INTEGER NOT NULL REFERENCES worksheet_grading_prompts (id),
    activated_by TEXT,
    activated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One row per grading run, mirroring produce_grading_log (token counts, the
-- prompt version, and the raw model reply). Failures are logged too.
CREATE TABLE worksheet_grading_log (
    id                       SERIAL PRIMARY KEY,
    user_id                  TEXT NOT NULL,
    worksheet_id             INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    item_id                  INTEGER NOT NULL REFERENCES worksheet_items (item_id) ON DELETE CASCADE,
    part_key                 TEXT NOT NULL DEFAULT '',
    student_answer           TEXT NOT NULL,
    reference_answer         TEXT NOT NULL DEFAULT '',
    model                    TEXT,
    user_prompt              TEXT,
    raw_response             TEXT,
    stop_reason              TEXT,
    input_tokens             INTEGER,
    output_tokens            INTEGER,
    cache_read_input_tokens  INTEGER,
    latency_ms               INTEGER,
    verdict                  TEXT,
    confidence               REAL,
    feedback                 TEXT,
    error                    TEXT,
    prompt_id                INTEGER REFERENCES worksheet_grading_prompts (id),
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX worksheet_grading_log_item_idx ON worksheet_grading_log (item_id, created_at DESC);
CREATE INDEX worksheet_grading_log_worksheet_idx ON worksheet_grading_log (worksheet_id, created_at DESC);
CREATE INDEX worksheet_grading_log_prompt_idx ON worksheet_grading_log (prompt_id);

-- +goose Down
DROP TABLE IF EXISTS worksheet_grading_log;
DROP TABLE IF EXISTS worksheet_grading_active_prompt;
DROP TABLE IF EXISTS worksheet_grading_prompts;
DROP TABLE IF EXISTS worksheet_ai_verdicts;
DROP TABLE IF EXISTS worksheet_scores;
DROP TABLE IF EXISTS worksheet_events;
DROP TABLE IF EXISTS worksheet_chart_cells;
DROP TABLE IF EXISTS worksheet_responses;
DROP TABLE IF EXISTS worksheet_charts;
DROP TABLE IF EXISTS worksheet_revisions;
DROP TABLE IF EXISTS worksheet_templates;
DROP TABLE IF EXISTS worksheet_items;
DROP TABLE IF EXISTS worksheet_section_dates;
DROP TABLE IF EXISTS worksheets;
DROP TABLE IF EXISTS worksheet_passages;
DROP TABLE IF EXISTS worksheet_media;
