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
INSERT INTO worksheet_passages (
    course_id, name, story_id, lines, language_code, numbering, show_vowels, show_cantillation
) VALUES (
    $1, $2, $3, CAST(sqlc.narg(lines)::text AS jsonb), $4, $5, $6, $7
)
RETURNING *;

-- name: GetWorksheetPassage :one
SELECT * FROM worksheet_passages WHERE passage_id = $1;

-- name: ListWorksheetPassagesByCourse :many
SELECT * FROM worksheet_passages WHERE course_id = $1 ORDER BY name, passage_id;

-- name: ListWorksheetPassagesForWorksheet :many
SELECT p.passage_id, p.course_id, p.name, p.story_id, p.lines, p.language_code,
       p.numbering, p.show_vowels, p.show_cantillation
FROM worksheet_passages p
WHERE p.passage_id IN (
    SELECT i.passage_id FROM worksheet_items i
    WHERE i.worksheet_id = $1 AND i.deleted_at IS NULL AND i.passage_id IS NOT NULL
)
ORDER BY p.passage_id;

-- name: UpdateWorksheetPassage :one
UPDATE worksheet_passages
SET name = $2, story_id = $3, lines = CAST(sqlc.narg(lines)::text AS jsonb),
    language_code = $4, numbering = $5, show_vowels = $6, show_cantillation = $7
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

-- name: LockWorksheet :one
SELECT worksheet_id FROM worksheets WHERE worksheet_id = $1 FOR UPDATE;

-- name: WorksheetHasAnswers :one
SELECT (
    EXISTS (SELECT 1 FROM worksheet_responses AS r WHERE r.worksheet_id = @worksheet_id)
    OR EXISTS (SELECT 1 FROM worksheet_scores AS s WHERE s.worksheet_id = @worksheet_id)
    OR EXISTS (SELECT 1 FROM worksheet_grading_log AS g WHERE g.worksheet_id = @worksheet_id)
) AS has_answers;

-- name: BumpWorksheetVersion :execrows
UPDATE worksheets
SET version = version + 1, updated_at = now()
WHERE worksheet_id = $1 AND version = $2;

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

-- name: ListWorksheetItemsForStudent :many
SELECT item_id, worksheet_id, parent_id, position, type, schema_version,
       config, points, grading, graded_marks, passage_id
FROM worksheet_items
WHERE worksheet_id = $1 AND deleted_at IS NULL
ORDER BY parent_id NULLS FIRST, position, item_id;

-- name: ListWorksheetItemAnswerKeys :many
SELECT item_id, answer_key
FROM worksheet_items
WHERE worksheet_id = sqlc.arg(worksheet_id)
  AND item_id = ANY(sqlc.arg(item_ids)::int[])
  AND deleted_at IS NULL;

-- name: CountLiveChildren :one
SELECT COUNT(*) FROM worksheet_items
WHERE parent_id = $1 AND deleted_at IS NULL;

-- name: ItemHasResponses :one
SELECT EXISTS (
    SELECT 1 FROM worksheet_responses WHERE item_id = $1
) AS has_responses;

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
-- Scoped to the worksheet the caller authorized, so an item id from another
-- worksheet matches nothing.
UPDATE worksheet_items SET deleted_at = now()
WHERE (item_id = @item_id OR parent_id = @item_id)
  AND worksheet_id = @worksheet_id
  AND deleted_at IS NULL;

-- name: SoftDeleteWorksheetItemsByID :exec
-- Hides exactly these rows, not their children (restore decides each row).
UPDATE worksheet_items SET deleted_at = now()
WHERE worksheet_id = @worksheet_id
  AND item_id = ANY(@item_ids::int[])
  AND deleted_at IS NULL;

-- name: ListItemsWithResponses :many
SELECT DISTINCT item_id FROM worksheet_responses
WHERE item_id = ANY(@item_ids::int[]);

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

-- name: LockWorksheetChart :one
SELECT chart_id FROM worksheet_charts WHERE chart_id = $1 FOR UPDATE;

-- name: ChartHasCells :one
SELECT EXISTS (
    SELECT 1 FROM worksheet_chart_cells WHERE chart_id = $1
) AS has_cells;

-- name: GetWorksheetChartForStudent :one
SELECT chart_id, course_id, chart_key, definition
FROM worksheet_charts WHERE chart_id = $1;

-- name: ListWorksheetChartsForStudent :many
SELECT chart_id, course_id, chart_key, definition
FROM worksheet_charts WHERE course_id = $1
ORDER BY chart_key, chart_id;

-- name: UpsertWorksheetResponse :one
INSERT INTO worksheet_responses (
    user_id, item_id, part_key, worksheet_id, value, state, checks_used
) VALUES (
    $1, $2, $3, $4, CAST(sqlc.arg(value)::text AS jsonb), 'saved', 0
)
ON CONFLICT (user_id, item_id, part_key) DO UPDATE SET
    value = EXCLUDED.value,
    updated_at = now()
WHERE worksheet_responses.state = 'saved'
RETURNING *;

-- name: CheckWorksheetResponse :one
UPDATE worksheet_responses SET
    state = sqlc.arg(state),
    verdict_source = sqlc.narg(verdict_source),
    ai_confidence = sqlc.narg(ai_confidence),
    feedback = sqlc.narg(feedback),
    points_awarded = sqlc.narg(points_awarded),
    checks_used = checks_used + 1,
    graded_at = COALESCE(sqlc.narg(graded_at), now()),
    updated_at = now()
WHERE user_id = sqlc.arg(user_id)
  AND item_id = sqlc.arg(item_id)
  AND part_key = sqlc.arg(part_key)
  AND checks_used < sqlc.arg(max_checks)
RETURNING *;

-- name: UpsertWorksheetResponses :many
INSERT INTO worksheet_responses (
    user_id, item_id, part_key, worksheet_id, value, state, checks_used
)
SELECT @user_id, p.item_id, p.part_key, @worksheet_id, CAST(p.value AS jsonb), 'saved', 0
FROM (
    SELECT unnest(@item_ids::int[]) AS item_id,
           unnest(@part_keys::text[]) AS part_key,
           unnest(@values::text[]) AS value
) AS p
WHERE EXISTS (
    SELECT 1 FROM worksheet_items i
    WHERE i.item_id = p.item_id AND i.worksheet_id = @worksheet_id AND i.deleted_at IS NULL
)
ON CONFLICT (user_id, item_id, part_key) DO UPDATE SET
    value = EXCLUDED.value,
    updated_at = now()
WHERE worksheet_responses.state = 'saved'
RETURNING *;

-- name: CheckWorksheetResponses :many
UPDATE worksheet_responses AS r SET
    state = p.state,
    verdict_source = NULLIF(p.verdict_source, ''),
    ai_confidence = NULLIF(p.ai_confidence, '')::real,
    feedback = NULLIF(p.feedback, ''),
    points_awarded = NULLIF(p.points_awarded, '')::numeric,
    checks_used = r.checks_used + 1,
    graded_at = now(),
    updated_at = now()
FROM (
    SELECT unnest(@item_ids::int[]) AS item_id,
           unnest(@part_keys::text[]) AS part_key,
           unnest(@states::text[]) AS state,
           unnest(@verdict_sources::text[]) AS verdict_source,
           unnest(@ai_confidences::text[]) AS ai_confidence,
           unnest(@feedbacks::text[]) AS feedback,
           unnest(@points::text[]) AS points_awarded
) AS p
WHERE r.user_id = @user_id
  AND r.worksheet_id = @worksheet_id
  AND r.item_id = p.item_id
  AND r.part_key = p.part_key
  AND r.checks_used < @max_checks
  AND EXISTS (
      SELECT 1 FROM worksheet_items i
      WHERE i.item_id = r.item_id AND i.deleted_at IS NULL
  )
RETURNING r.*;

-- name: GetWorksheetResponse :one
SELECT * FROM worksheet_responses
WHERE user_id = $1 AND item_id = $2 AND part_key = $3;

-- name: ListWorksheetResponsesForUser :many
SELECT r.* FROM worksheet_responses r
JOIN worksheet_items i ON i.item_id = r.item_id
WHERE r.worksheet_id = $1 AND r.user_id = $2 AND i.deleted_at IS NULL
ORDER BY r.item_id, r.part_key;

-- name: ListPendingTeacherResponsesByItem :many
SELECT * FROM worksheet_responses
WHERE state = 'pending_teacher' AND item_id = $1
ORDER BY updated_at, user_id;

-- name: ListPendingTeacherResponsesByWorksheet :many
SELECT * FROM worksheet_responses
WHERE state = 'pending_teacher' AND worksheet_id = $1
ORDER BY item_id, updated_at, user_id;

-- name: ListPendingTeacherQueue :many
-- One read of the class queue: pending answers grouped later by item, with
-- the question and key the teacher needs in order to grade them.
-- An answer still pending_ai after ten minutes is shown too: its job was
-- lost (redeploy, store failure) or no AI service is installed.
SELECT r.user_id, r.item_id, r.part_key, r.value, r.state, r.feedback, r.ai_confidence, r.updated_at,
       i.position, i.type, i.points, i.grading, i.config, i.answer_key
FROM worksheet_responses r
JOIN worksheet_items i ON i.item_id = r.item_id AND i.deleted_at IS NULL
WHERE r.worksheet_id = $1
  AND (r.state = 'pending_teacher'
       OR (r.state = 'pending_ai' AND r.updated_at < now() - interval '10 minutes'))
ORDER BY i.position, i.item_id, r.updated_at, r.user_id, r.part_key;

-- name: ListWorksheetResponsesByItem :many
SELECT * FROM worksheet_responses
WHERE item_id = $1
ORDER BY user_id, part_key;

-- name: ListWorksheetResponsesForUsers :many
SELECT r.* FROM worksheet_responses r
JOIN worksheet_items i ON i.item_id = r.item_id AND i.deleted_at IS NULL
WHERE r.worksheet_id = @worksheet_id AND r.user_id = ANY(@user_ids::text[])
ORDER BY r.user_id, r.item_id, r.part_key;

-- name: SetWorksheetResponseVerdicts :exec
-- Teacher verdicts and regrades. checks_used stays put: this is not a student check.
UPDATE worksheet_responses AS r SET
    state = p.state,
    verdict_source = NULLIF(p.verdict_source, ''),
    feedback = NULLIF(p.feedback, ''),
    points_awarded = NULLIF(p.points, '')::numeric,
    graded_at = now(),
    updated_at = now()
FROM (
    SELECT unnest(@user_ids::text[]) AS user_id,
           unnest(@part_keys::text[]) AS part_key,
           unnest(@states::text[]) AS state,
           unnest(@verdict_sources::text[]) AS verdict_source,
           unnest(@feedbacks::text[]) AS feedback,
           unnest(@points::text[]) AS points
) AS p
WHERE r.worksheet_id = @worksheet_id
  AND r.item_id = @item_id
  AND r.user_id = p.user_id
  AND r.part_key = p.part_key;

-- name: EnsureWorksheetScores :exec
INSERT INTO worksheet_scores (user_id, worksheet_id, status, points, max_points, pending_count)
SELECT u, @worksheet_id, 'in_progress', 0, 0, 0
FROM unnest(@user_ids::text[]) AS u
ON CONFLICT (user_id, worksheet_id) DO NOTHING;

-- name: LockWorksheetScoresForUsers :many
SELECT * FROM worksheet_scores
WHERE worksheet_id = @worksheet_id AND user_id = ANY(@user_ids::text[])
FOR UPDATE;

-- name: UpsertWorksheetScores :exec
INSERT INTO worksheet_scores (
    user_id, worksheet_id, status, points, max_points, pending_count, submitted_at
)
SELECT u.user_id, @worksheet_id, u.status, u.points::numeric, u.max_points::numeric,
       u.pending::int, NULLIF(u.submitted_at, '')::timestamptz
FROM (
    SELECT unnest(@user_ids::text[]) AS user_id,
           unnest(@statuses::text[]) AS status,
           unnest(@points::text[]) AS points,
           unnest(@max_points::text[]) AS max_points,
           unnest(@pendings::text[]) AS pending,
           unnest(@submitted_ats::text[]) AS submitted_at
) AS u
ON CONFLICT (user_id, worksheet_id) DO UPDATE SET
    status = EXCLUDED.status,
    points = EXCLUDED.points,
    max_points = EXCLUDED.max_points,
    pending_count = EXCLUDED.pending_count,
    submitted_at = EXCLUDED.submitted_at,
    updated_at = now();

-- name: InsertWorksheetReviewEvents :exec
INSERT INTO worksheet_events (user_id, worksheet_id, item_id, part_key, event, value, actor_id)
SELECT e.user_id, @worksheet_id, @item_id, NULLIF(e.part_key, ''), e.event,
       CAST(NULLIF(e.value, '') AS jsonb), NULLIF(@actor_id::text, '')
FROM (
    SELECT unnest(@user_ids::text[]) AS user_id,
           unnest(@part_keys::text[]) AS part_key,
           unnest(@events::text[]) AS event,
           unnest(@values::text[]) AS value
) AS e;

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

-- name: UpsertWorksheetChartCells :many
INSERT INTO worksheet_chart_cells (user_id, chart_id, row_key, col_key, value, correct)
SELECT @user_id, @chart_id, p.row_key, p.col_key, p.value,
       CASE p.correct WHEN 'true' THEN TRUE WHEN 'false' THEN FALSE ELSE NULL END
FROM (
    SELECT unnest(@row_keys::text[]) AS row_key,
           unnest(@col_keys::text[]) AS col_key,
           unnest(@values::text[]) AS value,
           unnest(@corrects::text[]) AS correct
) AS p
ON CONFLICT (user_id, chart_id, row_key, col_key) DO UPDATE SET
    value = EXCLUDED.value,
    correct = EXCLUDED.correct,
    updated_at = now()
RETURNING *;

-- name: ListWorksheetChartsForGrading :many
SELECT chart_id, course_id, chart_key, definition, answer_key
FROM worksheet_charts
WHERE course_id = @course_id
  AND (
    chart_key = ANY(@chart_keys::text[])
    OR chart_id = ANY(@chart_ids::int[])
  )
ORDER BY chart_key, chart_id;

-- name: ListWorksheetChartsForStudentByRef :many
SELECT chart_id, course_id, chart_key, definition
FROM worksheet_charts
WHERE course_id = @course_id
  AND (
    chart_key = ANY(@chart_keys::text[])
    OR chart_id = ANY(@chart_ids::int[])
  )
ORDER BY chart_key, chart_id;

-- name: ListWorksheetChartCellsForCharts :many
SELECT user_id, chart_id, row_key, col_key, value, correct, updated_at
FROM worksheet_chart_cells
WHERE user_id = @user_id
  AND chart_id = ANY(@chart_ids::int[])
ORDER BY chart_id, row_key, col_key;

-- name: UpsertWorksheetChartCellsBatch :many
INSERT INTO worksheet_chart_cells (user_id, chart_id, row_key, col_key, value, correct)
SELECT @user_id, p.chart_id, p.row_key, p.col_key, p.value,
       CASE p.correct WHEN 'true' THEN TRUE WHEN 'false' THEN FALSE ELSE NULL END
FROM (
    SELECT unnest(@chart_ids::int[]) AS chart_id,
           unnest(@row_keys::text[]) AS row_key,
           unnest(@col_keys::text[]) AS col_key,
           unnest(@values::text[]) AS value,
           unnest(@corrects::text[]) AS correct
) AS p
ON CONFLICT (user_id, chart_id, row_key, col_key) DO UPDATE SET
    value = EXCLUDED.value,
    correct = EXCLUDED.correct,
    updated_at = now()
RETURNING *;

-- name: CreateWorksheetEvent :one
INSERT INTO worksheet_events (user_id, worksheet_id, item_id, part_key, event, value, actor_id)
VALUES ($1, $2, $3, $4, $5, CAST(sqlc.narg(value)::text AS jsonb), $6)
RETURNING *;

-- name: ListWorksheetEvents :many
SELECT * FROM worksheet_events
WHERE worksheet_id = $1
ORDER BY created_at DESC, id DESC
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

-- name: EnsureWorksheetScore :exec
INSERT INTO worksheet_scores (user_id, worksheet_id, status, points, max_points, pending_count)
VALUES ($1, $2, 'in_progress', 0, 0, 0)
ON CONFLICT (user_id, worksheet_id) DO NOTHING;

-- name: GetWorksheetScoreForUpdate :one
SELECT * FROM worksheet_scores
WHERE user_id = $1 AND worksheet_id = $2
FOR UPDATE;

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

-- name: DeleteWorksheetAIVerdictsByItem :exec
DELETE FROM worksheet_ai_verdicts WHERE item_id = $1;

-- name: DeleteWorksheetAIVerdictsByItems :exec
DELETE FROM worksheet_ai_verdicts WHERE item_id = ANY(@item_ids::int[]);

-- name: SettleWorksheetAIResponse :execrows
-- Applies an AI outcome only while the answer is still waiting on the AI
-- tier on the same answer the job graded. Zero rows means the student
-- reopened the item or a teacher settled it; the caller leaves it.
UPDATE worksheet_responses SET
    state = sqlc.arg(state),
    verdict_source = NULLIF(sqlc.arg(verdict_source)::text, ''),
    ai_confidence = NULLIF(sqlc.arg(ai_confidence)::text, '')::real,
    feedback = NULLIF(sqlc.arg(feedback)::text, ''),
    points_awarded = NULLIF(sqlc.arg(points_awarded)::text, '')::numeric,
    graded_at = now(),
    updated_at = now()
WHERE user_id = sqlc.arg(user_id)
  AND item_id = sqlc.arg(item_id)
  AND part_key = sqlc.arg(part_key)
  AND value = CAST(sqlc.arg(value)::text AS jsonb)
  AND state = 'pending_ai';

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

-- Student API (W4) ---------------------------------------------------------

-- name: GetWorksheetCourseAccess :one
-- Everything the student API needs to decide access to a course's worksheets
-- in one round trip: admin rights, the trial flag, which of the course and its
-- sections the user is enrolled in, and every section id (for the paywall).
SELECT
    (EXISTS (SELECT 1 FROM users u WHERE u.user_id = sqlc.arg(user_id) AND u.is_super_admin)
     OR EXISTS (SELECT 1 FROM course_admins ca
                WHERE ca.user_id = sqlc.arg(user_id) AND ca.course_id = c.course_id))::boolean AS is_admin,
    c.is_trial,
    ARRAY(
        SELECT cu.course_id FROM course_users cu
        WHERE cu.user_id = sqlc.arg(user_id)
          AND (cu.course_id = c.course_id
               OR cu.course_id IN (SELECT cs.section_course_id FROM course_sections cs
                                   WHERE cs.parent_course_id = c.course_id))
        ORDER BY cu.course_id
    )::int[] AS enrolled_course_ids,
    ARRAY(
        SELECT cs.section_course_id FROM course_sections cs
        WHERE cs.parent_course_id = c.course_id
        ORDER BY cs.section_course_id
    )::int[] AS section_ids
FROM courses c
WHERE c.course_id = sqlc.arg(course_id);

-- name: ListWorksheetSectionDatesForSections :many
SELECT sd.* FROM worksheet_section_dates sd
JOIN worksheets w ON w.worksheet_id = sd.worksheet_id
WHERE w.course_id = sqlc.arg(course_id)
  AND sd.section_course_id = ANY(sqlc.arg(section_ids)::int[]);

-- name: ListWorksheetScoresForUserInCourse :many
SELECT s.* FROM worksheet_scores s
JOIN worksheets w ON w.worksheet_id = s.worksheet_id
WHERE w.course_id = sqlc.arg(course_id) AND s.user_id = sqlc.arg(user_id);

-- name: AutosaveWorksheetResponses :many
-- Writes answers while they are still open: never checked, or checked wrong
-- or partly right with checks left. Reopening clears the verdict and points
-- but keeps checks_used, so the next check spends one more.
INSERT INTO worksheet_responses (
    user_id, item_id, part_key, worksheet_id, value, state, checks_used
)
SELECT @user_id, p.item_id, p.part_key, @worksheet_id, CAST(p.value AS jsonb), 'saved', 0
FROM (
    SELECT unnest(@item_ids::int[]) AS item_id,
           unnest(@part_keys::text[]) AS part_key,
           unnest(@values::text[]) AS value
) AS p
WHERE EXISTS (
    SELECT 1 FROM worksheet_items i
    WHERE i.item_id = p.item_id AND i.worksheet_id = @worksheet_id AND i.deleted_at IS NULL
)
ON CONFLICT (user_id, item_id, part_key) DO UPDATE SET
    value = EXCLUDED.value,
    state = 'saved',
    verdict_source = NULL,
    ai_confidence = NULL,
    feedback = NULL,
    points_awarded = NULL,
    graded_at = NULL,
    updated_at = now()
WHERE worksheet_responses.state = 'saved'
   OR (worksheet_responses.state IN ('incorrect', 'partial')
       AND worksheet_responses.checks_used < @max_checks)
RETURNING *;

-- name: ListWorksheetResponsesForScore :many
-- Read inside the score lock so totals include every committed grade.
SELECT r.* FROM worksheet_responses r
JOIN worksheet_items i ON i.item_id = r.item_id
WHERE r.worksheet_id = $1 AND r.user_id = $2 AND i.deleted_at IS NULL
ORDER BY r.item_id, r.part_key;

-- name: InsertWorksheetEvents :exec
INSERT INTO worksheet_events (user_id, worksheet_id, item_id, part_key, event, value, actor_id)
SELECT @user_id, @worksheet_id, NULLIF(e.item_id, 0), NULLIF(e.part_key, ''), e.event,
       CAST(NULLIF(e.value, '') AS jsonb), NULLIF(@actor_id::text, '')
FROM (
    SELECT unnest(@item_ids::int[]) AS item_id,
           unnest(@part_keys::text[]) AS part_key,
           unnest(@events::text[]) AS event,
           unnest(@values::text[]) AS value
) AS e;

-- Stories a course owns or has linked, for the library pickers.
-- name: ListWorksheetCourseStories :many
SELECT s.story_id, s.week_number, s.day_letter, COALESCE(en.title, '') AS title
FROM stories s
LEFT JOIN story_titles en ON en.story_id = s.story_id AND en.language_code = 'en'
WHERE s.course_id = sqlc.arg(course_id)
   OR EXISTS (
       SELECT 1 FROM course_stories cs
       WHERE cs.course_id = sqlc.arg(course_id) AND cs.story_id = s.story_id
   )
ORDER BY s.week_number, s.day_letter, s.story_id;

-- name: WorksheetStoryInCourse :one
SELECT EXISTS (
    SELECT 1 FROM stories s
    WHERE s.story_id = $2
      AND (
          s.course_id = $1
          OR EXISTS (
              SELECT 1 FROM course_stories cs
              WHERE cs.course_id = $1 AND cs.story_id = s.story_id
          )
      )
) AS in_course;

-- name: ListWorksheetStoryLinks :many
SELECT worksheet_id, code, week, part, title, language_code, story_id, version
FROM worksheets
WHERE course_id = $1
ORDER BY week, part, worksheet_id;

-- name: SetWorksheetStory :one
UPDATE worksheets
SET story_id = $4, version = version + 1, updated_at = now()
WHERE worksheet_id = $1 AND course_id = $2 AND version = $3
RETURNING worksheet_id, code, week, part, title, language_code, story_id, version;

-- name: CreateWorksheetLegend :one
INSERT INTO worksheet_legend (course_id, name, kind, label, media_id, position)
VALUES (
    $1, $2, $3, $4, $5,
    COALESCE(
        sqlc.narg(position)::int,
        (SELECT COALESCE(MAX(position), -1) + 1 FROM worksheet_legend WHERE course_id = $1)
    )
)
RETURNING *;

-- name: GetWorksheetLegend :one
SELECT * FROM worksheet_legend WHERE legend_id = $1;

-- name: ListWorksheetLegendByCourse :many
SELECT * FROM worksheet_legend WHERE course_id = $1 ORDER BY position, legend_id;

-- name: UpdateWorksheetLegend :one
UPDATE worksheet_legend
SET name = $2, kind = $3, label = $4, media_id = $5, position = $6
WHERE legend_id = $1
RETURNING *;

-- name: DeleteWorksheetLegend :exec
DELETE FROM worksheet_legend WHERE legend_id = $1;

-- name: InsertWorksheetLegendDefaults :many
INSERT INTO worksheet_legend (course_id, name, kind, label, position)
SELECT @course_id::int, src.name, src.kind, src.label, src.pos
FROM (
    SELECT generate_subscripts(@names::text[], 1) AS ord,
           unnest(@names::text[]) AS name,
           unnest(@kinds::text[]) AS kind,
           unnest(@labels::text[]) AS label,
           unnest(@positions::int[]) AS pos
) AS src
ON CONFLICT (course_id, name) DO NOTHING
RETURNING *;

-- name: UpsertImportedWorksheetMedia :many
-- Create empty library rows for names the importer found. An existing row
-- keeps its file and link; the professor already filled it.
INSERT INTO worksheet_media (course_id, name, kind, url, bucket, file_path)
SELECT @course_id, n.name, n.kind,
       NULLIF(n.url, ''), NULLIF(n.bucket, ''), NULLIF(n.file_path, '')
FROM (
    SELECT unnest(@names::text[]) AS name,
           unnest(@kinds::text[]) AS kind,
           unnest(@urls::text[]) AS url,
           unnest(@buckets::text[]) AS bucket,
           unnest(@file_paths::text[]) AS file_path
) AS n
ON CONFLICT (course_id, name) DO UPDATE
SET url = COALESCE(worksheet_media.url, EXCLUDED.url),
    bucket = COALESCE(worksheet_media.bucket, EXCLUDED.bucket),
    file_path = COALESCE(worksheet_media.file_path, EXCLUDED.file_path)
RETURNING media_id, name;

-- name: UpsertImportedWorksheetPassages :many
INSERT INTO worksheet_passages (course_id, name, lines, language_code)
SELECT @course_id, p.name, CAST(p.lines AS jsonb), @language_code
FROM (
    SELECT unnest(@names::text[]) AS name,
           unnest(@lines::text[]) AS lines
) AS p
ON CONFLICT (course_id, name) DO UPDATE
SET lines = EXCLUDED.lines,
    language_code = EXCLUDED.language_code
RETURNING passage_id, name;

-- name: UpsertImportedWorksheetCharts :many
INSERT INTO worksheet_charts (course_id, chart_key, definition, answer_key)
SELECT @course_id, c.chart_key, CAST(c.definition AS jsonb), CAST(c.answer_key AS jsonb)
FROM (
    SELECT unnest(@chart_keys::text[]) AS chart_key,
           unnest(@definitions::text[]) AS definition,
           unnest(@answer_keys::text[]) AS answer_key
) AS c
ON CONFLICT (course_id, chart_key) DO UPDATE
SET definition = EXCLUDED.definition,
    answer_key = EXCLUDED.answer_key
-- Never overwrite a chart students have already filled in.
WHERE NOT EXISTS (
    SELECT 1 FROM worksheet_chart_cells AS c WHERE c.chart_id = worksheet_charts.chart_id
)
RETURNING chart_id, chart_key;

-- name: CreateImportedWorksheetItems :many
-- Parents and their one level of children in one round trip. parent_client_id
-- is empty for a top-level item. Positions are unique among siblings.
-- graded_marks '-' means no per-item override (NULL).
WITH input AS (
    SELECT
        unnest(@client_ids::text[]) AS client_id,
        unnest(@parent_client_ids::text[]) AS parent_client_id,
        unnest(@positions::int[]) AS position,
        unnest(@types::text[]) AS type,
        unnest(@schema_versions::int[]) AS schema_version,
        unnest(@configs::text[]) AS config,
        unnest(@answer_keys::text[]) AS answer_key,
        unnest(@points::text[]) AS points,
        unnest(@gradings::text[]) AS grading,
        unnest(@review_flags::text[]) AS review_flags,
        unnest(@passage_ids::int[]) AS passage_id,
        unnest(@graded_marks::text[]) AS graded_marks
),
parents AS (
    INSERT INTO worksheet_items (
        worksheet_id, parent_id, position, type, schema_version, config, answer_key,
        points, grading, review_flags, passage_id, graded_marks
    )
    SELECT
        @worksheet_id,
        NULL,
        u.position,
        u.type,
        u.schema_version,
        CAST(u.config AS jsonb),
        CAST(NULLIF(u.answer_key, '') AS jsonb),
        CAST(u.points AS numeric),
        u.grading,
        CASE WHEN u.review_flags = '' THEN '{}'::text[] ELSE string_to_array(u.review_flags, ',') END,
        NULLIF(u.passage_id, 0),
        CASE WHEN u.graded_marks = '-' THEN NULL
             WHEN u.graded_marks = '' THEN '{}'::text[]
             ELSE string_to_array(u.graded_marks, ',') END
    FROM input AS u
    WHERE u.parent_client_id = ''
    RETURNING item_id, position
),
parent_map AS (
    SELECT p.item_id, u.client_id
    FROM parents AS p
    JOIN input AS u ON u.position = p.position AND u.parent_client_id = ''
),
children AS (
    INSERT INTO worksheet_items (
        worksheet_id, parent_id, position, type, schema_version, config, answer_key,
        points, grading, review_flags, passage_id, graded_marks
    )
    SELECT
        @worksheet_id,
        pm.item_id,
        u.position,
        u.type,
        u.schema_version,
        CAST(u.config AS jsonb),
        CAST(NULLIF(u.answer_key, '') AS jsonb),
        CAST(u.points AS numeric),
        u.grading,
        CASE WHEN u.review_flags = '' THEN '{}'::text[] ELSE string_to_array(u.review_flags, ',') END,
        NULLIF(u.passage_id, 0),
        CASE WHEN u.graded_marks = '-' THEN NULL
             WHEN u.graded_marks = '' THEN '{}'::text[]
             ELSE string_to_array(u.graded_marks, ',') END
    FROM input AS u
    JOIN parent_map AS pm ON pm.client_id = u.parent_client_id
    WHERE u.parent_client_id <> ''
    RETURNING item_id, parent_id, position
)
SELECT pm.item_id, pm.client_id
FROM parent_map AS pm
UNION ALL
SELECT c.item_id, u.client_id
FROM children AS c
JOIN input AS u ON u.position = c.position AND u.parent_client_id <> ''
JOIN parent_map AS pm ON pm.item_id = c.parent_id AND pm.client_id = u.parent_client_id;

-- Gradebook (W8) -----------------------------------------------------------

-- name: GetGradebookCellStudent :one
-- A user's name and email, only when they belong to the course (enrolled in
-- it or one of its sections, at any status) or have work on the worksheet.
SELECT u.user_id, u.email, u.name
FROM users u
WHERE u.user_id = @user_id
  AND (
    EXISTS (
        SELECT 1 FROM course_users cu
        WHERE cu.user_id = u.user_id
          AND (cu.course_id = @course_id
               OR cu.course_id IN (SELECT cs.section_course_id FROM course_sections cs
                                   WHERE cs.parent_course_id = @course_id))
    )
    OR EXISTS (SELECT 1 FROM worksheet_scores s
               WHERE s.user_id = u.user_id AND s.worksheet_id = @worksheet_id)
    OR EXISTS (SELECT 1 FROM worksheet_responses r
               WHERE r.user_id = u.user_id AND r.worksheet_id = @worksheet_id)
  );

-- name: ListGradebookStudents :many
-- Active students for the gradebook roster. course_ids is the parent course,
-- one section, or both. unassigned_only drops anyone also enrolled in section_ids.
SELECT u.user_id, u.email, u.name
FROM users u
WHERE u.user_id IN (
    SELECT cu.user_id
    FROM course_users cu
    WHERE cu.status = 'active'
      AND cu.course_id = ANY(sqlc.arg(course_ids)::int[])
)
AND (
    sqlc.arg(unassigned_only)::boolean = false
    OR NOT EXISTS (
        SELECT 1
        FROM course_users cu
        WHERE cu.user_id = u.user_id
          AND cu.status = 'active'
          AND cu.course_id = ANY(sqlc.arg(section_ids)::int[])
    )
)
ORDER BY u.name, u.email, u.user_id;

-- name: ListGradebookWorksheets :many
SELECT worksheet_id, code, week, part, title, expected_points
FROM worksheets
WHERE course_id = $1 AND status = 'published'
ORDER BY week, part, worksheet_id;

-- name: ListGradebookItems :many
-- Includes soft-deleted items. The gradebook keeps them once students have answered.
SELECT item_id, parent_id, position, type, points, grading, config, answer_key, deleted_at
FROM worksheet_items
WHERE worksheet_id = $1
ORDER BY parent_id NULLS FIRST, position, item_id;

-- name: ListGradebookResponses :many
SELECT item_id, part_key, value, state, verdict_source, feedback, points_awarded, updated_at
FROM worksheet_responses
WHERE worksheet_id = $1 AND user_id = $2
ORDER BY item_id, part_key;

-- name: ListReadingSpeeds :many
-- Duration answers for the published worksheets, one row per student per item.
SELECT r.user_id,
       w.worksheet_id, w.code, w.week, w.part, w.title,
       i.item_id, i.position, i.config,
       r.value, r.state, r.updated_at,
       s.submitted_at
FROM worksheet_responses r
JOIN worksheet_items i ON i.item_id = r.item_id
JOIN worksheets w ON w.worksheet_id = r.worksheet_id
LEFT JOIN worksheet_scores s
    ON s.user_id = r.user_id AND s.worksheet_id = w.worksheet_id
WHERE w.course_id = sqlc.arg(course_id)
  AND w.status = 'published'
  AND i.type = 'duration'
  AND i.deleted_at IS NULL
  AND r.part_key = ''
  AND r.user_id = ANY(sqlc.arg(user_ids)::text[])
ORDER BY w.week, w.part, i.position, r.user_id;

-- name: CountWorksheetScores :one
SELECT COUNT(*)::int AS n FROM worksheet_scores WHERE worksheet_id = $1;

-- name: ListWorksheetItemsIncludingDeleted :many
SELECT * FROM worksheet_items WHERE worksheet_id = $1 ORDER BY item_id;

-- name: SetWorksheetItemPositions :execrows
UPDATE worksheet_items AS i
SET position = p.position
FROM (
    SELECT unnest(@item_ids::int[]) AS item_id,
           unnest(@positions::int[]) AS position
) AS p
WHERE i.worksheet_id = @worksheet_id
  AND i.item_id = p.item_id
  AND i.deleted_at IS NULL;

-- name: RestoreWorksheetItems :execrows
-- Writes a revision's items back in one statement, undeleting any that were
-- deleted. Callers move the live rows out of the way first so the final
-- positions cannot collide. 0 means no parent/passage; '' means no key and
-- '-' means no graded-marks override.
UPDATE worksheet_items AS i SET
    parent_id = NULLIF(u.parent_id, 0),
    position = u.position,
    type = u.type,
    schema_version = u.schema_version,
    config = CAST(u.config AS jsonb),
    answer_key = CAST(NULLIF(u.answer_key, '') AS jsonb),
    points = CAST(u.points AS numeric),
    grading = u.grading,
    graded_marks = CASE WHEN u.graded_marks = '-' THEN NULL
                        WHEN u.graded_marks = '' THEN '{}'::text[]
                        ELSE string_to_array(u.graded_marks, ',') END,
    passage_id = NULLIF(u.passage_id, 0),
    review_flags = CASE WHEN u.review_flags = '' THEN '{}'::text[] ELSE string_to_array(u.review_flags, ',') END,
    deleted_at = NULL
FROM (
    SELECT unnest(@item_ids::int[]) AS item_id,
           unnest(@parent_ids::int[]) AS parent_id,
           unnest(@positions::int[]) AS position,
           unnest(@types::text[]) AS type,
           unnest(@schema_versions::int[]) AS schema_version,
           unnest(@configs::text[]) AS config,
           unnest(@answer_keys::text[]) AS answer_key,
           unnest(@points::text[]) AS points,
           unnest(@gradings::text[]) AS grading,
           unnest(@graded_marks::text[]) AS graded_marks,
           unnest(@passage_ids::int[]) AS passage_id,
           unnest(@review_flags::text[]) AS review_flags
) AS u
WHERE i.worksheet_id = @worksheet_id
  AND i.item_id = u.item_id;

-- name: ListWorksheetChartRefs :many
-- Ids and keys only, for checking that items' chart_refs resolve.
SELECT chart_id, chart_key FROM worksheet_charts WHERE course_id = $1 ORDER BY chart_key;

-- name: ListLiveItemsByChart :many
-- Live items in the course whose config points at this chart by key or id.
SELECT i.* FROM worksheet_items AS i
JOIN worksheets AS w ON w.worksheet_id = i.worksheet_id
WHERE w.course_id = @course_id
  AND i.deleted_at IS NULL
  AND (i.config -> 'chart_ref' ->> 'chart_key' = @chart_key::text
       OR i.config -> 'chart_ref' ->> 'chart_id' = @chart_id::text)
ORDER BY i.worksheet_id, i.item_id;

-- name: ListWorksheetScoreUsers :many
SELECT user_id FROM worksheet_scores WHERE worksheet_id = $1 ORDER BY user_id;

-- name: WorksheetMediaObjectShared :one
-- Whether another library row (any course) still points at this storage
-- object; a course copy shares objects with its source.
SELECT EXISTS (
    SELECT 1 FROM worksheet_media
    WHERE bucket = @bucket AND file_path = @file_path AND media_id <> @media_id
) AS shared;

-- name: CopyCourseMedia :many
INSERT INTO worksheet_media (course_id, name, kind, url, bucket, file_path, story_id)
SELECT @dest_course_id, src.name, src.kind, src.url, src.bucket, src.file_path, src.story_id
FROM worksheet_media AS src
WHERE src.course_id = @source_course_id
ON CONFLICT (course_id, name) DO UPDATE
SET name = worksheet_media.name
RETURNING media_id, name;

-- name: CopyCoursePassages :many
INSERT INTO worksheet_passages (course_id, name, story_id, lines, language_code,
                                numbering, show_vowels, show_cantillation)
SELECT @dest_course_id, src.name, src.story_id, src.lines, src.language_code,
       src.numbering, src.show_vowels, src.show_cantillation
FROM worksheet_passages AS src
WHERE src.course_id = @source_course_id
ON CONFLICT (course_id, name) DO UPDATE
SET lines = EXCLUDED.lines,
    language_code = EXCLUDED.language_code,
    numbering = EXCLUDED.numbering,
    show_vowels = EXCLUDED.show_vowels,
    show_cantillation = EXCLUDED.show_cantillation
RETURNING passage_id, name;

-- name: CopyCourseCharts :many
INSERT INTO worksheet_charts (course_id, chart_key, definition, answer_key)
SELECT @dest_course_id, src.chart_key, src.definition, src.answer_key
FROM worksheet_charts AS src
WHERE src.course_id = @source_course_id
ON CONFLICT (course_id, chart_key) DO UPDATE
SET definition = EXCLUDED.definition,
    answer_key = EXCLUDED.answer_key
RETURNING chart_id, chart_key;

-- name: CopyCourseTemplates :many
INSERT INTO worksheet_templates (course_id, kind, name, body)
SELECT @dest_course_id, src.kind, src.name, src.body
FROM worksheet_templates AS src
WHERE src.course_id = @source_course_id
ON CONFLICT (course_id, kind, name) DO UPDATE
SET body = EXCLUDED.body
RETURNING template_id, kind, name;

-- name: CopyCourseLegend :exec
INSERT INTO worksheet_legend (course_id, name, kind, label, media_id, position)
SELECT @dest_course_id, src.name, src.kind, src.label, dest.media_id, src.position
FROM worksheet_legend AS src
LEFT JOIN worksheet_media AS old ON old.media_id = src.media_id
LEFT JOIN worksheet_media AS dest
  ON dest.course_id = @dest_course_id AND dest.name = old.name
WHERE src.course_id = @source_course_id
ON CONFLICT (course_id, name) DO NOTHING;

-- name: CopyCourseWorksheets :many
-- A copied set starts as drafts so last term's published sheets are not opened
-- for the new course's students until the professor publishes them.
INSERT INTO worksheets (
    course_id, code, week, part, title, language_code, story_id, expected_points,
    status, settings, source_ref
)
SELECT @dest_course_id, src.code, src.week, src.part, src.title, src.language_code,
       src.story_id, src.expected_points, 'draft', src.settings, 'copy of ' || src.code
FROM worksheets AS src
WHERE src.course_id = @source_course_id
RETURNING worksheet_id, code;

-- name: ListCourseWorksheetItems :many
SELECT i.item_id, i.worksheet_id, i.parent_id, i.position, i.type, i.schema_version,
       i.config, i.answer_key, i.points, i.grading, i.graded_marks, i.passage_id,
       i.review_flags, w.code
FROM worksheet_items AS i
JOIN worksheets AS w ON w.worksheet_id = i.worksheet_id
WHERE w.course_id = $1 AND i.deleted_at IS NULL
ORDER BY w.week, w.part, i.parent_id NULLS FIRST, i.position, i.item_id;
