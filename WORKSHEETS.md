# Worksheets — Digital Hebrew Workbook Spec

Draft, December 2026. Turns the 2022 Hebrew workbook (Picture Workbook weeks 1–6, main Workbook weeks 7–28, verb-chart appendix) into graded online worksheets.

This spec is built around one idea: **a worksheet is an ordered list of typed items, and every type is data, not code**. Nearly everything in the workbook is one of a handful of generic item types configured differently. A worksheet that does not fit still ships the same day through two escape hatches: a free response graded by the teacher or AI, and a printable page. A new item type is then one renderer, one editor form, and one grader added to a registry, with no schema change.

<!-- INVENTORY -->

## Decisions already made

These come from the course owner and are not open.

| Topic | Decision |
|---|---|
| Grading | Auto-grade wherever possible. Teacher or AI grading otherwise, chosen per item. The teacher can override any verdict. |
| Vowel points | Graded on consonants only. The answer shown after submission includes niqqud. |
| Hebrew input | Students use their own Hebrew keyboard. No on-screen keyboard. Laptop first; phone should work but is not a promise. |
| Handwriting and tracing | Stay on paper. Online they are a printable page with a "done" checkbox. |
| Matching | Click-to-match. |
| Videos and audio | Hosted on YouTube or elsewhere and linked. Watching is on the honor system with a checkbox. |
| Reporting | A per-student gradebook table. |
| Content entry | AI drafts every worksheet from the source Word files. The professor reviews and fixes drafts in an admin editor and can build new worksheets there without help. |
| Timeline | Within the 2026–27 academic year. |

## Where it lives

Inside Glossias, as a second kind of course content next to stories. Courses, sections, roles, Clerk auth, the paywall and entitlements, image storage, migrations, the integration test harness, alerting and the AI grading client all carry over. Worksheets attach to courses through a `course_worksheets` join table exactly like `course_stories` (`00016_course_stories.sql`), so one worksheet set can serve several sections and the paywall can cover worksheets with no new logic.

A worksheet may optionally point at a Glossias story (`worksheets.story_id`). The main workbook is organized around "Story 01a" through "Story 16c" and then Jonah. If those are, or become, Glossias stories, "Watch Story 01a Video" and "Listen to Story 01a Audio" items can deep-link into the story instead of an external URL. That link is optional and nothing below depends on it.

## Core model

### Worksheet

A worksheet is one numbered unit such as `7.1` or `3.2`.

| Field | Notes |
|---|---|
| `code` | `"7.1"`; unique per course. Sorting uses `week` and `part`. |
| `week`, `part` | Integers parsed from the code. |
| `title` | Optional, for example `"Story 01a"` or `"Jonah 3:10b–4:2"`. |
| `story_id` | Optional link to a Glossias story. |
| `status` | `draft` or `published`. Students see only published. |
| `available_from`, `due_at` | Optional per course; set on `course_worksheets` so sections can differ. |
| `settings` | JSON: feedback timing (`instant` / `on_submit`), attempts allowed, late policy. Defaults come from the course. |
| `source_ref` | Where the draft came from: file name and page, for the reviewer. |

### Item

Every row on a worksheet is an item. Items are ordered and may nest one level inside a `group`.

| Field | Notes |
|---|---|
| `type` | Registry key, for example `response`, `grid`, `task`. |
| `config` | JSON validated against the type's schema. Everything the student sees. |
| `answer_key` | JSON validated against the type's key schema. **Never sent to a student before their item is graded.** Stored in its own column so a missing `omit` cannot leak it. |
| `points` | Number shown as "(1 pt)" and used in the gradebook. Zero for instructions. |
| `grading` | `auto`, `auto_then_ai`, `ai`, `teacher`, `completion`, or `none`. Each type declares which modes it supports. |
| `schema_version` | Per type, so a config shape can evolve without a data migration. |
| `parent_id`, `position` | Ordering and grouping. |

### Rich text

Every prompt, instruction and label is rich text stored as a small JSON document rather than HTML. It supports mixed English and Hebrew runs with bidi isolation, italics and bold, `§` section references, verse references like `[4:2a]`, footnotes (glosses shown as a tooltip and as a numbered note), inline images, person-cue icons, and links to media resources. Hebrew runs render `dir="rtl" lang="he"` in the course's Hebrew font. Storing it as data means the importer, the editor and the AI grader all read the same structure.

### Media library

Videos, audio, flashcard decks and other links are defined once per course and referenced by name: "Puppet Story 01a", "Story 01a Audio", "Lecture 26.3: Pu'al and Hof'al Conjugations", "Chapter 07.1: 91–95". Fixing a URL fixes every worksheet that uses it. Each resource has a kind (`youtube`, `audio`, `flashcards`, `pdf`, `link`, `glossias_story`) and a URL or story id. The editor flags any reference with no URL so the professor can fill them in bulk.

## Item types

Nine generic types cover the workbook. Each one lists its config, answer key, supported grading modes and editor needs.

### 1. `instruction`

Rich text with no answer: section headings, directions, worked examples ("The first has been done for you"), word banks, and notes. Points always zero.

### 2. `task`

A checkbox for something done outside the worksheet: learn a flashcard deck, watch a video, listen to audio. Config: label, optional media reference, optional "with text / without text" note. Grading: `completion`. The workbook gives points for many of these and they count toward the total.

### 3. `duration`

"Speed-read Story 01a out loud: __ min __ sec". Config: label, media reference, whether it can repeat on the same worksheet (the main workbook asks for a speed-read before and after). Student enters minutes and seconds, or uses a built-in stopwatch. Grading: `completion`. Times are stored so the gradebook and the student can see reading speed improve across the year.

### 4. `response`

The workhorse. One answer box with a prompt. Covers short Hebrew answers, full-sentence answers, translations in either direction, "find the form in the passage", transliteration, letter names and sounds, free composition and English research questions.

Config:

- `prompt`: rich text, optionally with an image and a person cue.
- `language`: `he`, `en` or `translit`. Sets direction, font and normalization.
- `size`: `word`, `phrase`, `sentence`, `paragraph`. Sets the input box and the default grading mode.
- `timer_seconds`: optional countdown for "write for 5 minutes" items. Default is advisory; the timer never discards text.
- `required_words`: optional list for compositions that must use given words ("look for, find, then, hear, come near").
- `layout`: optional column hint so two-column workbook pages keep their pairing on wide screens.

Answer key:

- `accepted`: list of acceptable answers. Each answer is pointed Hebrew; the pointed form is what students see after grading.
- `reference`: model answer for AI and teacher grading when exact matching is not expected.
- `rubric`: optional plain-language grading notes for the AI and for the teacher.

Grading: `auto` (match against `accepted`), `auto_then_ai` (match first, AI on a miss), `ai`, `teacher`, `completion`.

### 5. `grid`

A table where each cell is either given or blank-with-answer. Covers the verb paradigm charts: rows are verbs with an English gloss, columns are persons (אני, אתה, את, הוא, היא, אנחנו, אתם, אתן, הם/הנה), one cell per row is given, the rest are to fill. Also covers one-row sequences like "fill in the missing letters of the alef-bet" and any small table exercise.

Config: column headers, row headers, cell map (`given` with text, `blank`, or `disabled`), optional reference template shown above the grid (the dotted-letter paradigm at the top of each chart page) and optional caption.

Answer key: accepted answers per blank cell.

Grading: `auto` per cell. Points are spread across blank cells and rounded to the item's total, so a "(2 pts)" chart with 72 blanks scores proportionally.

The editor can generate a paradigm grid from a template: pick a conjugation and a list of verbs, and the grid's headers and given cells fill in. The answer cells are then AI-drafted and reviewed like everything else.

### 6. `match`

Two columns; the student pairs each left item with a right item by clicking. Config: left items, right items (shuffled per student unless fixed), optional "write the letter on the line" follow-up which becomes a `response` in a group. Answer key: pairs. Grading: `auto`, per pair.

### 7. `choice`

Pick one or more from options. Used where the paper version needs a mark a keyboard cannot make: "add a different long vowel to each aleph" becomes a pick-the-vowel question with the pointed options shown. Also available as a general multiple-choice type. Grading: `auto`.

### 8. `print`

A page or region of the original workbook to print and complete on paper: alphabet tracing, handwriting practice, anything the professor wants to keep physical. Config: one or more images or a PDF, plus instructions. Student ticks "done". Grading: `completion`.

### 9. `group`

A container with a shared stimulus and child items. Covers a picture scene with several questions under it, a Hebrew passage with questions about it, and a person-cue legend that applies to a whole page. Config: optional shared rich text, image, media reference and layout. Children are any other type, one level deep.

### Person cues

The picture workbook marks first, second and third person with hand icons and uses abbreviations like (ms), (fp), (mp) in prompts. These are a small enum on `response` and `group` (`1cs`, `2ms`, `3fp` and so on) rendered as the same hand icon plus a text label for accessibility. The AI grader receives the cue so it can check agreement.

### Adding a new type

The registry entry for a type is:

1. A JSON schema for `config` and `answer_key`, shared by backend and frontend.
2. A student renderer.
3. An editor form.
4. A grader function, or none if it only supports teacher and completion grading.

No migration is needed. Until a dedicated type exists, any unforeseen exercise ships as a `response` with `teacher` or `ai` grading, or as a `print`.

## Grading

### Hebrew normalization

Auto-grading compares normalized strings. The normalizer is one Go function with a matching TypeScript port, both tested against the same fixture file.

1. Unicode NFC, then fold Hebrew presentation forms (U+FB1D–U+FB4F) to base letters.
2. Remove cantillation (U+0591–U+05AF) and vowel points and signs (U+05B0–U+05BD, U+05BF, U+05C1, U+05C2, U+05C4, U+05C5, U+05C7).
3. Treat maqaf (U+05BE) and hyphen as a space.
4. Remove punctuation: sof pasuq, geresh, gershayim, quotes, ? . , ! and the like.
5. Collapse whitespace and trim.
6. Final letters (ך ם ן ף ץ) stay distinct by default. A course setting can make a final-form slip count as correct with a note, since that is a teaching point in week 1.

English and transliteration answers are lower-cased, trimmed and stripped of punctuation. Each item can add accepted alternate spellings, for example "aleph" and "alef".

### Pipeline

1. **Exact match.** Normalize the student answer and every accepted answer. A match is correct.
2. **AI judgement** for `auto_then_ai` and `ai` items. The model gets the prompt, any picture description, the person cue, accepted answers, reference answer, rubric and the student answer. It returns `correct`, `partially_correct` or `incorrect`, a confidence, and one sentence of feedback. Word-order variation, which the samples show the professor accepts, is the main reason this tier exists.
3. **Teacher queue.** Anything the AI marks partial or low-confidence, every `teacher` item, and any item a student disputes goes to a review queue. The queue groups answers by item, so the professor grades one question across the whole class at once.
4. **Override.** A teacher verdict always wins and is kept alongside the automatic verdicts for audit.

The AI tier reuses the Produce grading client in `src/pkg/models/ai_grading.go`: same Anthropic SDK client, versioned prompts in a table like `produce_grading_prompts`, a log table like `produce_grading_log`, fail-open behavior, and the `ai_grading` alert key. A grading outage leaves answers pending for the teacher instead of failing the student.

### Points

Item points come from the workbook's "(n pts)" markers. `completion` items earn full points when ticked. `grid` and `match` earn points in proportion to correct cells or pairs. Worksheet score is the sum. Whether students may retry, and whether feedback shows per item or after submitting the whole worksheet, are worksheet settings with course defaults.

## Student experience

- **Course page.** Worksheets list by week with status: not started, in progress, submitted, graded, and score.
- **Worksheet page.** Items in workbook order. Answers autosave as the student types, so a closed laptop loses nothing. Hebrew inputs are right-to-left with `lang="he"`, spellcheck off, and a small "consonants only, vowels optional" hint.
- **Feedback.** With `instant` feedback each item can be checked as it is answered. With `on_submit` everything is graded when the worksheet is submitted. Either way, after grading each item shows correct or not, the pointed answer, and any AI or teacher feedback.
- **Printables.** Print items open the original page for printing.
- **Progress.** Reading-speed history and running totals.
- **Mobile.** Single-column layout. Grids scroll sideways inside their own box; the page itself never scrolls sideways.

## Teacher experience

- **Gradebook.** Students down the side, worksheets across the top, points in each cell, totals at the end. Click a cell to see that student's answers. Export to CSV for the LMS.
- **Review queue.** Pending AI-partial and teacher-graded answers, grouped by item.
- **Editor.** Edit any item in place on a preview of the student page. Add, delete, reorder and duplicate items. Edit accepted answers, add alternates, mark a grading mode, swap an image, link media. Publish or unpublish a worksheet. Every save is versioned so an edit can be undone.
- **Answer edits after students submit.** Adding an accepted answer re-grades existing submissions for that item automatically. Removing one never takes points away without the teacher confirming.

## Importer

The importer turns the source workbook into draft worksheets the professor reviews. It is an admin-only, run-on-demand job, not part of the student path.

1. **Input.** The original `.docx` files, which carry real Hebrew text with niqqud and the embedded images. The PDF render of each page is used alongside for layout and for cropping composite pictures.
2. **Split.** Find worksheet boundaries from headings (`1.1` boxes in the picture workbook, `Worksheet 7.1 (Story 01a)` in the main workbook).
3. **Draft items.** A model reads each worksheet's text plus its page images and returns items in the schema above, validated against the registry. Anything that fails validation is retried once and otherwise becomes an `instruction` flagged for review.
4. **Images.** Picture items use the page render cropped to the item's region at high resolution, which keeps Word's layered pictures and hand icons exactly as printed. The professor can replace any crop.
5. **Answer keys.** Two independent sources where possible:
   - Transcribe the professor's existing answer key, typed or handwritten.
   - Have the model solve the item itself.
   Where both exist and agree, the item is marked "keys agree". Where they disagree or only one exists, it is marked for review. Paradigm-chart cells are additionally checked against the conjugation rules for that chart.
6. **Media references.** Every named video, audio and deck becomes a media library entry, URL blank until filled.
7. **Review.** Drafts open in the editor with review flags highlighted. Publishing requires every flag cleared.

The first five worksheets the professor sent with handwritten keys (1.1, 2.1, 3.1, 5.1, 6.1) are the golden set: the importer runs on them first, and its output is compared with those keys to measure accuracy before the rest of the workbook is imported.

<!-- PLAN -->
