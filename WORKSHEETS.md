# Worksheets — Digital Workbook Spec (Hebrew first, then Greek)

Draft, December 2026. This turns the 2022 Hebrew workbook into graded online worksheets that go beyond the paper version, with audio and video beside the pictures. The same engine serves the Greek course, which will be built entirely in the editor. The Hebrew workbook has three parts: the Picture Workbook (weeks 1–6), the main Workbook (weeks 7–28), and the verb-chart appendix.

The design rests on one idea. **A worksheet is an ordered list of typed items, and each item is data, not code.** Every exercise in the workbook is one of eleven general item types with different settings. A worksheet that doesn't fit still ships the same day through two fallbacks. One is a free answer graded by the teacher or AI. The other is a printable page. A twelfth type can be added later as one renderer, one editor form and one grader in a registry. No database change is needed. Language-specific behavior (direction, font, vowel and accent handling, chart shapes) lives in a small language pack, so Greek reuses every type.

**The editor is the most important part.** The Greek course will be built entirely in it, and the Hebrew professor will maintain every worksheet in it after the first import. See "Editor".

Worksheets are **their own module inside Glossias**. They share users, courses, sections, roles and storage, and connect to stories only where that helps. See "Module boundaries".

The per-page inventory behind this spec is in `docs/worksheets/inventory/`. Read its README first: the five files number their new type codes independently, so codes clash between files. Match codes by name, not number.

## Open questions

Each question has a default, and work proceeds on the default until someone answers. Everything else is settled; see "Decisions".

### For the Greek professor, after the samples arrive

1. **Graded marks.** Graded marks are set per worksheet, with a per-item override. Which marks should this professor's worksheets grade by default? Titus believes accents and breathings; the previous professor graded accents only. *Default: accents and breathings.*
2. **Paradigm shapes.** Which tables appear: verb conjugations, noun and adjective declensions, principal parts? *Default: taken from the samples.*

## Decisions

Settled by the course owner and the professors.

| Topic | Decision |
|---|---|
| Module | Worksheets are a separate module in Glossias with their own courses, pages and tables. They share users, courses, sections, roles, the paywall, storage and AI grading. Greek worksheets don't use stories at first. |
| Paywall | Shared. A worksheet is open to a student exactly when its course would be: the paywall is off, the course is a trial, or the student holds an active entitlement for the course or their section. Otherwise an enrolled student gets the same "payment required" response and checkout as stories. |
| Editor | The editor comes first and gets the most effort. The Greek professor builds everything in it; both professors will do watched editing sessions. |
| Grading | Auto-grade wherever possible; teacher or AI otherwise, chosen per item. The teacher can override any verdict. |
| Hebrew vowels | Students at this level never type vowels. Every Hebrew answer, verb charts included, is graded on consonants and shown with vowels after grading. Exercises whose whole point is a vowel become pick-the-form `choice` items. |
| Graded marks | Set per worksheet, overridable per item, by category. Hebrew categories are vowels, dagesh and shin/sin dots. Greek categories are accents, breathings, iota subscript and diaeresis. The Hebrew course grades none. See "Graded marks". |
| Final letters | Writing מ for ם is wrong, and the feedback names the slip. |
| Numeric answers | The teacher enters an acceptable range. A range of one number means only that number is accepted. |
| Feedback timing | A per-worksheet toggle: check each item as you go, or see results after submitting the worksheet. |
| Two-box items | "Watch the video □ and listen to the audio □ (1 pt)" needs both boxes for the point. |
| Answer keys | Not secret. Students get the paper keys today and self-check on trust. The app still withholds an item's key until the student has checked or submitted it, so a recorded score reflects a real attempt. |
| Story text | Students have the story or Jonah text in front of them while working. A passage appears on screen where an item needs it, mainly for finding grammatical features by selecting words. A worksheet may also link its Glossias story. |
| Stories | Stories 01–16 are on Populi and YouTube and can be brought into Glossias. Jonah is a printed comic that students buy. |
| Hebrew input | Students use their own Hebrew keyboard. No on-screen keyboard. Laptop first; phones should work but are not promised. |
| Professor input | Both professors type with Hebrew or Greek keyboards and can paste. The editor needs no mark palette. |
| Beyond paper | The online version adds audio and video beside the pictures. See "Beyond paper". |
| Handwriting and tracing | Stay on paper, shown online as a printable page with a "done" checkbox. |
| Matching | Click to match. |
| Media | There is no master list of video and audio links. The professor uploads files or pastes links himself, so adding media must be quick. Watching stays on the honor system. |
| Source files | Current `.docx` files, blank and key, exist or can be produced for every worksheet. They replace the 2022 PDFs, which are a revision behind in places. |
| Keys | Typed keys with answers in red exist for 7.1–28.1 and every chart set. The weeks 1–6 keys are handwritten, and the professor types them into the editor rather than having AI transcribe them. |
| New terms | A new term's course gets a copy of the worksheets. A worksheet belongs to one course, and that course's sections all see it. |
| Reporting | A per-student gradebook, exported to CSV for Populi. |
| Timeline | Within the 2026–27 academic year. |

## Task breakdown

These tasks can run in parallel where dependencies allow, in the same style as `SUMMER_2026.md`. "Depends on" means the listed task must be merged first. Complexity is 1–10 on how hard it is to get right, not on how much code it is. File counts include new and modified files, excluding SQLC output and lockfiles.

- [x] **W1 — Schema, SQLC and models.** All tables in "Data model", queries, `sqlc generate`, model functions in the worksheet package, and seed data for the integration harness (`src/pkg/testdb/seed`). *Depends on: nothing.* *Complexity: 6/10 · ~16 files.*
- [x] **W2 — Item type registry.** JSON Schemas for the eleven types' `config` and `answer_key`, plus the rich-text document format. They live in one shared directory and are validated in Go and TypeScript, with generated TS types. Fixtures for every type come from real workbook items. *Depends on: nothing.* *Complexity: 6/10 · ~28 files, mostly small schemas.*
- [x] **W3 — Normalizers and auto-graders.** Pure functions with no I/O: Hebrew and Greek normalization, graded-mark categories, final-form detection, set matching, numeric ranges, pattern validation, and per-type auto-graders. A Go version and a TS port are tested against one shared fixture file. *Depends on: nothing.* *Complexity: 6/10 · ~8 files. Small, but every grade flows through it.*
- [x] **W4 — Student API.** List a course's worksheets, fetch one with keys withheld, autosave a response, check an item, submit a worksheet, and read results. Covers course and section access, the shared paywall check, query budgets, and integration-baseline entries. *Depends on: W1, W2, W3.* *Complexity: 7/10 · ~12 files.*
- [x] **W5 — Student UI.** A renderer for each type, a rich-text renderer with bidi isolation, inputs that follow the language's direction, embedded audio and video players, a sticky shared stimulus, the passage view that `select` items act on, autosave, both feedback modes, a story link panel, and a phone layout. *Depends on: W2, W4.* *Complexity: 8/10 · ~24 files.*
- [x] **W6 — AI grading tier.** Generalize `src/pkg/models/ai_grading.go` to worksheet items. Adds versioned prompts, a grading log, a verdict cache, fail-open behavior on the existing `ai_grading` alert key, and routing to the teacher queue. *Depends on: W1, W3.* *Complexity: 7/10 · ~8 files.*
- [x] **W7 — Review queue and overrides.** A per-item queue across the class, teacher verdicts, and "promote to accepted answer". Changing a key re-grades existing answers, and points are never removed without confirmation. *Depends on: W4, W6.* *Complexity: 6/10 · ~10 files.* API: `GET /api/admin/worksheets/{id}/review`, `POST /api/admin/worksheets/items/{id}/review` (409 `confirm point loss`). Page: `/admin/worksheets/{id}/review`, linked from the worksheet list and the editor (with the number of students waiting).
- [x] **W8 — Gradebook.** A course-by-worksheet matrix read from the score table, per-student drill-down, CSV export for Populi, and reading-speed history. *Depends on: W4.* *Complexity: 5/10 · ~8 files.*
- [x] **W9 — Editor core.** The three-pane editor: outline, live canvas built from the student renderers, and inspector, plus the worksheet settings panel. Covers autosave, conflict detection, revision history with restore, soft delete, the publish checklist, and keyboard shortcuts. *Depends on: W2, W4, and the W5 renderers.* *Complexity: 9/10 · ~20 files.*
- [x] **W9a — Rich-text editing.** A TipTap (ProseMirror) editor that reads and writes the rich-text JSON. Covers language runs with bidi isolation, footnotes, speaker tags, person cues, media embeds, paste cleanup from Word, Logos and Accordance, and mixed-script warnings. *Depends on: W2.* *Complexity: 8/10 · ~12 files. Mixed right-to-left and left-to-right editing is the hardest UI in the project.*
- [x] **W9b — Item forms and answer tools.** An inspector form for each of the eleven types. Covers the accepted-answer list with its "graded as" preview, "try an answer" against the real grader, "suggest answers" from the AI, and saved item templates. *Depends on: W3, W6, W9.* *Complexity: 8/10 · ~18 files.*
- [x] **W9c — Quick entry, templates and copying.** Paste lines of text to create items, using the quick-entry syntax. Worksheet templates with variables cover the weekly a/b/c sheets. Copy a worksheet, or a course's whole set into a new term's course. *Depends on: W9.* *Complexity: 6/10 · ~8 files.*
- [x] **W9d — Media tools.** Drag-and-drop upload onto any item or the library, trimming clips to start and end times, recording audio in the browser, and picture overlays (circle, arrow, negation sign, person cue). *Depends on: W9, W10.* *Complexity: 6/10 · ~10 files.*
- [x] **W10 — Shared libraries.** Media the professor uploads or links, with drag-and-drop bulk upload and a "missing media" view. Passages, pasted in or linked from a Glossias story, split into numbered lines and words. Optional links to Glossias stories. A character and symbol legend. *Depends on: W1.* *Complexity: 5/10 · ~10 files.*
- [x] **W11 — Paradigm charts.** The chart model for Hebrew verb charts and, later, Greek paradigms. Covers the chart builder, a generator that builds a chart from a template and verb list, cell storage that accumulates across worksheets, and hint panels from the notes pages. *Depends on: W1, W2, W3.* *Complexity: 7/10 · ~10 files.*
- [x] **W12 — Importer (Hebrew only, lower priority).** A command-line tool that turns the current `.docx` files into draft worksheets. It reads typed keys from their red text, crops images and drafts picture facts, and flags weeks 1–6 items as needing a key. Drafts post to an admin import endpoint that validates them against W2. *Depends on: W1, W2. It adds its own admin import endpoint.* *Complexity: 7/10 · ~12 files.*
- [ ] **W13 — Golden-set pilot.** Import the worksheets with typed keys and score the importer against them. Tune it until it meets the targets in "Pilot". *Depends on: W9, W12.* *Complexity: 4/10 · mostly not code.*
- [ ] **W14 — Full import and professor review.** All 79 worksheets and 38 charts, and the professor types the weeks 1–6 keys. *Depends on: W13.* Content work, not code.
- [ ] **W15 — Student pilot.** A few students, one or two weeks of worksheets, then fixes. *Depends on: W5, W7, W8, W14 for the weeks being piloted.*
- [ ] **W16 — Greek language pack.** Greek normalizer and mark categories, font, paradigm shapes from the Greek samples, and a Greek fixture set. *Depends on: W3, W11, and the Greek samples.* *Complexity: 4/10 · ~8 files.*
- [ ] **W17 — Professor editing sessions.** Each professor builds one real worksheet from scratch while Titus watches. Every hesitation and workaround goes on a list, and that list sets W9 polish priorities. Repeat after fixes. Both professors have agreed. *Depends on: W9, W9a, W9b.* Not code; the single best test of the editor.

W1, W2, W3 and W10 can start immediately. The editor (W9–W9d) is the critical path: start W9a as soon as W2 exists, and run W17 as soon as the editor can build one worksheet. The importer only saves the Hebrew professor retyping existing content. Greek never uses it, so it can wait until the editor is solid, and the quick-entry paste in W9c covers much of the same ground.

## Module boundaries

Worksheets are a module, not a feature of stories.

| Area | Worksheet module | Shared with Glossias |
|---|---|---|
| Backend | `src/pkg/worksheets` (models), `src/apis/worksheets` (student handlers), `src/admin/worksheets` (admin handlers) | the router, auth middleware, the paywall check in `src/pkg/models/entitlements.go`, logging, query budgets, the AI grading client, alerting |
| Routes | `/api/worksheets/*`, `/api/admin/worksheets/*` | the existing auth and role checks |
| Database | every table starts with `worksheet_` | `users`, `courses`, `course_sections`, course rosters and admins, `stories` (optional links only) |
| Frontend | `routes/worksheets.*`, `routes/admin.worksheets.*`, `components/worksheets/` | layout, Clerk, UI primitives, language fonts |
| Storage | worksheet media paths in the existing buckets | the Supabase buckets and signed-URL helpers |

A course can hold stories, worksheets or both. The student's course page shows a Stories tab, a Worksheets tab, or both, depending on what the course has. Worksheets belong to one course, and students in that course's sections see them. This uses Glossias's existing `course_sections`.

The paywall is shared, not copied. A worksheet access check calls the same course-access lookup and lock rule that `CheckStoryContentAccess` uses, passing the worksheet's course and the student's section. The result is the same 402 "payment required" response and the same checkout. Course admins always get in.

The only connections to stories are optional:

- A worksheet can link a Glossias story. The student then gets a button that opens it with its audio.
- A passage can take its text from a Glossias story instead of pasted text.
- A media entry can point at a Glossias story instead of a URL.
- The AI grader can read a linked story's text as context for comprehension answers.

The Greek course uses none of these at first. Nothing in the module requires them.

## What the workbook contains

Every page of both 2022 PDFs was inventoried. The current Word files differ in places; the counts below will shift slightly.

| Part | Worksheets | Pages | Items | Notes |
|---|---|---|---|---|
| Picture Workbook | 16 (1.1–6.2) | 66, 10 of them blank | about 830 | No point values. Alphabet and vowel drills in weeks 1–2, then picture-based sentence answers. |
| Main Workbook | 63 (7.1–28.1) | one per worksheet | about 980 | Every worksheet from 7.1 to 27.3 totals exactly 20 points. 28.1 is a 6-point bonus. |
| Verb-chart appendix | 38 charts | 52 | 1,941 cells to fill | Twelve qatal, twelve qotel and fourteen yiqtol charts, plus 25 notes blocks with no exercises. |

The main workbook uses a fixed weekly cycle of three worksheets. The "a" worksheet covers flashcards, the puppet story, speed-reading, grammar finds, comprehension questions, the verb chart, dialogue fills and a 5-minute story retelling. The "b" worksheet repeats most of that with one speed-read. The "c" worksheet adds the student movie, a grammar-plus-vocabulary composition and, from 11.3, an interpretation reading. Weeks 23–28 switch from stories to Jonah and add Logos Bible Software research questions. The last item on each worksheet is the next lecture.

### Coverage by item type

Every inventoried item maps to one of the eleven types.

| Exercise in the workbook | Approx. count | Item type | Grading |
|---|---|---|---|
| Watch, listen, learn flashcards, next lecture | 360 | `task` | completion |
| Speed-read time (min and sec) | 76 | `duration` | completion |
| Picture-based Hebrew sentence answers | 345 | `response` in a picture `group` | exact, then AI |
| Story and Jonah comprehension questions | 180 | `response` | exact, then AI |
| Transliteration and English sound of a letter | 190 | `response`, or a `grid` for the 91-syllable drill | exact |
| Short Hebrew answers: letter, form, numeral | 70 | `response` | exact |
| Letter and vowel names | 40 | `response` with aliases | exact |
| English to Hebrew translation | 12 | `response` | exact, then AI |
| Find a grammatical form in the text, find a word by its accent | 85 | `select` on the passage, or `response` if the professor prefers typing | exact; sets order-free |
| Find the line number | 21 | `select` on the passage's lines | exact |
| Dialogue verb fill, two named speakers | 137 | `cloze` | exact |
| Word completion, numeral frames, two-clause pairs | ~30 | `cloze` | exact |
| Classify a form (ms/fs/mp/fp, vocal or silent shewa, dagesh type) | 41 words | `choice`, one per marked position | exact |
| True/false, multiple choice, pick the picture, pick the description, circle every dual, circle the gutturals | 42 | `choice` | exact |
| Draw a line from letter to name | 34 pairs | `match` | exact |
| Add vowels, mark the vowel that shows definiteness | ~30 | `choice` (pick the pointed form) | exact |
| Fill missing alef-bet letters, vowel attribute table, metre scan | 6 | `grid` | exact, pattern |
| Verb paradigm charts | 38 charts, 1,941 cells | `grid` from the chart library | exact, consonants |
| Poetry features in 28.1 | 9 | `select` with one label per feature on the poem's 14 lines, any 7 of 9 for full credit | exact on lines, teacher for borderline |
| 5-minute story retelling, grammar-plus-vocab sentence, sentence for a Jonah word | 77 | `response` paragraph, timer, required words | AI, teacher override |
| English interpretation and Logos essay | 17 | `response` in English | AI or teacher |
| Logos counts and verse-reference lists | 10 | `response`, number range or set | exact |
| Tracing and handwriting | 3 | `print` | completion |
| Worked examples, notes, legends | ~70 | `instruction` | none |

Roughly 1,370 items have a right answer. About 750 of them, plus every chart cell, are graded by exact match alone. About 540 sentence answers try exact match first and fall back to AI. About 95 compositions and essays go to AI with teacher review. The remaining items are checkboxes, timings and instructions.

## Beyond paper

Every place the paper workbook shows a picture can also hold audio or video, and media can sit in prompts, options and shared stimuli.

- **Embedded media.** Videos play in the page instead of opening a new tab: YouTube and Populi links, or uploaded clips. A video can be trimmed to a start and end time, so a question can show only the scene it asks about. When the player reports that a video finished, its `task` checkbox ticks itself. The student can still tick it by hand, keeping the honor system.
- **Audio anywhere.** Rich text can carry an audio clip: a word's pronunciation, a dialogue read aloud, the "Verb Answers" recording. A linked Glossias story brings its per-line audio.
- **Listening items.** The existing types cover listening exercises with no new code. A `response` with an audio prompt is a dictation or a listening question. A `choice` with audio options or an audio prompt is "pick the picture you hear". A `cloze` can play the dialogue before the student fills the verb.
- **Pictures that move.** A picture prompt can be a short looping clip, which makes actions and directions clearer than arrows on paper.
- **Later, if wanted.** Recording a student reading aloud for the speed-read items needs microphone capture and storage. It fits the `duration` type but is not in this plan.

## Languages

Each worksheet has one target language. The language pack supplies everything language-specific, and item types never branch on language.

| Part of the pack | Hebrew | Greek |
|---|---|---|
| Direction and font | right to left; the existing Hebrew font | left to right; the existing Greek font (`frontend/app/lib/languageFonts.ts`) |
| Normalizer | see "Normalization" | see "Normalization" |
| Gradable mark categories | vowels, dagesh, shin/sin dots | accents, breathings, iota subscript, diaeresis |
| This course's graded marks | none | per worksheet; open question 1 for the Greek professor |
| Chart shapes | qatal, yiqtol, qotel person grids | taken from the Greek samples: conjugations, declensions, principal parts |
| AI grading notes | Biblical Hebrew, the course's terminology | Koine Greek, the course's terminology |

Rich text, the editor and the importer treat the target language and English the same way regardless of which language it is.

## Core model

### Worksheet

A worksheet is one numbered unit, for example `7.1` or `3.2`, owned by one course.

| Field | Notes |
|---|---|
| `course_id` | The owning course. Its sections see the worksheet. |
| `code` | `"7.1"`, unique within the course. Sorted by `week` then `part`. |
| `week`, `part` | Integers parsed from the code. |
| `title` | Optional, for example `"Story 01a"` or `"Jonah 3:10b–4:2"`. |
| `language_code` | `he` or `grc`; picks the language pack. |
| `story_id` | Optional link to a Glossias story. |
| `expected_points` | Optional. The editor warns when item points don't add up to it. It is 20 for every main Hebrew worksheet. |
| `status` | `draft` or `published`. Students see only published worksheets. |
| `available_from`, `due_at` | Optional. A section can override them. |
| `settings` | Feedback mode (`per_item` or `on_submit`), checks allowed per item, graded marks, late policy. New worksheets copy the course's defaults. |
| `source_ref` | File name and page for imported worksheets. |

### Item

Every row on a worksheet is an item. Items are ordered and can nest one level deep inside a `group`.

| Field | Notes |
|---|---|
| `type` | Registry key, for example `response`, `cloze`, `grid`. |
| `config` | JSON validated against the type's schema; everything the student sees. |
| `answer_key` | JSON validated against the type's key schema. Sent to a student only after they have checked or submitted that item, so scores mean something. Keys aren't secret otherwise. The key has its own column so it is never sent by accident. |
| `points` | The workbook's "(1 pt)". Zero for instructions. |
| `grading` | `auto`, `auto_then_ai`, `ai`, `teacher`, `completion`, or `none`. Each type declares which modes it allows. |
| `graded_marks` | Optional override of the worksheet's graded marks. |
| `review_flags` | Set by the importer and cleared in the editor, for example `needs_key`, `low_confidence`, `crop_check`, `media_missing`, `source_typo`. |
| `schema_version` | Per type, so a config shape can change without a migration. |
| `parent_id`, `position` | Grouping and order. |

### Rich text

Every prompt, label and instruction is a small JSON document, not HTML. It supports:

- English and target-language runs with bidi isolation.
- Bold and italic.
- `§` grammar references and verse references like `[4:2a]`.
- Footnotes, shown as a tooltip and as a numbered note. The Jonah glosses use these.
- Inline images, audio clips and video clips, each with optional start and end times.
- Person cues and legend symbols.
- Grey speaker tags, used by dialogue items.
- Links to media, passages and charts.
- Dotted-circle placeholders (U+25CC) for bare vowel signs.

Target-language runs render with the language pack's direction, `lang` attribute and font, for example `dir="rtl" lang="he"` for Hebrew. Because it is data, the editor, the importer and the AI grader all read the same structure.

### Shared libraries

These are defined once per course and referenced from items, so fixing one fixes every use.

- **Media.** Videos, audio, images, flashcard decks and readings. Each has a name, a kind (`youtube`, `populi`, `video`, `audio`, `image`, `flashcards`, `reading`, `link`, `glossias_story`) and either an uploaded file or a URL. Examples: "Puppet Story 01a", "Story 01a Audio (with text)", "07a Verb Answers", "Logos Demo 11", "Chapter 07.1: 91–95". The Hebrew workbook names about 15 patterns and roughly 600 references. There is no master list, so the professor fills these himself:
  - The importer, or a quick-entry line naming a resource, creates it with no file or link yet.
  - The "missing media" view lists empty resources in course order.
  - Dropping a batch of files onto it matches each file to a resource by name, so "07a Verb Answers.mp3" fills "07a Verb Answers".
  - Pasting a YouTube or Populi link fills one resource and every worksheet that uses it.
  - Uploaded audio and images use the existing Supabase buckets. Large videos should stay on YouTube or Populi.
- **Passages.** Text shown on screen for `select` items, and optionally beside a worksheet's other questions. A passage is either pasted in by the professor or taken from a Glossias story. It is split into numbered lines and words when saved; line numbers can be digits or Hebrew letters, to match the printed text. Display options show or hide vowels and cantillation. For Jonah, the professor pastes only the verses an item needs; the comic stays the students' main text.
- **Charts.** The 38 Hebrew verb charts, and later the Greek paradigms; see the `grid` type and "Paradigm charts".
- **Legend.** The person-cue hand icons, the picture symbols, and the recurring characters (David, Adam, Rachel and Sarah), each with an image and a text label. A `group` can show the legend it uses.

## Item types

Each type lists what it covers, its config, its answer key and its grading.

### 1. `instruction`

Rich text with no answer. Covers directions, worked examples ("The first has been done for you"), notes pages, legends and section headings. Points are always zero.

### 2. `task`

One or more checkboxes for something done outside the worksheet: watch, listen, learn a deck, read the interpretation. The config holds a label and one or more media references. When a line has several boxes, all are needed for the point. Grading is `completion`.

### 3. `duration`

"Speed-read Story 01a out loud: __ min __ sec." The student enters minutes and seconds or uses a built-in stopwatch. The config has the label, a media reference and an optional `pair_key`, which links the before and after readings on "a" worksheets. Grading is `completion`. Times are kept, so students and the teacher can see reading speed change over the year.

### 4. `response`

One answer box with a prompt. Covers short Hebrew answers, sentence answers, translations, finds, line numbers, transliteration, letter names, counts, compositions, poetry features and English essays.

Config:

- `prompt`: rich text, optionally with an image, audio, video and a person cue.
- `language`: `target` (the worksheet's language), `en`, `translit` or `number`. Sets direction, font and normalization.
- `size`: `word`, `phrase`, `sentence` or `paragraph`.
- `answer_shape`: `single`, or `set` for order-free multi-answers ("find the five vayyiqtol forms", a list of verse references), with `slots` for the number of inputs.
- `timer_seconds`: for "write for 5 minutes". The timer is advisory and never throws away text.
- `required_words`: lexemes a composition must use ("at least 2 of these 5"), with the count needed.

Answer key:

- `accepted`: answers that count as correct, written with full vowels or accents. That form is what students see after grading. Grading compares them under the item's graded marks.
- `aliases`: extra spellings for English and transliteration, for example aleph and alef, or tsade and tsadi.
- `range`: for numbers, a minimum and maximum. When they are equal, only that number is accepted.
- `reference`: a model answer for AI and teacher grading, such as the 26.3 key's paragraph on חַנּוּן and רַחוּם.
- `rubric`: plain-language grading notes.

Grading: `auto`, `auto_then_ai`, `ai`, `teacher` or `completion`. For sets, the key says whether credit is all-or-nothing or proportional, and how many must match ("2 of 3 pausal forms").

### 5. `cloze`

A rich-text line with blanks inside it. Covers:

- The 137 dialogue verb fills, with a grey speaker tag on the question and on the answer frame. The blank can sit at the start, middle or end, and some frames are negated.
- Word completion ("write the missing letters").
- Numeral frames ("__ שְׁנֵי").
- Two-clause picture items joined by a printed וְגַם.

Config: the text, with blanks marked by id and an optional width. Answer key: accepted answers for each blank. Grading: `auto` per blank. Item points are split across blanks, or the item scores all-or-nothing as the key specifies; the workbook has three dialogue items with two blanks worth one point together. `auto_then_ai` is available for clozes whose second clause must agree with the first.

### 6. `choice`

Pick one or several options. Covers:

- True/false. The workbook's `{אֱמֶת\שֶׁקֶר}` brace becomes a two-option toggle in front of the statement.
- Multiple choice with Hebrew options א–ד.
- Choose the picture for a phrase. Options can be images.
- Choose the phrase for a picture. The image keeps any circle drawn on the relevant detail.
- Circle every word that has a dual ending, or every guttural letter. Multi-select laid out as a grid.
- Classify a marked position in a word (ms/fs/mp/fp, vocal or silent shewa, which dagesh). The word is shown with the target mark highlighted, one choice per mark.
- Pick the pointed form, for every exercise whose point is a vowel. "Add a different long vowel to each aleph" and "indicate the vowel under the preposition" become this. In 4.3 the student types the consonants and picks definite or indefinite.

Config: prompt, options (text, image, audio or video), single or multi, layout, and whether to shuffle. Answer key: the correct option or options. Grading: `auto`.

### 7. `match`

Two or three columns paired by clicking. The three-column version covers the sound → name → symbol chain. Config: the columns, whether each is shuffled, and an optional "also write the letter" follow-up, which becomes a `response` in the same group. Answer key: `pairs`, with entry ids unique across columns so a three-column item stores the middle-to-right links there too. Grading: `auto`, per pair.

### 8. `grid`

A table where each cell is given, blank or disabled. Covers the alef-bet sequence fill, the vowel attribute table (a different subset of cells is given in each row), the 91-syllable transliteration drill, the metre-scan row ("3+2" per bicolon, with a pattern check), and the paradigm charts.

Config: column headers, row headers, the cell map, an optional per-cell input pattern, and an optional reference panel. A blank cell can be a dropdown instead of a text box; the vowel attribute table's symbol column uses this, since students don't type vowels. For paradigm charts the config is `chart_ref`: a chart id and the rows this item covers. Answer key: accepted answers per blank cell. Grading: `auto` per cell. Points are spread across blank cells and rounded to the item total.

### 9. `select`

Select words or lines in a passage shown on screen. This is the natural form for "find the grammatical feature in the text". Covers:

- "Find the plural substantival participle with a הִיא suffix" and the other grammar finds. The student clicks the word instead of copying it.
- "Find the five different vayyiqtol forms": select five, in any order.
- "Find the line number". The student clicks the line, which removes numbering mismatches.
- "Find the words marked by zaqef qaton and etnahta", with the passage showing its cantillation.
- The 28.1 poetry hunt. Each selection is tagged with a feature label, such as metaphor or refrain, in its own color, replacing the colored pencils. The key gives lines ("between lines 1 & 2", "'to your holy temple' in lines 6 & 11"), so the poem is shown as its 14 numbered bicola.

Config: the passage, the selection unit (word, phrase or line), the labels on offer, and how many selections are allowed. Answer key: `targets`, each with `label` (`labels[].id`, or empty when there are no labels), 0-based `units` of that unit, and `text` so the editor can re-anchor after a passage edit. The grader reads `label` and `units` only. Grading: `auto`, with the same set rules as `response` (`credit` is all-or-nothing or proportional; "2 of 3" is `need`). Where many selections could be right, `teacher` or `ai` grading reads the selected words.

### 10. `print`

A page or region of the original workbook to print and complete on paper, such as alphabet tracing and handwriting practice. The config holds one or more images or a PDF plus instructions. The student ticks "done". Grading is `completion`.

### 11. `group`

A container with a shared stimulus and child items. Covers:

- A picture shared by the two questions in a row.
- A scene strip shared by eight questions. The stimulus stays on screen while the student scrolls.
- A passage with the questions and selections about it.
- A legend that applies to a whole page.
- The 28.1 poetry hunt's credit rule: full marks for any seven of the nine features.

Config: shared rich text, image, audio, video, passage, legend and layout. Scoring is `sum` (the default), `best_k` with k, or `all_or_nothing`. Children can be any other type, one level deep.

### Picture facts and person cues

Each picture carries a short text description of what matters for grading: who is shown, who holds what, which objects have arrows, whether the negation circle is present, one panel or two. The editor's "suggest" button drafts it and the professor checks it. It serves two purposes. It is the image's alt text for screen readers, and it is what the AI grader reads, so grading doesn't rely on the model reinterpreting the drawing each time.

Person cues are a small enum on `response`, `cloze` and `group`: 1cs, 2ms, 3fp and so on. They render as the workbook's hand icon with a text label, since the first- and second-person icons are easy to confuse. "Answer as if you are the person addressed" is a flag the grader sees as well.

### Graded marks

"Marks" means Hebrew vowel points and dots, or Greek accents and breathings. Keys are always written fully marked, because that is what students see after grading. What gets graded is a setting:

- Each language pack lists its mark categories. Hebrew has vowels, dagesh, and shin/sin dots. Greek has accents, breathings, iota subscript, and diaeresis.
- A worksheet's `graded_marks` setting lists the categories it grades. An item can override it.
- Before comparing, the grader removes every mark whose category isn't graded, from both the key and the answer. Marks that are never graded, such as cantillation, meteg and Greek macrons, are always removed.
- When the letters match but a graded mark is wrong, the answer is marked wrong and the feedback names the category: "Check your accents." This works the same way as the final-letter feedback.

The Hebrew course grades no marks, so its students never see a mark-related message. One Greek professor can grade accents and breathings while another grades accents only, without any code change.

### Adding a new type

A type's registry entry has four parts:

1. A JSON Schema for `config` and `answer_key`, shared by backend and frontend.
2. A student renderer.
3. An editor form.
4. An auto-grader, or none if the type only supports AI, teacher or completion grading.

No migration is needed. Until a dedicated type exists, any unforeseen exercise ships as a `response` graded by the teacher or AI, or as a `print`.

## Paradigm charts

The 38 Hebrew verb charts are library objects, not worksheet items, because each one is filled across three worksheets. A worksheet line like "Fill in the qatal/qotel verb charts & listen to '07a Verb Answers': מָצָא שָׁמַע קָרַב (2 pts)" becomes a `grid` item. That item covers the chart rows for those verbs and plays the answer audio. A student's cells are stored per chart, so rows filled on 7.1 are still there on 7.2. The same model holds Greek conjugation and declension tables once the samples show their shapes.

Chart definition:

- A stable key in the form the worksheets cite, for example `07-paal-qatal`, unique per course. The worksheets write "(07)" with a leading zero; the charts print "(7)".
- Column sets, defined per chart shape. Hebrew has three:
  - qatal: אני, אתה, את, הוא, היא, אנחנו, אתם, אתן, הם|הנה
  - yiqtol: the same, except אתן|הנה are merged and הם stands alone
  - qotel: ms, fs, mp, fp, each labelled with the pronouns it serves. The newer keys call this chart "Participle"; the label is just text.
- Rows: lexeme, English gloss, root, and state (`fill`, `given`, or `not_applicable`). Fill rows have one given cell. It moves down a diagonal in qatal and yiqtol and cycles ms→fs→mp→fp in qotel.
- Reference panels shown beside the grid: the vowel template with dotted placeholders, the model paradigm, and the yiqtol infinitive/imperative band. Combined two-class charts (pages 106–108) have two template blocks.
- Hints: the notes pages split into panels keyed to asterisked rows, plus links across charts ("use last week's 3rd yod chart for the second half"). The notes printed under each chart in the keys ("Quiescent א and compensatory lengthening") become hints after grading.

**Keys.** The "07 Verb Answers" and "08 Verb Answers" documents are complete, fully pointed charts typed in Word, so chart keys import as text. Students see the pointed forms after grading. Grading compares consonants, which means אתה and את forms that share consonants (מָצָאתָ, מָצָאת) both accept מצאת.

The chart builder in the editor (see "Editor") makes new charts, which is how Greek paradigms will be made.

## Grading

### Normalization

Each language pack has one normalizer, written in Go with a TypeScript port, both tested against the same fixture file.

**Hebrew:**

1. Apply Unicode NFC. This also puts combining marks in a fixed order, so dagesh-then-vowel and vowel-then-dagesh compare equal. Fold presentation forms (U+FB1D–U+FB4F) to base letters plus marks.
2. Always remove cantillation (U+0591–U+05AF), meteg (U+05BD), rafe (U+05BF), the upper and lower dots (U+05C4, U+05C5), and the stress marks the charts print, such as oleh.
3. Treat qamets qatan (U+05C7) as qamets, and holem haser for vav (U+05BA) as holem.
4. Remove each mark category that isn't graded: vowels (U+05B0–U+05BB, U+05C7), dagesh (U+05BC), shin/sin dots (U+05C1, U+05C2).
5. Treat maqaf (U+05BE) and hyphens as a space.
6. Remove punctuation: sof pasuq, geresh, gershayim, quotes, and ? . , ! and the like.
7. Collapse whitespace and trim.
8. Keep final letters (ך ם ן ף ץ) distinct. A second comparison with final forms folded detects a final-letter slip so the feedback can name it.

**Greek:**

1. Apply Unicode NFD so every accent and breathing becomes a separate combining mark. Tonos becomes acute here.
2. Always remove macron (U+0304) and breve (U+0306). Coronis and apostrophe are elision marks, folded to one character and kept.
3. Remove each mark category that isn't graded: accents (U+0301 acute, U+0300 grave, U+0342 circumflex), breathings (U+0313 smooth, U+0314 rough), iota subscript (U+0345), diaeresis (U+0308).
4. Lower-case, and fold final sigma (ς) and lunate sigma (ϲ) to σ.
5. Remove punctuation: Greek question mark (U+037E), ano teleia (U+0387, U+00B7), and Latin punctuation.
6. Collapse whitespace, trim, and recompose with NFC before storing.

English and transliteration answers are lower-cased and trimmed, diacritics and punctuation are removed (ḥet matches het), and aliases are applied. The alternates that dagesh creates (b/v, p/f, k/kh) are written as aliases in the key, not guessed. Notation answers such as "3+2" ignore case and all whitespace. Numbers accept only plain decimal syntax, ignore thousands commas, and are checked against the key's range.

### Pipeline

1. **Exact match.** Normalize under the item's graded marks and compare with each accepted answer. A match is correct.
2. **Verdict cache.** If the same normalized answer to the same item already has a verdict, reuse it. Many students give identical answers, so this removes most repeat AI calls.
3. **AI judgement** for `auto_then_ai` and `ai` items. The model receives the prompt, picture facts, person cue, accepted answers, reference answer, rubric, the linked story's text if there is one, and the student's answer. It returns `correct`, `partially_correct` or `incorrect`, a confidence, and one sentence of feedback. It exists mainly for word-order and wording variation, which the professor's keys show he accepts.
4. **Teacher queue.** Everything the AI marks partial or low-confidence goes here. So does every `teacher` item and every answer a student disputes. The queue groups answers by item, so the professor grades one question across the whole class at once.
5. **Override and learning.** A teacher verdict always wins and is stored next to the automatic ones. Accepting an answer can add it to `accepted`, which re-grades everyone who gave it.

The AI tier reuses the Produce grading client in `src/pkg/models/ai_grading.go`. That means the same SDK client and model setting, versioned prompts in a table like `produce_grading_prompts`, and a log like `produce_grading_log` with token counts. It is fail-open on the `ai_grading` alert key. During an outage answers wait as "pending" for the teacher rather than failing the student: an answer still `pending_ai` ten minutes after it was checked (lost job, no API key, a failed store) appears in the teacher review queue.

### Grader contract

W3 is built: Go in `src/pkg/worksheets/grading`, TypeScript in `frontend/app/lib/worksheets/grading`. Both run the shared fixtures in `src/pkg/worksheets/grading/testdata/`. The server's Go grader is the authority for recorded scores. The TypeScript port powers the editor's "try an answer" and instant feedback.

`Grade(item, response)` reads only the fields below and ignores everything else, so W2's schemas can add fields freely but must keep these names and shapes. The caller passes the worksheet's target language and the resolved graded marks (`EffectiveGradedMarks`). For a chart-backed `grid`, the caller expands the chart's rows into `config.cells` and `answer_key.cells` first. Part ids (blank, cell, pair and option ids) should be ASCII so both ports sort them the same way.

| Type | Config fields read | Answer key fields read | Response shape |
|---|---|---|---|
| `response` | `language` (`target`, `en`, `translit`, `notation`, `number`), `answer_shape` (`single` or `set`) | `accepted[]`, `aliases[]`, `range {min, max}`; for sets `targets[][]` (alternatives per target), `need`, `credit` | `{"text": "…"}` or, for sets, `{"items": ["…"]}` |
| `cloze` | `language` | `blanks {id: {accepted[]}}`, `credit` | `{"blanks": {id: "…"}}` |
| `choice` | `multi` | `correct[]` (option ids), `credit` | `{"selected": [id]}` |
| `match` | none | `pairs {left_id: right_id}`, `credit` | `{"pairs": {left_id: right_id}}` |
| `grid` | `language`, `cells {id: {language, pattern, input}}` | `cells {id: {accepted[]}}`, `credit` | `{"cells": {id: "…"}}` |
| `select` | `max_selections` | `targets [{label, units[], text}]`, `need`, `credit` | `{"selections": [{"label": "…", "unit": n}]}` |
| `task` | `boxes` (equal to the number of checks) | none | `{"checked": [true, false]}` |
| `duration` | none | none | `{"minutes": n, "seconds": n}` |
| `print` | none | none | `{"done": true}` |
| `instruction` | none | none | none |
| `group` | graded with `GradeGroup(scoring, k, points, childResults)` after its children | | |

`credit` is `proportional` (the default) or `all_or_nothing`. `need` of 0 means all targets. A dropdown grid cell's options have ids; `accepted` and the response cell hold those ids, and the grader compares them exactly. A blank, cell or set slot whose language is `number` compares by value against each accepted answer, so "3.0" matches "3". A result carries a verdict (`correct`, `partial`, `incorrect`, `needs_ai`, `needs_teacher`, `complete`, `incomplete`, `unanswered`, `ungraded`), points, and per-part results with `final_form_slip`, `mark_slips` and `bad_format`, which the student UI turns into feedback. A cell's input `pattern` is checked against the normalized value and must use syntax that RE2 and JavaScript read the same way.

### Points and feedback

Item points come from the workbook. `completion` items earn full points when ticked. `cloze`, `grid`, `match` and set answers earn points in proportion or all-or-nothing, as the key specifies. `group` applies its scoring rule. The worksheet score is the sum.

Each worksheet chooses its feedback mode:

- **Per item.** The student checks each item as they go. After the allowed checks, which default to one, the item locks and shows the key. This matches today's paper self-check.
- **On submit.** Nothing is graded until the student submits the worksheet. Then every item shows its result and key at once.

## Student experience

- **Course page.** A Worksheets tab lists worksheets by week, each showing its status (not started, in progress, submitted, graded) and score.
- **Worksheet page.** Items in workbook order. Answers autosave as the student types, so closing the laptop loses nothing.
- **Target-language inputs.** Direction and `lang` from the language pack, spellcheck off, and a "no vowels needed" hint for Hebrew.
- **Passage view.** `select` items show their passage inline, with numbered lines and a vowels on/off toggle; tapping words selects them. A worksheet can also pin its passage in a side panel on desktop, or a sheet on phones.
- **Story link.** When a worksheet links a Glossias story, a button opens it with its audio. Otherwise students use their printed text.
- **Media.** Videos and audio play in the page, trimmed to the part an item needs. A video that plays to the end ticks its checkbox.
- **Feedback.** After grading, each item shows whether it was right, the fully marked answer, and any AI or teacher comment.
- **Progress.** A reading-speed chart and running totals.
- **Phone.** A single column. Grids and charts scroll sideways inside their own box; the page itself never does.

### Student API

Built in W4: handlers in `src/apis/worksheets`, rules in `src/pkg/worksheets/student.go`. Every route needs a signed-in user and answers in the usual `{"success", "data", "error"}` envelope.

| Route | Does | Queries (baseline) |
|---|---|---|
| `GET /api/worksheets?course_id=N` | The course's published worksheets with the student's status, score and effective dates. Worksheets not open yet are listed with `window.open: false`. | 4, 5 with the paywall on |
| `GET /api/worksheets/{id}` | Items, the student's answers, released keys, settings, window and score. | 7, 8 with the paywall on |
| `PUT /api/worksheets/{id}/responses` | Autosave `{"answers": [{"itemId", "value"}]}`. Answers that can't change come back in `locked` instead of failing. | 5 |
| `POST /api/worksheets/{id}/check` | Grade `{"itemIds": [...]}` now, optionally saving `answers` first. Per-item feedback worksheets only. | 14 |
| `POST /api/worksheets/{id}/submit` | Grade everything still open, score completion items, and hand the worksheet in. | 13 |

Errors: 404 for no access, a draft or a missing worksheet; 402 `payment_required` exactly as stories; 403 `not_open` before the open date and `closed` after the due date when late work is refused; 409 `already_submitted` and `checks_off`; 400 for bad input.

Rules the API enforces:

- **Access.** Super admins and the course's admins always; enrolled students of the course or any of its sections; anyone signed in on a trial course. Enrolled students then pass the stories' paywall rule through `models.CheckCourseContentLock`. Admins also skip the open date.
- **Dates.** A section override replaces the worksheet's dates for students in that section; a student in several sections gets the most lenient dates. `late_policy: "closed"` refuses saves, checks and submits after the due date; any other value accepts late work and marks it late. Reading always works.
- **Answers.** One row per item (`part_key` empty) holding the item's whole response shape from the grader contract, at most 32 KB. Chart-backed grids are graded from the item's own key until W11 moves their cells to `worksheet_chart_cells`.
- **Checks.** Completion items (task, duration, print) aren't checkable; they score on submit, so ticking a box never locks it. A check stores the verdict and spends one of `checks_per_item`. A wrong or partly right answer with checks left reopens when the student edits it, and its key stays hidden until the answer is right, pending, or out of checks.
- **Keys.** Released per item by that rule, and for every item once the worksheet is submitted.
- **Pending.** Answers needing the AI tier or the teacher earn nothing until settled; a group with a pending child earns nothing until it settles. Submitting with anything pending leaves the score `submitted`; otherwise it is `graded`. W6 and W7 settle them.
- **Scores.** Every grade ends by locking the student's `worksheet_scores` row and recomputing points, maximum and pending count from the stored answers inside that lock, so concurrent checks and later AI or teacher verdicts can't lose an update.

## Teacher experience

- **Gradebook.** Students down the side, worksheets across the top, points in each cell and totals at the end. A section filter narrows it to one section. Clicking a cell shows that student's answers. Exports to CSV for Populi.
- **Review queue.** Pending answers grouped by item, each with an accept, reject or partial verdict, optional feedback, and "add as accepted answer".
- **Editor.** See "Editor".
- **Answer changes after students submit.** Adding an accepted answer re-grades automatically. Removing one never takes points away without the teacher confirming.

## Editor

The editor is where the Greek course gets built from nothing and where the Hebrew course is maintained. It gets the most design and testing effort in the project.

### Goals

- A professor builds a 20-item worksheet from scratch in about 30 minutes, without help or documentation.
- Fixing a typo or adding an accepted answer takes under 30 seconds: find the item, click it, type.
- Nothing is ever lost: every change saves itself, and any earlier version can be restored.
- A professor always sees exactly what students will see, and can test how an answer will be graded before publishing.

### Layout

There are three panes on a laptop screen. They collapse to one pane with tabs on smaller screens.

| Pane | What it holds |
|---|---|
| Outline (left) | The worksheet's items as a compact list showing type, points, a flag for missing keys or media, and a running point total against `expected_points`. Drag to reorder (`@dnd-kit`, already in the app). |
| Canvas (centre) | The worksheet drawn with the real student renderers. Click any item to select it; click text to edit it in place. |
| Inspector (right) | Settings for the selected item: type, points, grading mode, accepted answers, graded-marks override, media, and person cue. With nothing selected, it shows the worksheet's settings: feedback mode, checks per item, graded marks, dates and expected points. |

A toolbar holds **Preview as student**, which hides all editing controls, **Try it**, **History** and **Publish**. Because the canvas uses the student renderers, the editor and the student view can't drift apart.

### Adding items

- **Insert menu** with plain names instead of type ids: Instructions, Checkbox task, Reading time, Short answer, Fill in the blanks, Multiple choice, Matching, Table or chart, Select in passage, Printable page, Group with shared picture.
- **Item templates.** Any finished item can be saved as a template. The workbook's common shapes ship as starting templates for Hebrew: dialogue verb fill, story comprehension question, speed-read, watch video, true/false. Templates are per course, so Greek builds its own.
- **Keyboard.** Typing `/` opens the insert menu. Enter at the end of an item adds another of the same kind. Ctrl+D duplicates and Alt+↑/↓ moves an item. Ctrl+Z undoes across the whole worksheet.
- **Quick entry.** Paste several lines and each becomes an item. Its small syntax is below.
- **Worksheet templates.** Each main-workbook week repeats three sheet shapes. A template holds the shared skeleton with variables such as `{story}`, `{chapter}`, `{cards}` and `{lecture}`. Making "Worksheet 8.1" from the "a" template with story `02a` fills in "Watch Puppet Story 02a", "Story 02a Audio", the flashcard range and the media links. The professor then only writes that week's questions. Greek can define its own templates the same way.
- **Copy.** Copy items between worksheets, copy a whole worksheet, or copy a course's entire set into next term's course. A copy is independent: editing it never changes last term's worksheets or grades.

### Quick entry syntax

Each pasted line is one item. The type is inferred, and the professor confirms it before anything is created.

| Line | Becomes |
|---|---|
| `מִי שָׁמַע קוֹל נָחָשׁ (1 pt)` | Short answer; the points come from the end of the line. |
| `(אֵלִיָּה) אֶת־מִי הִפְקַדְתָּ \| (מֹשֶׁה) אֶת־נְשִׂיאֵי הַמַּטֹּת [[הִפְקַדְתִּי]] (1 pt)` | Fill in the blanks. Each `[[answer]]` becomes a blank with that answer as its key, and `\|` splits the question from the answer frame. |
| `{אֱמֶת / *שֶׁקֶר} הָאִשָּׁה שָׁלְחָה יַד־הָאִישׁ` | True/false; the `*` marks the correct word. The workbook's own `{אֱמֶת\שֶׁקֶר}` brace is also recognized. |
| `Who fled? * מֹשֶׁה / אַהֲרֹן / פַּרְעֹה` | Multiple choice; `*` marks the correct option. |
| `Watch "Puppet Story 01a" [] (3 pts)` | Checkbox task linked to that media name, created empty if it doesn't exist yet. |
| `Speed-read Story 01a: __ min __ sec (1 pt)` | Reading time. |
| `= Answer each question with a full sentence.` | Instructions. |

Answers can also be pasted as a second block in the same order. That is the fast way for the professor to type the weeks 1–6 keys: one answer per line, top to bottom. Paste cleanup applies to all of it.

### Answer tools

- **Accepted answers** are a list with "+ alternative". Beside each one the inspector shows **graded as**: the form the grader compares under the current graded marks, such as מצאת for מָצָאתָ. It warns when two answers grade the same, or when an answer contains no target-language letters.
- **Try an answer.** Type what a student might write and see the verdict from the real grader: exact match, the AI tier's verdict and feedback, or "goes to the teacher queue". AI tries are logged as previews and never touch the verdict cache.
- **Suggest answers.** The AI drafts accepted answers and likely alternatives, such as other word orders, from the prompt and picture facts. The professor ticks the ones to keep. The same button drafts picture facts for a new image. Nothing is accepted without a click.

### Typing Hebrew and Greek

Professors type keys and prompts with full vowels or accents on their own keyboards, and mix them with English. Getting mixed directions right is the hardest part of the UI.

- **Language runs.** The rich-text editor (TipTap, built on ProseMirror, which stores JSON and fits the rich-text model) tags each run as target language or English. Typing with a Hebrew or Greek keyboard starts a run in that language automatically. Each run renders with bidi isolation, so punctuation and numbers land where the professor expects. Separate fields exist where the workbook separates them, such as a prompt and its answer frame, so most items never mix directions inside one field.
- **Paste cleanup.** Text pasted from Word, Logos, Accordance or a PDF is normalized to NFC. Invisible direction marks (LRM, RLM, embeddings) and stray formatting are removed, and Hebrew presentation forms are folded. Word's red text is kept as "answer" so a pasted key lands in the answer fields.
- **Mixed-script warnings.** A word that mixes alphabets is underlined. A Greek ο next to a Latin o, or a Latin v standing in for ν, looks right and silently breaks grading.

### Passages

Paste a passage, or pick a Glossias story, and it appears split into numbered lines. Line numbering can follow the printed text, including Hebrew-letter numbers. To key a `select` item, the professor clicks the answer words or lines in the passage, with one color per label. "Try it" then lets them click as a student would and see the grade.

### Media tools

- Drop an image, audio file or video onto any item, option or group. It uploads and attaches in one step, and also lands in the media library.
- Paste a YouTube or Populi link to embed it. A scrubber sets start and end times so an item can show one scene.
- **Record audio** in the browser, for a pronunciation or a read-aloud prompt, without leaving the editor.
- **Picture overlays.** Stamp a circle, arrow, negation sign or person-cue hand onto a picture. Overlays are stored as data on top of the image, so they stay editable and the same drawing can be reused with different marks. This replaces the Word layering the paper workbook relies on, which matters most for Greek worksheets built from scratch.

### Charts

The chart builder works like a small spreadsheet. Paste a table from Word or Excel and it becomes a grid. Click cells to mark them given, blank or not applicable. Pick a shape preset, such as Hebrew qatal or a Greek conjugation, to fill the headers, or define custom headers. Answer cells take a pasted key table in one step.

### Safety

- **Autosave** after every change, with a small "saved" indicator. There is no save button.
- **History.** Changes are grouped into revisions: one per editing session or every five minutes, plus one on every publish. History lists them by time and editor, shows what changed, and restores any of them.
- **Two editors at once.** Each save carries the version it started from. If someone else saved in between, the editor shows who and what changed, and offers to reload or keep both edits where they don't overlap. Live co-editing isn't needed.
- **Editing a published worksheet.** A banner shows how many students have started it. Changing a key re-grades automatically. Deleting an item that has answers hides it from students but keeps it for the gradebook (soft delete). Item ids never change on edit, so students' answers stay attached.
- **Publish checklist.** It lists errors that block publishing: an auto-graded item with no key, a media reference with no file or link, a group with no children, a `select` key whose words no longer exist in the edited passage. It also lists warnings that don't block: point total differs from `expected_points`, a picture with no picture facts, mixed-script words, unresolved import flags.

### Permissions

Course admins edit worksheets in their own courses, and super admins edit everything. These are Glossias's existing `course_admin` and `super_admin` roles. Students never see drafts.

### How the editor gets tested

- **Component tests** for every inspector form and the quick-entry parser, using the shared fixtures from W2.
- **End-to-end tests** in Playwright, with Chromium already installed in the dev container. They build one worksheet of every item type from an empty course, preview it as a student, answer it, and check the grades.
- **Professor sessions** (task W17). These matter more than any automated test. Each professor builds a real worksheet from scratch while Titus watches. The first Greek worksheet is the real acceptance test of the editor.

## Importer

The importer is Hebrew-only and lower priority. It saves the Hebrew professor from retyping 79 existing worksheets. It is a command-line tool in `scripts/worksheet_import/` that Titus runs, not part of the app. It posts drafts to an admin endpoint that validates them against the registry schemas, so the backend never parses Word files.

1. **Inputs.** The current `.docx` for each worksheet, blank and key. Rendered page images supply layout and image crops.
2. **Split.** Worksheet boundaries come from the headings: the boxed `1.1` in the Picture Workbook and `Worksheet 7.1 (Story 01a)` in the main workbook. Charts and notes pages come from the appendix titles.
3. **Draft items.** A model reads each worksheet's text and page images and returns items in the registry schema. Output that fails validation is retried once, then becomes an `instruction` flagged `low_confidence`.
4. **Images.** Each picture item uses the page cropped to the item's region at high resolution. This keeps Word's layered pictures, hand icons, arrows and circles exactly as printed. Picture facts are drafted from the crop.
5. **Keys.**
   - **Weeks 7–28 and the charts.** The key is the worksheet's own Word document with the answers in red. The importer reads the red text runs and maps each one to its blank, true/false brace or chart cell. No AI is involved, so these keys are exact.
   - **Weeks 1–6.** Items import with no key and a `needs_key` flag. The professor types the keys in the editor, using quick entry's answer block to go fast.
   - Grammar finds become `select` items when the worksheet's story is linked or its passage pasted. The red answer, such as יוֹשְׁבֶיהָ in 19.1, is matched to its word in the passage. Without a passage they import as `response` items, which the professor can switch later.
   - Compositions, retellings and essays have no fixed key. Where a key gives a model answer, as 26.3 does for its Logos question, that answer becomes the AI grader's reference.
6. **Media.** Every named resource becomes a library entry, empty until the professor fills it.
7. **Source typos.** Known slips are corrected and flagged `source_typo` for the professor to confirm. The inventory of the 2022 PDFs found about 30, listed in the appendix; some may already be fixed in the current files.

## Pilot

The golden set is every worksheet with a typed key in hand: 7.2, 7.3, 19.1, 26.3 and 28.1, plus the "07 Verb Answers" and "08 Verb Answers" charts. A yiqtol chart key, such as "11 Verb Answers", would add the third chart shape.

| Measure | Target before the full import |
|---|---|
| Items with the right type and structure, needing no structural edit | 95% |
| Typed-key answers mapped to the right blank or cell | 100% |
| Professor review time per imported worksheet | 30 minutes or less |
| Professor time to type one weeks 1–6 key | 15 minutes or less |

If a target is missed, the importer gets tuned and the pilot runs again.

## Data model

New tables, as goose migrations after `00019`. Every table belongs to the worksheet module and starts with `worksheet_`.

```sql
CREATE TABLE worksheet_media (
    media_id     SERIAL PRIMARY KEY,
    course_id    INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    name         TEXT NOT NULL,                -- "Puppet Story 01a"
    kind         TEXT NOT NULL CHECK (kind IN ('youtube', 'populi', 'video', 'audio', 'image',
                                               'flashcards', 'reading', 'link', 'glossias_story')),
    url          TEXT,                         -- YouTube, Populi or other link
    bucket       TEXT,                         -- uploaded file, same pattern as audio_files.go
    file_path    TEXT,
    story_id     INTEGER REFERENCES stories (story_id) ON DELETE SET NULL,
    UNIQUE (course_id, name)
);

CREATE TABLE worksheet_passages (
    passage_id   SERIAL PRIMARY KEY,
    course_id    INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    name         TEXT NOT NULL,                -- "Story 13a", "Jonah 2:3–10"
    story_id     INTEGER REFERENCES stories (story_id) ON DELETE SET NULL,  -- text from a Glossias story
    lines        JSONB,                        -- pasted text when story_id is null: [{label, text, tokens}]
    language_code TEXT NOT NULL,
    UNIQUE (course_id, name)
);

CREATE TABLE worksheets (
    worksheet_id     SERIAL PRIMARY KEY,
    course_id        INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    code             TEXT NOT NULL,            -- "7.1"
    week             INTEGER NOT NULL,
    part             INTEGER NOT NULL,
    title            TEXT,
    language_code    TEXT NOT NULL,            -- "he", "grc"; picks the language pack
    story_id         INTEGER REFERENCES stories (story_id) ON DELETE SET NULL,
    expected_points  NUMERIC,
    status           TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    available_from   TIMESTAMPTZ,
    due_at           TIMESTAMPTZ,
    settings         JSONB NOT NULL DEFAULT '{}',  -- feedback mode, checks per item, graded marks, late policy
    version          INTEGER NOT NULL DEFAULT 1,   -- bumped on every save; detects editing conflicts
    source_ref       TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (course_id, code)
);

CREATE INDEX worksheets_course_order_idx ON worksheets (course_id, week, part);

CREATE TABLE worksheet_section_dates (          -- optional per-section overrides
    section_course_id  INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    worksheet_id       INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    available_from     TIMESTAMPTZ,
    due_at             TIMESTAMPTZ,
    PRIMARY KEY (section_course_id, worksheet_id)
);

CREATE TABLE worksheet_items (
    item_id         SERIAL PRIMARY KEY,         -- never changes on edit, so answers stay attached
    worksheet_id    INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    parent_id       INTEGER REFERENCES worksheet_items (item_id) ON DELETE CASCADE,
    position        INTEGER NOT NULL,
    type            TEXT NOT NULL,
    schema_version  INTEGER NOT NULL DEFAULT 1,
    config          JSONB NOT NULL,
    answer_key      JSONB,
    points          NUMERIC NOT NULL DEFAULT 0,
    grading         TEXT NOT NULL CHECK (grading IN ('auto', 'auto_then_ai', 'ai', 'teacher',
                                                     'completion', 'none')),
    graded_marks    TEXT[],                     -- null = use the worksheet's setting
    passage_id      INTEGER REFERENCES worksheet_passages (passage_id) ON DELETE SET NULL,
    review_flags    TEXT[] NOT NULL DEFAULT '{}',
    deleted_at      TIMESTAMPTZ                 -- soft delete once students have answered
);

CREATE INDEX worksheet_items_order_idx ON worksheet_items (worksheet_id, parent_id, position)
    WHERE deleted_at IS NULL;

CREATE TABLE worksheet_templates (            -- worksheet skeletons with {variables}, and saved item templates
    template_id  SERIAL PRIMARY KEY,
    course_id    INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    kind         TEXT NOT NULL CHECK (kind IN ('worksheet', 'item')),
    name         TEXT NOT NULL,
    body         JSONB NOT NULL,
    UNIQUE (course_id, kind, name)
);

CREATE TABLE worksheet_revisions (            -- one per editing session or 5 minutes, plus every publish
    revision_id   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    worksheet_id  INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    snapshot      JSONB NOT NULL,
    reason        TEXT NOT NULL CHECK (reason IN ('autosave', 'publish', 'restore', 'import')),
    saved_by      TEXT REFERENCES users (user_id) ON DELETE SET NULL,
    saved_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX worksheet_revisions_worksheet_idx ON worksheet_revisions (worksheet_id, saved_at DESC);

CREATE TABLE worksheet_charts (
    chart_id     SERIAL PRIMARY KEY,
    course_id    INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    chart_key    TEXT NOT NULL,               -- "07-paal-qatal"
    definition   JSONB NOT NULL,              -- columns, rows, given cells, panels, hints
    answer_key   JSONB NOT NULL,
    UNIQUE (course_id, chart_key)
);

CREATE TABLE worksheet_responses (            -- one row per student per answer part; the hot table
    user_id          TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    item_id          INTEGER NOT NULL REFERENCES worksheet_items (item_id) ON DELETE CASCADE,
    part_key         TEXT NOT NULL DEFAULT '',  -- blank id, cell id, set slot; '' for single
    worksheet_id     INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    value            JSONB NOT NULL,
    state            TEXT NOT NULL DEFAULT 'saved'
                     CHECK (state IN ('saved', 'correct', 'partial', 'incorrect',
                                      'pending_ai', 'pending_teacher')),
    verdict_source   TEXT CHECK (verdict_source IN ('auto', 'ai', 'teacher', 'completion')),
    ai_confidence    REAL,
    feedback         TEXT,                      -- AI or teacher comment shown to the student
    points_awarded   NUMERIC,
    checks_used      INTEGER NOT NULL DEFAULT 0,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    graded_at        TIMESTAMPTZ,
    PRIMARY KEY (user_id, item_id, part_key)
);

CREATE INDEX worksheet_responses_sheet_user_idx ON worksheet_responses (worksheet_id, user_id);
CREATE INDEX worksheet_responses_review_idx ON worksheet_responses (item_id)
    WHERE state = 'pending_teacher';

CREATE TABLE worksheet_chart_cells (          -- shared across the worksheets that cover a chart
    user_id     TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    chart_id    INTEGER NOT NULL REFERENCES worksheet_charts (chart_id) ON DELETE CASCADE,
    row_key     TEXT NOT NULL,
    col_key     TEXT NOT NULL,
    value       TEXT NOT NULL,
    correct     BOOLEAN,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, chart_id, row_key, col_key)
);

CREATE TABLE worksheet_events (               -- append-only audit: checks, submits, grades, overrides
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     TEXT NOT NULL,
    worksheet_id INTEGER NOT NULL,
    item_id     INTEGER,
    part_key    TEXT,
    event       TEXT NOT NULL CHECK (event IN ('check', 'submit', 'ai_grade', 'teacher_grade',
                                               'regrade', 'dispute')),
    value       JSONB,
    actor_id    TEXT,                          -- teacher for overrides; null for the student or system
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX worksheet_events_sheet_idx ON worksheet_events (worksheet_id, created_at);

CREATE TABLE worksheet_scores (               -- one row per student per worksheet; the gradebook reads only this
    user_id         TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    worksheet_id    INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    status          TEXT NOT NULL CHECK (status IN ('in_progress', 'submitted', 'graded')),
    points          NUMERIC NOT NULL DEFAULT 0,
    max_points      NUMERIC NOT NULL DEFAULT 0,
    pending_count   INTEGER NOT NULL DEFAULT 0,  -- answers waiting on AI or the teacher
    submitted_at    TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, worksheet_id)
);

CREATE INDEX worksheet_scores_worksheet_idx ON worksheet_scores (worksheet_id);

CREATE TABLE worksheet_ai_verdicts (          -- cache keyed by normalized answer
    item_id            INTEGER NOT NULL REFERENCES worksheet_items (item_id) ON DELETE CASCADE,
    part_key           TEXT NOT NULL,
    normalized_answer  TEXT NOT NULL,
    verdict            TEXT NOT NULL CHECK (verdict IN ('correct', 'partially_correct', 'incorrect')),
    confidence         REAL,
    feedback           TEXT,
    prompt_version     INTEGER,
    PRIMARY KEY (item_id, part_key, normalized_answer)
);

-- Plus worksheet_grading_prompts and worksheet_grading_log, mirroring the Produce tables.
```

### Why it is shaped this way

The schema serves two jobs: professors editing content, and many students answering it at once. Student traffic is the larger load, so the hot paths are planned first.

| Action | What it touches |
|---|---|
| Open a worksheet | The shared paywall check, one indexed read of the worksheet and its items, one read of the passages they use, and one read of the student's own answers by `(worksheet_id, user_id)`. |
| Type an answer (autosave) | One upsert of one response row by primary key. No history row, so typing never grows a log. |
| Check or submit | In one transaction: update the response rows, append one event, and update the student's `worksheet_scores` row. |
| Open the gradebook | One read of `worksheet_scores` for the course's worksheets. Scores are kept up to date on every grade, so the gradebook never adds up answers on the fly. |
| Open the review queue | One read through the partial index of answers waiting for the teacher. |
| Edit an item | One update of one item row; its id stays the same, so answers stay attached. A revision snapshot at most every five minutes. |
| Copy a set for a new term | Insert copies of the worksheets, items, passages, charts, templates and media rows. Answers are never copied. |

Every student endpoint stays within a handful of queries, well inside Glossias's query budget. A class of 40 students produces roughly 160,000 response and chart-cell rows a year, which Postgres handles easily with these indexes. Items keep their settings as JSON because the editor saves one item at a time and copying is a plain row copy. Responses stay as normal rows with typed columns, because grading, the queue and the gradebook query them.

## Appendix: source typos found during the inventory

Found in the 2022 PDFs; the current Word files may already fix some. The importer corrects each one and flags it for the professor to confirm.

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
