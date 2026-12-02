-- Worksheet module queries. JSON is bound as text and cast, because the pool
-- runs the simple protocol, under which pgx sends []byte as bytea and jsonb
-- rejects it.

-- name: CreateWorksheetMedia :one
INSERT INTO worksheet_media (course_id, name, kind, url, bucket, file_path, story_id)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetWorksheetMedia :one
SELECT * FROM worksheet_media WHERE media_id = $1;

-- name: ListWorksheetMediaByCourse :many
SELECT * FROM worksheet_media WHERE course_id = $1 ORDER BY name, media_id;

-- name: UpdateWorksheetMedia :one
UPDATE worksheet_media
SET name = $2, kind = $3, url = $4, bucket = $5, file_path = $6, story_id = $7
WHERE media_id = $1
RETURNING *;

-- name: DeleteWorksheetMedia :exec
DELETE FROM worksheet_media WHERE media_id = $1;

-- name: CreateWorksheetPassage :one
INSERT INTO worksheet_passages (course_id, name, story_id, lines, language_code)
VALUES ($1, $2, $3, CAST(sqlc.narg(lines)::text AS jsonb), $4)
RETURNING *;

-- name: GetWorksheetPassage :one
SELECT * FROM worksheet_passages WHERE passage_id = $1;

-- name: ListWorksheetPassagesByCourse :many
SELECT * FROM worksheet_passages WHERE course_id = $1 ORDER BY name, passage_id;

-- name: ListWorksheetPassagesForWorksheet :many
SELECT DISTINCT p.passage_id, p.course_id, p.name, p.story_id, p.lines, p.language_code
FROM worksheet_passages p
JOIN worksheet_items i ON i.passage_id = p.passage_id
WHERE i.worksheet_id = $1 AND i.deleted_at IS NULL
ORDER BY p.passage_id;

-- name: UpdateWorksheetPassage :one
UPDATE worksheet_passages
SET name = $2, story_id = $3, lines = CAST(sqlc.narg(lines)::text AS jsonb), language_code = $4
WHERE passage_id = $1
RETURNING *;

-- name: DeleteWorksheetPassage :exec
DELETE FROM worksheet_passages WHERE passage_id = $1;

-- name: CreateWorksheet :one
INSERT INTO worksheets (
    course_id, code, week, part, title, language_code, story_id, expected_points,
    status, available_from, due_at, settings, source_ref
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, CAST(sqlc.arg(settings)::text AS jsonb), $12
)
RETURNING *;

-- name: GetWorksheet :one
SELECT * FROM worksheets WHERE worksheet_id = $1;

-- name: GetWorksheetByCode :one
SELECT * FROM worksheets WHERE course_id = $1 AND code = $2;

-- name: ListWorksheetsByCourse :many
SELECT * FROM worksheets WHERE course_id = $1 ORDER BY week, part, worksheet_id;

-- name: ListPublishedWorksheetsByCourse :many
SELECT * FROM worksheets
WHERE course_id = $1 AND status = 'published'
ORDER BY week, part, worksheet_id;

-- name: UpdateWorksheet :one
UPDATE worksheets SET
    code = $3,
    week = $4,
    part = $5,
    title = $6,
    language_code = $7,
    story_id = $8,
    expected_points = $9,
    status = $10,
    available_from = $11,
    due_at = $12,
    settings = CAST(sqlc.arg(settings)::text AS jsonb),
    source_ref = $13,
    version = version + 1,
    updated_at = now()
WHERE worksheet_id = $1 AND version = $2
RETURNING *;

-- name: DeleteWorksheet :exec
DELETE FROM worksheets WHERE worksheet_id = $1;

-- name: UpsertWorksheetSectionDates :one
INSERT INTO worksheet_section_dates (section_course_id, worksheet_id, available_from, due_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (section_course_id, worksheet_id) DO UPDATE
SET available_from = EXCLUDED.available_from,
    due_at = EXCLUDED.due_at
RETURNING *;

-- name: ListWorksheetSectionDates :many
SELECT * FROM worksheet_section_dates WHERE worksheet_id = $1 ORDER BY section_course_id;

-- name: DeleteWorksheetSectionDates :exec
DELETE FROM worksheet_section_dates
WHERE section_course_id = $1 AND worksheet_id = $2;

-- name: CreateWorksheetItem :one
INSERT INTO worksheet_items (
    worksheet_id, parent_id, position, type, schema_version, config, answer_key,
    points, grading, graded_marks, passage_id, review_flags
) VALUES (
    $1, $2, $3, $4, $5,
    CAST(sqlc.arg(config)::text AS jsonb),
    CAST(sqlc.narg(answer_key)::text AS jsonb),
    $6, $7, sqlc.narg(graded_marks)::text[], $8, sqlc.arg(review_flags)::text[]
)
RETURNING *;

-- name: GetWorksheetItem :one
SELECT * FROM worksheet_items WHERE item_id = $1;

-- name: ListWorksheetItems :many
SELECT * FROM worksheet_items
WHERE worksheet_id = $1 AND deleted_at IS NULL
ORDER BY parent_id NULLS FIRST, position, item_id;

-- name: MaxWorksheetItemPosition :one
SELECT COALESCE(MAX(position), 0)::int AS max_position
FROM worksheet_items
WHERE worksheet_id = sqlc.arg(worksheet_id)
  AND parent_id IS NOT DISTINCT FROM sqlc.narg(parent_id)
  AND deleted_at IS NULL;

-- name: UpdateWorksheetItem :one
UPDATE worksheet_items SET
    parent_id = $2,
    position = $3,
    type = $4,
    schema_version = $5,
    config = CAST(sqlc.arg(config)::text AS jsonb),
    answer_key = CAST(sqlc.narg(answer_key)::text AS jsonb),
    points = $6,
    grading = $7,
    graded_marks = sqlc.narg(graded_marks)::text[],
    passage_id = $8,
    review_flags = sqlc.arg(review_flags)::text[]
WHERE item_id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteWorksheetItem :execrows
UPDATE worksheet_items SET deleted_at = now()
WHERE item_id = $1 AND deleted_at IS NULL;

-- name: CreateWorksheetTemplate :one
INSERT INTO worksheet_templates (course_id, kind, name, body)
VALUES ($1, $2, $3, CAST(sqlc.arg(body)::text AS jsonb))
RETURNING *;

-- name: GetWorksheetTemplate :one
SELECT * FROM worksheet_templates WHERE template_id = $1;

-- name: ListWorksheetTemplatesByCourse :many
SELECT * FROM worksheet_templates
WHERE course_id = $1
ORDER BY kind, name, template_id;

-- name: UpdateWorksheetTemplate :one
UPDATE worksheet_templates
SET kind = $2, name = $3, body = CAST(sqlc.arg(body)::text AS jsonb)
WHERE template_id = $1
RETURNING *;

-- name: DeleteWorksheetTemplate :exec
DELETE FROM worksheet_templates WHERE template_id = $1;

-- name: CreateWorksheetRevision :one
INSERT INTO worksheet_revisions (worksheet_id, snapshot, reason, saved_by)
VALUES ($1, CAST(sqlc.arg(snapshot)::text AS jsonb), $2, $3)
RETURNING *;

-- name: GetWorksheetRevision :one
SELECT * FROM worksheet_revisions WHERE revision_id = $1;

-- name: ListWorksheetRevisions :many
SELECT * FROM worksheet_revisions
WHERE worksheet_id = $1
ORDER BY saved_at DESC, revision_id DESC
LIMIT $2;

-- name: CreateWorksheetChart :one
INSERT INTO worksheet_charts (course_id, chart_key, definition, answer_key)
VALUES (
    $1, $2,
    CAST(sqlc.arg(definition)::text AS jsonb),
    CAST(sqlc.arg(answer_key)::text AS jsonb)
)
RETURNING *;

-- name: GetWorksheetChart :one
SELECT * FROM worksheet_charts WHERE chart_id = $1;

-- name: GetWorksheetChartByKey :one
SELECT * FROM worksheet_charts WHERE course_id = $1 AND chart_key = $2;

-- name: ListWorksheetChartsByCourse :many
SELECT * FROM worksheet_charts WHERE course_id = $1 ORDER BY chart_key, chart_id;

-- name: UpdateWorksheetChart :one
UPDATE worksheet_charts
SET chart_key = $2,
    definition = CAST(sqlc.arg(definition)::text AS jsonb),
    answer_key = CAST(sqlc.arg(answer_key)::text AS jsonb)
WHERE chart_id = $1
RETURNING *;

-- name: DeleteWorksheetChart :exec
DELETE FROM worksheet_charts WHERE chart_id = $1;

-- name: UpsertWorksheetResponse :one
INSERT INTO worksheet_responses (
    user_id, item_id, part_key, worksheet_id, value, state, verdict_source,
    ai_confidence, feedback, points_awarded, checks_used, graded_at
) VALUES (
    $1, $2, $3, $4, CAST(sqlc.arg(value)::text AS jsonb), $5, $6, $7, $8, $9, $10, $11
)
ON CONFLICT (user_id, item_id, part_key) DO UPDATE SET
    worksheet_id = EXCLUDED.worksheet_id,
    value = EXCLUDED.value,
    state = EXCLUDED.state,
    verdict_source = EXCLUDED.verdict_source,
    ai_confidence = EXCLUDED.ai_confidence,
    feedback = EXCLUDED.feedback,
    points_awarded = EXCLUDED.points_awarded,
    checks_used = EXCLUDED.checks_used,
    updated_at = now(),
    graded_at = EXCLUDED.graded_at
RETURNING *;

-- name: GetWorksheetResponse :one
SELECT * FROM worksheet_responses
WHERE user_id = $1 AND item_id = $2 AND part_key = $3;

-- name: ListWorksheetResponsesForUser :many
SELECT * FROM worksheet_responses
WHERE worksheet_id = $1 AND user_id = $2
ORDER BY item_id, part_key;

-- name: ListPendingTeacherResponsesByItem :many
SELECT * FROM worksheet_responses
WHERE state = 'pending_teacher' AND item_id = $1
ORDER BY updated_at, user_id;

-- name: ListPendingTeacherResponsesByWorksheet :many
SELECT * FROM worksheet_responses
WHERE state = 'pending_teacher' AND worksheet_id = $1
ORDER BY item_id, updated_at, user_id;

-- name: UpsertWorksheetChartCell :one
INSERT INTO worksheet_chart_cells (user_id, chart_id, row_key, col_key, value, correct)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, chart_id, row_key, col_key) DO UPDATE SET
    value = EXCLUDED.value,
    correct = EXCLUDED.correct,
    updated_at = now()
RETURNING *;

-- name: ListWorksheetChartCells :many
SELECT * FROM worksheet_chart_cells
WHERE user_id = $1 AND chart_id = $2
ORDER BY row_key, col_key;

-- name: CreateWorksheetEvent :one
INSERT INTO worksheet_events (user_id, worksheet_id, item_id, part_key, event, value, actor_id)
VALUES ($1, $2, $3, $4, $5, CAST(sqlc.narg(value)::text AS jsonb), $6)
RETURNING *;

-- name: ListWorksheetEvents :many
SELECT * FROM worksheet_events
WHERE worksheet_id = $1
ORDER BY created_at, id
LIMIT $2;

-- name: UpsertWorksheetScore :one
INSERT INTO worksheet_scores (
    user_id, worksheet_id, status, points, max_points, pending_count, submitted_at
) VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id, worksheet_id) DO UPDATE SET
    status = EXCLUDED.status,
    points = EXCLUDED.points,
    max_points = EXCLUDED.max_points,
    pending_count = EXCLUDED.pending_count,
    submitted_at = EXCLUDED.submitted_at,
    updated_at = now()
RETURNING *;

-- name: GetWorksheetScore :one
SELECT * FROM worksheet_scores WHERE user_id = $1 AND worksheet_id = $2;

-- name: ListWorksheetScoresByWorksheet :many
SELECT * FROM worksheet_scores WHERE worksheet_id = $1 ORDER BY user_id;

-- name: ListWorksheetScoresByCourse :many
SELECT s.user_id, s.worksheet_id, s.status, s.points, s.max_points, s.pending_count,
       s.submitted_at, s.updated_at, w.code, w.week, w.part, w.title
FROM worksheet_scores s
JOIN worksheets w ON w.worksheet_id = s.worksheet_id
WHERE w.course_id = $1
ORDER BY w.week, w.part, s.user_id;

-- name: GetWorksheetAIVerdict :one
SELECT * FROM worksheet_ai_verdicts
WHERE item_id = $1 AND part_key = $2 AND normalized_answer = $3;

-- name: UpsertWorksheetAIVerdict :one
INSERT INTO worksheet_ai_verdicts (
    item_id, part_key, normalized_answer, verdict, confidence, feedback, prompt_version
) VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (item_id, part_key, normalized_answer) DO UPDATE SET
    verdict = EXCLUDED.verdict,
    confidence = EXCLUDED.confidence,
    feedback = EXCLUDED.feedback,
    prompt_version = EXCLUDED.prompt_version
RETURNING *;

-- name: GetActiveWorksheetGradingPrompt :one
SELECT p.id, p.prompt_text, p.note, p.created_by, p.created_at
FROM worksheet_grading_active_prompt a
JOIN worksheet_grading_prompts p ON p.id = a.prompt_id;

-- name: ListWorksheetGradingPrompts :many
SELECT id, prompt_text, note, created_by, created_at
FROM worksheet_grading_prompts
ORDER BY id DESC;

-- name: GetWorksheetGradingPrompt :one
SELECT id, prompt_text, note, created_by, created_at
FROM worksheet_grading_prompts
WHERE id = $1;

-- name: GetWorksheetGradingPromptByText :one
SELECT id, prompt_text, note, created_by, created_at
FROM worksheet_grading_prompts
WHERE prompt_text = $1
ORDER BY id DESC
LIMIT 1;

-- name: InsertWorksheetGradingPrompt :one
INSERT INTO worksheet_grading_prompts (prompt_text, note, created_by)
VALUES ($1, $2, $3)
RETURNING id, prompt_text, note, created_by, created_at;

-- name: SetActiveWorksheetGradingPrompt :exec
INSERT INTO worksheet_grading_active_prompt (prompt_id, activated_by)
VALUES ($1, $2)
ON CONFLICT (singleton) DO UPDATE
SET prompt_id = EXCLUDED.prompt_id,
    activated_by = EXCLUDED.activated_by,
    activated_at = now();

-- name: CountWorksheetGradingPrompts :one
SELECT COUNT(*) FROM worksheet_grading_prompts;

-- name: InsertWorksheetGradingLog :one
INSERT INTO worksheet_grading_log (
    user_id, worksheet_id, item_id, part_key, student_answer, reference_answer,
    model, user_prompt, raw_response, stop_reason, input_tokens, output_tokens,
    cache_read_input_tokens, latency_ms, verdict, confidence, feedback, error, prompt_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
)
RETURNING *;

-- name: ListWorksheetGradingLogByItem :many
SELECT * FROM worksheet_grading_log
WHERE item_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2;
