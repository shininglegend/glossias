# Worksheets — Digital Hebrew Workbook Spec

Draft, December 2026. This turns the 2022 Hebrew workbook into graded online worksheets. The workbook has three parts: the Picture Workbook (weeks 1–6), the main Workbook (weeks 7–28), and the verb-chart appendix.

The design rests on one idea. **A worksheet is an ordered list of typed items, and each item is data, not code.** Every exercise in the workbook is one of eleven general item types with different settings. A worksheet that doesn't fit still ships the same day through two fallbacks. One is a free answer graded by the teacher or AI. The other is a printable page. A twelfth type can be added later as one renderer, one editor form and one grader in a registry. No database change is needed.

The per-page inventory behind this spec is in `docs/worksheets/inventory/`. Read its README first: the five files number their new type codes independently, so codes clash between files. Match codes by name, not number.

## Task breakdown

These tasks can run in parallel where dependencies allow, in the same style as `SUMMER_2026.md`. "Depends on" means the listed task must be merged first. Complexity is 1–10 on how hard it is to get right, not on how much code it is. File counts include new and modified files, excluding SQLC output and lockfiles.

- [ ] **W1 — Schema, SQLC and models.** All tables in "Data model" below, queries, `sqlc generate`, model functions, and seed data for the integration harness (`src/pkg/testdb/seed`). *Depends on: nothing.* *Complexity: 6/10 · ~16 files.*
- [ ] **W2 — Item type registry.** JSON Schemas for the eleven types' `config` and `answer_key`, plus the rich-text document format. They live in one shared directory and are validated in Go and TypeScript, with generated TS types. Fixtures for every type are taken from real workbook items. *Depends on: nothing.* *Complexity: 6/10 · ~30 files, mostly small schemas.*
- [ ] **W3 — Hebrew normalizer and auto-graders.** Pure functions with no I/O: normalization, pointing modes, set matching, numeric tolerance, pattern validation, and per-type auto-graders. A Go version and a TS port are tested against one shared fixture file. *Depends on: nothing.* *Complexity: 6/10 · ~8 files. Small, but every grade flows through it.*
- [ ] **W4 — Student API.** List a course's worksheets, fetch one with keys stripped, autosave a response, check an item, submit a worksheet, and read results. Covers course access and the paywall, query budgets, and integration-baseline entries. *Depends on: W1, W2, W3.* *Complexity: 7/10 · ~12 files.*
- [ ] **W5 — Student UI.** A renderer for each type, a rich-text renderer with bidi isolation, right-to-left inputs, a vowel palette for pointed items, a sticky shared stimulus, autosave, feedback display, a passage side panel, and a phone layout. *Depends on: W2, W4.* *Complexity: 8/10 · ~25 files.*
- [ ] **W6 — AI grading tier.** Generalize `src/pkg/models/ai_grading.go` to worksheet items. Adds versioned prompts, a grading log, a verdict cache, fail-open behavior on the existing `ai_grading` alert key, and routing to the teacher queue. *Depends on: W1, W3.* *Complexity: 7/10 · ~8 files.*
- [ ] **W7 — Review queue and overrides.** A per-item queue across the class, teacher verdicts, and "promote to accepted answer". Changing a key re-grades existing answers, and points are never removed without confirmation. *Depends on: W4, W6.* *Complexity: 6/10 · ~10 files.*
- [ ] **W8 — Gradebook.** A course-by-worksheet matrix, per-student drill-down, CSV export, and reading-speed history. *Depends on: W4.* *Complexity: 5/10 · ~8 files.*
- [ ] **W9 — Admin editor.** Edit items in place on the student preview, with a form per type. Covers reorder, duplicate, image swap, media picker, review flags, publish/unpublish, revision history, and a check of point totals. *Depends on: W2, W4.* *Complexity: 9/10 · ~25 files. The professor lives here, so it gets the most polish.*
- [ ] **W10 — Shared libraries.** Media resources with a bulk "fill missing URLs" view. Passages that link Glossias stories or hold imported text, with line numbering and cantillation. A character and symbol legend. *Depends on: W1.* *Complexity: 5/10 · ~10 files.*
- [ ] **W11 — Verb charts.** The chart model, a generator that builds a chart from a template and verb list, cell storage that accumulates across worksheets, and hint panels from the notes pages. *Depends on: W1, W2, W3.* *Complexity: 7/10 · ~10 files.*
- [ ] **W12 — Importer.** A command-line tool that turns the source `.docx` and PDF into draft worksheets. It crops images and drafts picture facts, drafts answers from two independent sources, and sets review flags. Drafts post to an admin import endpoint that validates them against W2. *Depends on: W1, W2. It adds its own admin import endpoint.* *Complexity: 8/10 · ~12 files.*
- [ ] **W13 — Golden-set pilot.** Import the worksheets that have keys and score the importer against them. Tune its prompts until it meets the targets in "Pilot". *Depends on: W9, W12.* *Complexity: 5/10 · mostly not code.*
- [ ] **W14 — Full import and professor review.** All 79 worksheets and 38 charts. *Depends on: W13.* Content work, not code.
- [ ] **W15 — Student pilot.** A few students, one or two weeks of worksheets, then fixes. *Depends on: W5, W7, W8, W14 for the weeks being piloted.*

W1, W2, W3 and W10 can start immediately. W12 can start once the W2 schemas exist.

## What the workbook contains

Every page of both PDFs was inventoried.

| Part | Worksheets | Pages | Items | Notes |
|---|---|---|---|---|
| Picture Workbook | 16 (1.1–6.2) | 66, 10 of them blank | about 830 | No point values. Alphabet and vowel drills in weeks 1–2, then picture-based sentence answers. |
| Main Workbook | 63 (7.1–28.1) | one per worksheet | about 980 | Every worksheet from 7.1 to 27.3 totals exactly 20 points. 28.1 is a 6-point bonus. |
| Verb-chart appendix | 38 charts | 52 | 1,941 cells to fill | Twelve qatal, twelve qotel and fourteen yiqtol charts, plus 25 notes blocks with no exercises. |

The main workbook uses a fixed weekly cycle of three worksheets. The "a" worksheet covers flashcards, the puppet story, speed-reading, grammar finds, comprehension questions, the verb chart, dialogue fills and a 5-minute story retelling. The "b" worksheet repeats most of that with one speed-read. The "c" worksheet adds the student movie, a grammar-plus-vocabulary composition and, from 11.3, an interpretation reading. Weeks 23–28 switch from stories to Jonah and add Logos Bible Software research questions. The last item on each worksheet is the next lecture.

### Coverage by item type

Every inventoried item maps to one of the eleven types. No item needed a twelfth.

| Exercise in the workbook | Approx. count | Item type | Grading |
|---|---|---|---|
| Watch, listen, learn flashcards, next lecture | 360 | `task` | completion |
| Speed-read time (min and sec) | 76 | `duration` | completion |
| Picture-based Hebrew sentence answers | 345 | `response` in a picture `group` | exact, then AI |
| Story and Jonah comprehension questions | 180 | `response` with passage | exact, then AI |
| Transliteration and English sound of a letter | 190 | `response`, or a `grid` for the 91-syllable drill | exact |
| Short Hebrew answers: letter, form, numeral | 70 | `response` | exact |
| Letter and vowel names | 40 | `response` with aliases | exact |
| English to Hebrew translation | 12 | `response` | exact, then AI |
| Find a form in the passage | 85 | `response` or `select` | exact; sets order-free |
| Find the line number, find a word by its accent | 25 | `select` on the passage | exact |
| Dialogue verb fill, two named speakers | 137 | `cloze` | exact |
| Word completion, vowel of the article, numeral frames, two-clause pairs | ~30 | `cloze` | exact, some with vowels |
| Classify a form (ms/fs/mp/fp, vocal or silent shewa, dagesh type) | 41 words | `choice`, one per marked position | exact |
| True/false, multiple choice, pick the picture, pick the description, circle every dual | 41 | `choice` | exact |
| Draw a line from letter to name | 34 pairs | `match` | exact |
| Add vowels to a letter | 22 | `cloze` with vowel palette, or `choice` | exact |
| Fill missing alef-bet letters, vowel attribute table, metre scan | 6 | `grid` | exact, pattern |
| Verb paradigm charts | 38 charts, 1,941 cells | `grid` from the chart library | exact; vowel rule open |
| 5-minute story retelling, grammar-plus-vocab sentence, sentence for a Jonah word | 77 | `response` paragraph, timer, required words | AI, teacher override |
| English interpretation and Logos essay | 17 | `response` in English | AI or teacher |
| Logos counts and verse-reference lists | 10 | `response`, number or set | exact with tolerance |
| Tracing and handwriting | 3 | `print` | completion |
| Worked examples, notes, legends | ~70 | `instruction` | none |

Roughly 1,370 items have a right answer. About 730 of them, plus every chart cell, are graded by exact match alone. About 540 sentence answers try exact match first and fall back to AI. About 95 compositions and essays go to AI with teacher review. The remaining items are checkboxes, timings and instructions.

## Decisions already made

These come from the course owner and are settled.

| Topic | Decision |
|---|---|
| Grading | Auto-grade wherever possible; teacher or AI otherwise, chosen per item. The teacher can override any verdict. |
| Vowel points | Graded on consonants only by default. The answer shown after grading includes the vowels. Items whose point is the vowels can opt in; see "Pointing modes". |
| Hebrew input | Students use their own Hebrew keyboard. There is no full on-screen keyboard. A small vowel palette appears only on items that require vowels. Laptop first; phones should work but are not promised. |
| Handwriting and tracing | Stay on paper, shown online as a printable page with a "done" checkbox. |
| Matching | Click to match. |
| Videos and audio | Linked from YouTube or elsewhere. Watching is on the honor system with a checkbox. |
| Reporting | A per-student gradebook. |
| Content entry | AI drafts every worksheet from the source files. The professor reviews and fixes drafts in the admin editor, and can build new worksheets there unaided. |
| Timeline | Within the 2026–27 academic year. |

## Where it lives

The worksheets live inside Glossias, as a second kind of course content next to stories. Courses, sections, roles, Clerk auth, the paywall and entitlements, image storage, migrations, the integration harness, alerting and the AI grading client all carry over unchanged. Worksheets attach to courses through `course_worksheets`, which works exactly like `course_stories` (`00016_course_stories.sql`). One worksheet set can then serve several sections, and the paywall covers worksheets with no new logic.

The main workbook is built around Stories 01a–16c and Jonah. Its comprehension questions, grammar finds, line-number finds and retellings all need the story text, which is not on the worksheet pages. If those stories already exist in Glossias, passages link to them directly, and story video and audio items can deep-link into the story. If they don't, the passage library holds imported text instead. Both paths are covered under "Passages" below. This is the first open question for Titus.

A standalone app would have to rebuild auth, courses, roster, storage, payments, alerting and the test harness before any worksheet work started.

## Core model

### Worksheet

A worksheet is one numbered unit, for example `7.1` or `3.2`.

| Field | Notes |
|---|---|
| `code` | `"7.1"`. Unique within every course it is linked to; the model layer enforces this, since one worksheet can be linked to several courses. Sorted by `week` then `part`. |
| `week`, `part` | Integers parsed from the code. |
| `title` | Optional, for example `"Story 01a"` or `"Jonah 3:10b–4:2"`. |
| `passage_id` | Optional default passage for the worksheet's finds and questions. |
| `expected_points` | Optional. The editor warns when item points don't add up to it. It is 20 for every main worksheet. |
| `status` | `draft` or `published`. Students see only published worksheets. |
| `settings` | JSON with course defaults: feedback timing (`instant` or `on_submit`), checks allowed per item, late policy. |
| `source_ref` | File name and page, so the reviewer can open the original. |

`available_from` and `due_at` live on `course_worksheets`, so sections can differ.

### Item

Every row on a worksheet is an item. Items are ordered and can nest one level deep inside a `group`.

| Field | Notes |
|---|---|
| `type` | Registry key, for example `response`, `cloze`, `grid`. |
| `config` | JSON validated against the type's schema; everything the student sees. |
| `answer_key` | JSON validated against the type's key schema. **Never sent to a student before that item is graded.** It has its own column so a forgotten `omit` can't leak it. |
| `points` | The workbook's "(1 pt)". Zero for instructions. |
| `grading` | `auto`, `auto_then_ai`, `ai`, `teacher`, `completion`, or `none`. Each type declares which modes it allows. |
| `review_flags` | Set by the importer and cleared in the editor, for example `keys_disagree`, `low_confidence`, `crop_check`, `media_missing_url`, `source_typo`. A worksheet can't be published while any flag remains. |
| `schema_version` | Per type, so a config shape can change without a migration. |
| `parent_id`, `position` | Grouping and order. |

### Rich text

Every prompt, label and instruction is a small JSON document, not HTML. It supports:

- English and Hebrew runs with bidi isolation.
- Bold and italic.
- `§` grammar references and verse references like `[4:2a]`.
- Footnotes, shown as a tooltip and as a numbered note. The Jonah glosses use these.
- Inline images.
- Person cues and legend symbols.
- Grey speaker tags, used by dialogue items.
- Links to media, passages and charts.
- Dotted-circle placeholders (U+25CC) for bare vowel signs.

Hebrew runs render with `dir="rtl" lang="he"` in the course's Hebrew font. Because it is data, the importer, the editor and the AI grader all read the same structure.

### Shared libraries

These are defined once per course and referenced from items, so fixing one fixes every use.

- **Media.** Videos, audio, flashcard decks and readings. Each has a name, a kind (`youtube`, `audio`, `flashcards`, `reading`, `link`, `glossias_story`) and a URL or story id. Examples: "Puppet Story 01a", "Story 01a Audio (with text)", "07a Verb Answers", "Logos Demo 11", "Chapter 07.1: 91–95". The inventory found about 15 naming patterns and roughly 600 references. The editor lists every resource with no URL so the professor can fill them in one sitting.
- **Passages.** A passage is a story or Jonah section with numbered lines. It points at a Glossias story or holds imported text. It can show or hide vowels and cantillation, and keeps the printed line numbering, including Hebrew-letter numbering. Items show the passage in a side panel, and `select` items act on it.
- **Charts.** The 38 verb charts; see the `grid` type and "Verb charts" below.
- **Legend.** The person-cue hand icons, the picture symbols, and the recurring characters (David, Adam, Rachel and Sarah), each with an image and a text label. A `group` can show the legend it uses.

## Item types

Each type lists what it covers, its config, its answer key and its grading.

### 1. `instruction`

Rich text with no answer. Covers directions, worked examples ("The first has been done for you"), notes pages, legends and section headings. Points are always zero.

### 2. `task`

One or more checkboxes for something done outside the worksheet: watch, listen, learn a deck, read the interpretation. The config holds a label and one or more media references. Many workbook lines have two boxes for one point ("Watch the video □ and listen to the audio □"); a setting decides whether all boxes are needed for the point. Grading is `completion`.

### 3. `duration`

"Speed-read Story 01a out loud: __ min __ sec." The student enters minutes and seconds or uses a built-in stopwatch. The config has the label, a passage reference and an optional `pair_key`, which links the before and after readings on "a" worksheets. Grading is `completion`. Times are kept, so students and the teacher can see reading speed change over the year.

### 4. `response`

One answer box with a prompt. Covers short Hebrew answers, sentence answers, translations, finds typed as text, transliteration, letter names, counts, compositions and English essays.

Config:

- `prompt`: rich text, optionally with an image, a person cue and a passage reference.
- `language`: `he`, `en`, `translit` or `number`. Sets direction, font and normalization.
- `size`: `word`, `phrase`, `sentence` or `paragraph`.
- `answer_shape`: `single`, or `set` for order-free multi-answers ("find the five vayyiqtol forms", a list of verse references), with `slots` for the number of inputs.
- `timer_seconds`: for "write for 5 minutes". The timer is advisory and never throws away text.
- `required_words`: lexemes a composition must use ("at least 2 of these 5"), with the count needed.

Answer key:

- `accepted`: answers that count as correct, each written in full pointed Hebrew. That form is what students see after grading.
- `aliases`: extra spellings for English and transliteration, for example aleph and alef, or tsade and tsadi.
- `tolerance`: for numbers, such as Logos counts that depend on how the search was run.
- `reference`: a model answer for AI and teacher grading.
- `rubric`: plain-language grading notes.
- `pointing`: see "Pointing modes".

Grading: `auto`, `auto_then_ai`, `ai`, `teacher` or `completion`. For sets, the key says whether credit is all-or-nothing or proportional, and how many must match ("2 of 3 pausal forms").

### 5. `cloze`

A rich-text line with blanks inside it. Covers:

- The 137 dialogue verb fills, with a grey speaker tag on the question and on the answer frame. The blank can sit at the start, middle or end, and some frames are negated.
- Word completion ("write the missing letters, with vowels").
- "Fill in the vowel of the article".
- Numeral frames ("__ שְׁנֵי").
- Two-clause picture items joined by a printed וְגַם.

Config: the text, with blanks marked by id and an optional width. Answer key: accepted answers and a pointing mode for each blank. Grading: `auto` per blank. Item points are split across blanks, or the item scores all-or-nothing as the key specifies; the workbook has three dialogue items with two blanks worth one point together. `auto_then_ai` is available for clozes whose second clause must agree with the first.

### 6. `choice`

Pick one or several options. Covers:

- True/false. The workbook's `{אֱמֶת\שֶׁקֶר}` brace becomes a two-option toggle in front of the statement.
- Multiple choice with Hebrew options א–ד.
- Choose the picture for a phrase. Options can be images.
- Choose the phrase for a picture. The image keeps any circle drawn on the relevant detail.
- Circle every word that has a dual ending. Multi-select laid out as a grid.
- Classify a marked position in a word (ms/fs/mp/fp, vocal or silent shewa, which dagesh). The word is shown with the target mark highlighted, one choice per mark.
- Pick the vowel, for any vowel exercise the professor would rather not have typed.

Config: prompt, options (text or image), single or multi, layout, and whether to shuffle. Answer key: the correct option or options. Grading: `auto`.

### 7. `match`

Two or three columns paired by clicking. The three-column version covers the sound → name → symbol chain. Config: the columns, whether each is shuffled, and an optional "also write the letter" follow-up, which becomes a `response` in the same group. Answer key: the pairs or chains. Grading: `auto`, per pair.

### 8. `grid`

A table where each cell is given, blank or disabled. Covers the alef-bet sequence fill, the vowel attribute table (a different subset of cells is given in each row), the 91-syllable transliteration drill, the metre-scan row ("3+2" per bicolon, with a pattern check), and the verb charts.

Config: column headers, row headers, the cell map, an optional per-cell input pattern, and an optional reference panel. For verb charts the config is `chart_ref`: a chart id and the rows this item covers. Answer key: accepted answers per blank cell, with a pointing mode. Grading: `auto` per cell. Points are spread across blank cells and rounded to the item total.

### 9. `select`

Select words or lines in a passage or a given text. Covers:

- "Find the line number". The student clicks the line instead of typing a number, which removes numbering mismatches.
- "Find the words marked by zaqef qaton and etnahta". The passage shows its cantillation.
- "Circle the guttural letters".
- The poetry scavenger hunt in 28.1. Each selection is tagged with a feature label, such as metaphor or refrain, shown in its own color. This replaces the suggested colored pencils.

Config: the target passage or text, the selection unit (letter, word or line), the labels on offer, and min/max selections. Answer key: correct selections per label, or a rubric when many selections can be right. Grading: `auto` where a key fixes the answer, otherwise `ai` or `teacher`.

### 10. `print`

A page or region of the original workbook to print and complete on paper, such as alphabet tracing and handwriting practice. The config holds one or more images or a PDF plus instructions. The student ticks "done". Grading is `completion`.

### 11. `group`

A container with a shared stimulus and child items. Covers:

- A picture shared by the two questions in a row.
- A scene strip shared by eight questions. The stimulus stays on screen while the student scrolls.
- A passage with its questions.
- A legend that applies to a whole page.
- The scavenger hunt's "any six of twelve" credit rule.

Config: shared rich text, image, passage, legend and layout. Scoring is `sum` (the default), `best_k` with k, or `all_or_nothing`. Children can be any other type, one level deep.

### Picture facts and person cues

Each picture carries a short text description of what matters for grading: who is shown, who holds what, which objects have arrows, whether the negation circle is present, one panel or two. The importer drafts it with a vision model and the professor checks it. It serves two purposes. It is the image's alt text for screen readers, and it is what the AI grader reads, so grading doesn't rely on the model reinterpreting the drawing each time.

Person cues are a small enum on `response`, `cloze` and `group`: 1cs, 2ms, 3fp and so on. They render as the workbook's hand icon with a text label, since the first- and second-person icons are easy to confuse. "Answer as if you are the person addressed" is a flag the grader sees as well.

### Pointing modes

Every Hebrew answer key has a `pointing` mode:

| Mode | Rule | Used for |
|---|---|---|
| `consonants` (default) | All vowels and accents are removed from both sides before comparing. | Almost everything. Matches the course decision and the workbook's "no vowels" instructions. |
| `key_marks` | Consonants must match. Every mark written in the key must also appear on the same letter of the answer. Extra marks are ignored. | The few items that grade one vowel: the preposition vowel showing definiteness, the vav of "and" in weeks 2–3, word completion "with vowels". The key is written with only the marks that matter. |
| `exact` | Consonants and all vowels must match after normalization. | Verb charts and vowel drills, if the professor wants vowels graded there (open question 1). |

The vowel palette appears only on `key_marks` and `exact` items.

### Adding a new type

A type's registry entry has four parts:

1. A JSON Schema for `config` and `answer_key`, shared by backend and frontend.
2. A student renderer.
3. An editor form.
4. An auto-grader, or none if the type only supports AI, teacher or completion grading.

No migration is needed. Until a dedicated type exists, any unforeseen exercise ships as a `response` graded by the teacher or AI, or as a `print`.

## Verb charts

The 38 charts are library objects, not worksheet items, because each one is filled across three worksheets. A worksheet line like "Fill in the qatal/qotel verb charts & listen to '07a Verb Answers': מָצָא שָׁמַע קָרַב (2 pts)" becomes a `grid` item. That item covers the chart rows for those verbs and links the answer audio. A student's cells are stored per chart, so rows filled on 7.1 are still there on 7.2.

Chart definition:

- A stable key in the form the worksheets cite, for example `07-paal-qatal`, unique per course. The worksheets write "(07)" with a leading zero; the charts print "(7)".
- A conjugation: `qatal`, `qotel` or `yiqtol`. Each has its own columns:
  - qatal: אני, אתה, את, הוא, היא, אנחנו, אתם, אתן, הם|הנה
  - yiqtol: the same, except אתן|הנה are merged and הם stands alone
  - qotel: ms, fs, mp, fp, each labelled with the pronouns it serves
- Rows: lexeme, English gloss, root, and state (`fill`, `given`, or `not_applicable`). Fill rows have one given cell. It moves down a diagonal in qatal and yiqtol and cycles ms→fs→mp→fp in qotel.
- Reference panels shown beside the grid: the vowel template with dotted placeholders, the model paradigm, and the yiqtol infinitive/imperative band. Combined two-class charts (pages 106–108) have two template blocks.
- Hints: the notes pages split into panels keyed to asterisked rows, plus links across charts ("use last week's 3rd yod chart for the second half"). For qotel rows, the root decides which template row applies, so the hint can show the right pattern.

The editor can generate a chart from a conjugation, a template and a verb list. Answer cells are drafted by the importer, checked against the template's vowel pattern, and reviewed like any other key.

## Grading

### Hebrew normalization

The normalizer is one Go function and a TypeScript port, both tested against the same fixture file.

1. Apply Unicode NFC. This also puts combining marks in a fixed order, so dagesh-then-vowel and vowel-then-dagesh compare equal. Fold presentation forms (U+FB1D–U+FB4F) to base letters plus marks.
2. Remove cantillation (U+0591–U+05AF), meteg (U+05BD) and the stress marks the charts print, such as oleh.
3. Treat qamets qatan (U+05C7) as qamets, and holem haser for vav (U+05BA) as holem.
4. In `consonants` mode, also remove all vowel points and the dagesh, shin and sin dots: U+05B0–U+05BC, U+05BF, U+05C1, U+05C2, U+05C4, U+05C5.
5. Treat maqaf (U+05BE) and hyphens as a space.
6. Remove punctuation: sof pasuq, geresh, gershayim, quotes, and ? . , ! and the like.
7. Collapse whitespace and trim.
8. Keep final letters (ך ם ן ף ץ) distinct by default. A course setting can accept a final-form slip with a note, since that is a week-1 teaching point.

English and transliteration answers are lower-cased and trimmed, punctuation is removed, and aliases are applied. Transliteration accepts the alternates that dagesh creates (b/v, p/f, k/kh).

### Pipeline

1. **Exact match.** Normalize per the item's pointing mode and compare with each accepted answer. A match is correct.
2. **Verdict cache.** If the same normalized answer to the same item already has a verdict, reuse it. Many students give identical answers, so this removes most repeat AI calls.
3. **AI judgement** for `auto_then_ai` and `ai` items. The model receives the prompt, picture facts, person cue, passage lines, accepted answers, reference answer, rubric and the student's answer. It returns `correct`, `partially_correct` or `incorrect`, a confidence, and one sentence of feedback. It exists mainly for word-order and wording variation, which the professor's keys show he accepts.
4. **Teacher queue.** Everything the AI marks partial or low-confidence goes here. So does every `teacher` item and every answer a student disputes. The queue groups answers by item, so the professor grades one question across the whole class at once.
5. **Override and learning.** A teacher verdict always wins and is stored next to the automatic ones. Accepting an answer can add it to `accepted`, which re-grades everyone who gave it.

The AI tier reuses the Produce grading client in `src/pkg/models/ai_grading.go`. That means the same SDK client and model setting, versioned prompts in a table like `produce_grading_prompts`, and a log like `produce_grading_log` with token counts. It is fail-open on the `ai_grading` alert key. During an outage answers wait as "pending" for the teacher rather than failing the student.

### Points

Item points come from the workbook. `completion` items earn full points when ticked. `cloze`, `grid`, `match` and set answers earn points in proportion or all-or-nothing, as the key specifies. `group` applies its scoring rule. The worksheet score is the sum. Feedback timing and checks per item are worksheet settings with course defaults. With instant feedback and unlimited checks, students could guess their way through `choice` items. So the default allows one check per `choice` item and three per typed item.

## Student experience

- **Course page.** Worksheets listed by week, each showing its status (not started, in progress, submitted, graded) and score.
- **Worksheet page.** Items in workbook order. Answers autosave as the student types, so closing the laptop loses nothing.
- **Hebrew inputs.** Right-to-left, `lang="he"`, spellcheck off, and a "consonants only" or "include vowels" hint that matches the item's pointing mode.
- **Passage panel.** Opens beside the questions on desktop and as a sheet on phones, with line numbers and an option to show or hide vowels.
- **Media.** Task items open the video or audio in a new tab and remember the checkbox.
- **Feedback.** After grading, each item shows whether it was right, the pointed answer, and any AI or teacher comment.
- **Progress.** A reading-speed chart and running totals.
- **Phone.** A single column. Grids and charts scroll sideways inside their own box; the page itself never does.

## Teacher experience

- **Gradebook.** Students down the side, worksheets across the top, points in each cell and totals at the end. Clicking a cell shows that student's answers. Exports to CSV.
- **Review queue.** Pending answers grouped by item, each with an accept, reject or partial verdict, optional feedback, and "add as accepted answer".
- **Editor.** The student page shown with an edit control on every item. Covers:
  - Add, delete, reorder and duplicate items.
  - Change an item's type when the config carries over.
  - Edit accepted answers and the pointing mode.
  - Replace an image or edit its picture facts.
  - Link media, passages and charts.
  - Clear review flags, and publish or unpublish.
  - Undo any save through revision history.
  - A warning when points don't add up to `expected_points`.
- **Answer changes after students submit.** Adding an accepted answer re-grades automatically. Removing one never takes points away without the teacher confirming.

## Importer

The importer is a command-line tool in `scripts/worksheet_import/` that Titus runs. It is not part of the app. It posts drafts to an admin endpoint that validates them against the registry schemas, so the backend never parses Word or PDF files.

1. **Inputs.** The source `.docx` files supply the exact Hebrew with vowels and the embedded images. The matching PDF supplies layout and crops.
2. **Split.** Worksheet boundaries come from the headings: the boxed `1.1` in the Picture Workbook and `Worksheet 7.1 (Story 01a)` in the main workbook. Charts and notes pages come from the appendix titles.
3. **Draft items.** A model reads each worksheet's text and page images and returns items in the registry schema. Output that fails validation is retried once, then becomes an `instruction` flagged `low_confidence`.
4. **Images.** Each picture item uses the PDF page cropped to the item's region at high resolution. This keeps Word's layered pictures, hand icons, arrows and circles exactly as printed. Picture facts are drafted from the crop.
5. **Answer keys, from two independent sources:**
   - the professor's key, typed or handwritten, transcribed where one exists;
   - the model solving the item itself, using the passage and picture facts.
   Items where both agree are marked as agreeing. Disagreements and items with only one source get `keys_disagree`. Chart cells are also checked against the chart's vowel template.
6. **Media and passages.** Every named resource becomes a library entry, with its URL left blank until filled. Passage references link to Glossias stories where they exist.
7. **Source typos.** Known slips are corrected and flagged `source_typo` for the professor to confirm. The inventory found about 30, listed in the appendix below.

## Pilot

The golden set is every worksheet the professor has a key for. Five are already here: 1.1, 2.1, 3.1, 5.1 and 6.1 (handwritten). The importer runs on these first, and the following are measured:

| Measure | Target before the full import |
|---|---|
| Items with the right type and structure, needing no structural edit | 95% |
| Auto-gradable items where the model's answer matches the professor's key | 90% |
| Professor review time per worksheet | 30 minutes or less |

If agreement falls short, the importer's prompts get tuned and the pilot runs again. If review time stays above 30 minutes, plan content for the slower pace in the original estimate.

## Data model

New tables, as goose migrations after `00019`. Names follow the existing schema.

```sql
CREATE TABLE media_resources (
    media_id    SERIAL PRIMARY KEY,
    course_id   INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    name        TEXT NOT NULL,                -- "Puppet Story 01a"
    kind        TEXT NOT NULL,
    url         TEXT,
    story_id    INTEGER REFERENCES stories (story_id) ON DELETE SET NULL,
    UNIQUE (course_id, name)
);

CREATE TABLE passages (
    passage_id  SERIAL PRIMARY KEY,
    course_id   INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    name        TEXT NOT NULL,                -- "Story 01a", "Jonah 1:1–3"
    story_id    INTEGER REFERENCES stories (story_id) ON DELETE SET NULL,
    lines       JSONB,                        -- used when story_id is null: [{n, label, text}]
    UNIQUE (course_id, name)
);

CREATE TABLE worksheets (
    worksheet_id      SERIAL PRIMARY KEY,
    code              TEXT NOT NULL,           -- "7.1"
    week              INTEGER NOT NULL,
    part              INTEGER NOT NULL,
    title             TEXT,
    passage_id        INTEGER REFERENCES passages (passage_id) ON DELETE SET NULL,
    expected_points   NUMERIC,
    status            TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    settings          JSONB NOT NULL DEFAULT '{}',
    source_ref        TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE course_worksheets (
    course_id       INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    worksheet_id    INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    available_from  TIMESTAMPTZ,
    due_at          TIMESTAMPTZ,
    PRIMARY KEY (course_id, worksheet_id)
);

CREATE TABLE worksheet_items (
    item_id         SERIAL PRIMARY KEY,
    worksheet_id    INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    parent_id       INTEGER REFERENCES worksheet_items (item_id) ON DELETE CASCADE,
    position        INTEGER NOT NULL,
    type            TEXT NOT NULL,
    schema_version  INTEGER NOT NULL DEFAULT 1,
    config          JSONB NOT NULL,
    answer_key      JSONB,
    points          NUMERIC NOT NULL DEFAULT 0,
    grading         TEXT NOT NULL,
    review_flags    TEXT[] NOT NULL DEFAULT '{}'
);

CREATE TABLE worksheet_revisions (            -- snapshot on every editor save
    revision_id     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    worksheet_id    INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    snapshot        JSONB NOT NULL,
    saved_by        TEXT REFERENCES users (user_id) ON DELETE SET NULL,
    saved_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE verb_charts (
    chart_id    SERIAL PRIMARY KEY,
    course_id   INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    chart_key   TEXT NOT NULL,                -- "07-paal-qatal"
    definition  JSONB NOT NULL,               -- columns, rows, given cells, panels, hints
    answer_key  JSONB NOT NULL,
    UNIQUE (course_id, chart_key)
);

CREATE TABLE worksheet_responses (            -- latest answer per part
    user_id          TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    item_id          INTEGER NOT NULL REFERENCES worksheet_items (item_id) ON DELETE CASCADE,
    part_key         TEXT NOT NULL DEFAULT '',  -- blank id, cell id, set slot; '' for single
    value            JSONB NOT NULL,
    auto_verdict     TEXT,
    ai_verdict       TEXT,
    ai_confidence    REAL,
    ai_feedback      TEXT,
    teacher_verdict  TEXT,
    teacher_feedback TEXT,
    points_awarded   NUMERIC,
    checks_used      INTEGER NOT NULL DEFAULT 0,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    graded_at        TIMESTAMPTZ,
    PRIMARY KEY (user_id, item_id, part_key)
);

CREATE TABLE worksheet_response_history (     -- append-only, like the other answer logs
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     TEXT NOT NULL,
    item_id     INTEGER NOT NULL,
    part_key    TEXT NOT NULL,
    value       JSONB NOT NULL,
    event       TEXT NOT NULL,                -- save, check, submit, ai_grade, teacher_grade
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE chart_cell_responses (           -- shared across the worksheets that cover a chart
    user_id     TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    chart_id    INTEGER NOT NULL REFERENCES verb_charts (chart_id) ON DELETE CASCADE,
    row_key     TEXT NOT NULL,
    col_key     TEXT NOT NULL,
    value       TEXT NOT NULL,
    verdict     TEXT,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, chart_id, row_key, col_key)
);

CREATE TABLE worksheet_submissions (
    user_id       TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    worksheet_id  INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    status        TEXT NOT NULL CHECK (status IN ('in_progress', 'submitted', 'graded')),
    submitted_at  TIMESTAMPTZ,
    PRIMARY KEY (user_id, worksheet_id)
);

CREATE TABLE worksheet_ai_verdicts (          -- cache keyed by normalized answer
    item_id           INTEGER NOT NULL REFERENCES worksheet_items (item_id) ON DELETE CASCADE,
    part_key          TEXT NOT NULL,
    normalized_answer TEXT NOT NULL,
    verdict           TEXT NOT NULL,
    confidence        REAL,
    feedback          TEXT,
    prompt_version    INTEGER,
    PRIMARY KEY (item_id, part_key, normalized_answer)
);

-- Plus worksheet_grading_prompts and worksheet_grading_log, mirroring the Produce tables.
```

Scores are computed live from responses, as the story score page does. If the gradebook query exceeds its budget, a per-submission score cache can be added later.

## Open questions

### For the professor

1. **Vowels in verb charts.** Do students write full vowel points in the chart cells, or consonants only like everything else? The charts' templates suggest vowels are the point. This decides whether 1,941 cells use `exact` or `consonants` grading, and whether chart pages need the vowel palette.
2. **Vowel drills in weeks 1–3.** "Add a different long vowel to each aleph" and similar exercises: type them with the palette, turn them into pick-the-vowel questions, or keep them on paper?
3. **Feedback timing.** Should students see right or wrong as they answer each item, or only after submitting the worksheet? How many tries per item?
4. **Final-form slips.** In early weeks, should writing מ for ם count as wrong, or right with a note?
5. **Logos counts.** Accept a range, or one exact number per question?
6. **28.1 scavenger hunt.** Which twelve features count toward "at least six"? Does a feature count on any one valid example?
7. **Two-box items.** For "watch the video □ and listen to the audio □ (1 pt)", are both boxes needed for the point?

### For Titus

1. **Stories.** Are Stories 01a–16c and the Jonah passages already Glossias stories? If yes, passages and story media link straight to them. If no, the importer needs the story texts with their printed line numbers.
2. **Media URLs.** Is there a master list or YouTube playlist for the lectures, puppet stories, student movies, Verb Answers audio and Logos demos?
3. **Course setup.** Do the worksheets belong to the same Glossias course as the stories, or to a separate one?

### Answer keys that would help most

The five handwritten keys cover picture weeks 1–6. Keys for these would cover every other kind of item:

| Key | Why |
|---|---|
| Charts (7) Pa'al Qatal, (7) Pa'al Qotel, (11) Pa'al Yiqtol | Settles the vowel question and tests chart drafting on all three chart shapes. |
| Worksheets 7.1, 7.2, 7.3 | One full a/b/c cycle: comprehension, dialogue fills, finds, line numbers. |
| Worksheet 19.1 | Hif'il dialogue fills, where the vowel patterns are hardest. |
| Worksheet 26.3 | Jonah with a Logos research essay. |
| Worksheet 28.1 | The scavenger hunt. |
| Worksheets 4.3 and 5.3 | Negation symbols, and choose-the-picture items. |

## Appendix: source typos found during the inventory

The importer corrects these and flags each one for the professor to confirm. Page numbers refer to the 2022 Workbook PDF.

- p4, 7.2: "01 Pictures" for the 01b picture set.
- p5, 7.3: flashcard deck "Chapter 7.3" without the leading zero used elsewhere.
- p8, 8.3: "Watch Lecture 9.1…" is missing its opening quote.
- p10, 9.2: flashcard range "126–120" should be 126–130.
- p14, 10.3: "(10.3)" lacks the § sign.
- p15, 11.1: "11c Verb Answers" should be 11a.
- p16, 11.2: Puppet Story 05b is worth 1 pt where the pattern is 3. The sheet still totals 20; confirm this is intended.
- p20, 12.3: "Story 06c Student Movie" and "06 Student Movie" on the same page.
- p24, 14.1: stray quote in 'Puppet Story 08a" video'.
- p25, 14.2: §14.1 is cited for the adverbial infinitive, which is lecture 14.2.
- p26, 14.3: 'Listen "08 Student Movie' should say "Watch" and has a missing quote.
- p36, 18.1: deck "156–260" should be 256–260.
- p37, 18.2: "Story 11b Audio" appears on the 12b worksheet.
- p40, 19.2: "§12.2" is probably §19.2.
- p50, 22.3: composition cites "Chapter 21.3"; probably 22.3.
- p54, 24.1: Lecture 24.1 is titled "The Nif'al Binyan" in the Hitpa'el week.
- p57, 25.1: "Jonah 1:14–2:1 Student Movie" versus "1:14b" elsewhere. Footnotes are numbered 3–4 instead of 1–2.
- p58, 25.2: footnote says the plural of דָּג is דָּג; should be דָּגִים.
- p64, 27.3: deck "331–335" repeats 23.1's range.
- p65, 28.1: "Elipsis" should be "Ellipsis".
- x.3 story worksheets: the "NN Student Movie" line is printed twice on each.
- Appendix: "sacrifice" for "sacrificed" (p72), "repayed" (p86), "onself" (pp. 114–116), "will find" for the Nif'al "will be found" (p112), "a a vowel letter" (p93).
- Inconsistent "Jonah" versus "Jon" in media names on Jonah worksheets.
