# Worksheets — Digital Workbook Spec (Hebrew first, then Greek)

Draft, December 2026. This turns the 2022 Hebrew workbook into graded online worksheets that go beyond the paper version, with audio and video beside the pictures. The same engine will serve the Greek course; its samples arrive shortly. The Hebrew workbook has three parts: the Picture Workbook (weeks 1–6), the main Workbook (weeks 7–28), and the verb-chart appendix.

The design rests on one idea. **A worksheet is an ordered list of typed items, and each item is data, not code.** Every exercise in the workbook is one of eleven general item types with different settings. A worksheet that doesn't fit still ships the same day through two fallbacks. One is a free answer graded by the teacher or AI. The other is a printable page. A twelfth type can be added later as one renderer, one editor form and one grader in a registry. No database change is needed. Language-specific behavior (direction, font, accent and vowel handling, chart shapes) lives in a small language pack, so Greek reuses every type.

**The editor is the most important part.** The Greek course will be built entirely in it, and the Hebrew professor will maintain every worksheet in it after the first import. See "Editor".

The per-page inventory behind this spec is in `docs/worksheets/inventory/`. Read its README first: the five files number their new type codes independently, so codes clash between files. Match codes by name, not number.

## Open questions

Every question has a default. Work proceeds on the default until someone answers otherwise.

### For Titus

1. **Current source files.** Several keys come from a newer revision than the 2022 PDFs. Key 28.1 asks for seven of nine poetry features where the PDF asks for six of eleven. Key 26.3 drops the Logos Demo line. Key 4.3 rewords its instructions. Can you collect the current `.docx` file for every worksheet, both blank and key, plus the chart keys? *Default: import from the newest files available and use the 2022 PDFs only as a layout reference.*
2. **Key coverage.** Do typed keys with answers in red exist for every worksheet from 7.1 to 28.1 and for every chart set from 07 to 24? For weeks 1–6, are the handwritten scans the only keys? *Default: yes to both. Typed keys are read directly; handwritten ones are transcribed by AI and checked by the professor.*
3. **Course setup.** Do worksheets belong to the same Glossias course as the stories? *Default: same course.*
4. **Populi.** Is a CSV export of the gradebook enough to move grades into Populi, or do grades need to sync automatically? *Default: CSV export.*
5. **Next year's copy.** When a new term starts, should its course link to the same worksheets, so an edit shows up in both, or get its own copy? *Default: a copy, so this year's grades never change under students; linking stays available.*

### For the Hebrew professor

1. **Feedback timing.** Should students see right or wrong as they answer each item, or only after submitting the worksheet? *Default: per item. Each item gets one check, then shows the key, which matches how students self-check with the paper keys today.*
2. **Final-form slips.** In early weeks, does writing מ for ם count as wrong? *Default: wrong, with feedback that names the slip.*
3. **Logos counts.** Accept a range, or one exact number? *Default: the key's number; any other number goes to the teacher queue.*
4. **Two-box items.** For "watch the video □ and listen to the audio □ (1 pt)", are both boxes needed for the point? *Default: yes.*
5. **Jonah text on screen.** Students own Jonah as a printed comic. Some items need the text on screen: picking lines of the poem in 28.1, and finding words by accent in 23.1. *Default: show only the verses those items need, numbered to match the comic. Everything else points to the comic.*

### For the Greek professor, after the samples arrive

1. **Accents and breathings.** Graded or ignored? *Default: ignored, like Hebrew vowels.*
2. **Paradigm shapes.** Which tables appear: verb conjugations, noun and adjective declensions, principal parts? *Default: taken from the samples.*
3. **Typing Greek.** What does the professor type polytonic Greek with today: an OS keyboard, a Word add-in, or copy and paste from Logos or Accordance? *Default: OS keyboard and paste, with the editor's mark palette as a backup.*
4. **Two editing sessions.** Will the professor spend an hour building one worksheet from the samples while Titus watches? Those sessions decide what the editor polishes first. *Default: yes, once the editor core works.*

## Task breakdown

These tasks can run in parallel where dependencies allow, in the same style as `SUMMER_2026.md`. "Depends on" means the listed task must be merged first. Complexity is 1–10 on how hard it is to get right, not on how much code it is. File counts include new and modified files, excluding SQLC output and lockfiles.

- [ ] **W1 — Schema, SQLC and models.** All tables in "Data model" below, queries, `sqlc generate`, model functions, and seed data for the integration harness (`src/pkg/testdb/seed`). *Depends on: nothing.* *Complexity: 6/10 · ~16 files.*
- [ ] **W2 — Item type registry.** JSON Schemas for the eleven types' `config` and `answer_key`, plus the rich-text document format. They live in one shared directory and are validated in Go and TypeScript, with generated TS types. Fixtures for every type are taken from real workbook items. *Depends on: nothing.* *Complexity: 6/10 · ~30 files, mostly small schemas.*
- [ ] **W3 — Normalizers and auto-graders.** Pure functions with no I/O: Hebrew and Greek normalization, mark modes, set matching, numeric tolerance, pattern validation, and per-type auto-graders. A Go version and a TS port are tested against one shared fixture file. *Depends on: nothing.* *Complexity: 6/10 · ~8 files. Small, but every grade flows through it.*
- [ ] **W4 — Student API.** List a course's worksheets, fetch one with keys stripped, autosave a response, check an item, submit a worksheet, and read results. Covers course access and the paywall, query budgets, and integration-baseline entries. *Depends on: W1, W2, W3.* *Complexity: 7/10 · ~12 files.*
- [ ] **W5 — Student UI.** A renderer for each type, a rich-text renderer with bidi isolation, inputs that follow the language's direction, embedded audio and video players, a sticky shared stimulus, autosave, feedback display, a passage side panel, and a phone layout. *Depends on: W2, W4.* *Complexity: 8/10 · ~25 files.*
- [ ] **W6 — AI grading tier.** Generalize `src/pkg/models/ai_grading.go` to worksheet items. Adds versioned prompts, a grading log, a verdict cache, fail-open behavior on the existing `ai_grading` alert key, and routing to the teacher queue. *Depends on: W1, W3.* *Complexity: 7/10 · ~8 files.*
- [ ] **W7 — Review queue and overrides.** A per-item queue across the class, teacher verdicts, and "promote to accepted answer". Changing a key re-grades existing answers, and points are never removed without confirmation. *Depends on: W4, W6.* *Complexity: 6/10 · ~10 files.*
- [ ] **W8 — Gradebook.** A course-by-worksheet matrix, per-student drill-down, CSV export, and reading-speed history. *Depends on: W4.* *Complexity: 5/10 · ~8 files.*
- [ ] **W9 — Editor core.** The three-pane editor: outline, live canvas built from the student renderers, and inspector. Covers autosave, conflict detection, revision history with restore, soft delete, the publish checklist, and keyboard shortcuts. *Depends on: W2, W4, and the W5 renderers.* *Complexity: 9/10 · ~20 files.*
- [ ] **W9a — Rich-text editing.** A TipTap (ProseMirror) editor that reads and writes the rich-text JSON. Covers language runs with bidi isolation, footnotes, speaker tags, person cues, media embeds, the mark palette, paste cleanup from Word, Logos and Accordance, and mixed-script warnings. *Depends on: W2.* *Complexity: 8/10 · ~12 files. Mixed right-to-left and left-to-right editing is the hardest UI in the project.*
- [ ] **W9b — Item forms and answer tools.** An inspector form for each of the eleven types. Covers the accepted-answer list with its "graded as" preview, "try an answer" against the real grader, "suggest answers" from the AI, and saved item templates. *Depends on: W3, W6, W9.* *Complexity: 8/10 · ~18 files.*
- [ ] **W9c — Quick entry and worksheet templates.** Paste lines of text to create items, using the quick-entry syntax. Worksheet templates with variables cover the weekly a/b/c sheets. Copy a worksheet or a whole set to another course. *Depends on: W9.* *Complexity: 6/10 · ~8 files.*
- [ ] **W9d — Media tools.** Drag-and-drop upload onto any item or the library, trimming clips to start and end times, recording audio in the browser, and picture overlays (circle, arrow, negation sign, person cue). *Depends on: W9, W10.* *Complexity: 6/10 · ~10 files.*
- [ ] **W17 — Professor editing sessions.** Each professor builds one real worksheet from scratch while Titus watches. Every hesitation and workaround goes on a list, and that list sets W9 polish priorities. Repeat after fixes. *Depends on: W9, W9a, W9b.* Not code; the single best test of the editor.
- [ ] **W10 — Shared libraries.** Media resources the professor uploads or links, with drag-and-drop bulk upload and a "missing links" view. Passages that link Glossias stories or hold imported text, with line numbering and cantillation. A character and symbol legend. *Depends on: W1.* *Complexity: 5/10 · ~10 files.*
- [ ] **W11 — Paradigm charts.** The chart model for Hebrew verb charts and, later, Greek paradigms, a generator that builds a chart from a template and verb list, cell storage that accumulates across worksheets, and hint panels from the notes pages. *Depends on: W1, W2, W3.* *Complexity: 7/10 · ~10 files.*
- [ ] **W12 — Importer (Hebrew only, lower priority).** A command-line tool that turns the source `.docx` and PDF into draft worksheets. It reads typed keys from their red text, transcribes handwritten keys, crops images and drafts picture facts, has the model solve each item as a second source, and sets review flags. Drafts post to an admin import endpoint that validates them against W2. *Depends on: W1, W2. It adds its own admin import endpoint.* *Complexity: 8/10 · ~12 files.*
- [ ] **W13 — Golden-set pilot.** Import the worksheets that have keys and score the importer against them. Tune its prompts until it meets the targets in "Pilot". *Depends on: W9, W12.* *Complexity: 5/10 · mostly not code.*
- [ ] **W14 — Full import and professor review.** All 79 worksheets and 38 charts. *Depends on: W13.* Content work, not code.
- [ ] **W15 — Student pilot.** A few students, one or two weeks of worksheets, then fixes. *Depends on: W5, W7, W8, W14 for the weeks being piloted.*
- [ ] **W16 — Greek language pack.** Greek normalizer, font and keyboard notes, paradigm shapes from the Greek samples, and a Greek golden set. *Depends on: W3, W11, and the Greek samples.* *Complexity: 4/10 · ~8 files.*

W1, W2, W3 and W10 can start immediately. The editor (W9–W9d) is the critical path: start W9a as soon as W2 exists, and run W17 as early as the editor can build one worksheet. The importer only saves the Hebrew professor retyping existing content. Greek never uses it, so it can wait until the editor is solid, and the quick-entry paste in W9c covers much of the same ground.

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
| Word completion, numeral frames, two-clause pairs | ~30 | `cloze` | exact |
| Classify a form (ms/fs/mp/fp, vocal or silent shewa, dagesh type) | 41 words | `choice`, one per marked position | exact |
| True/false, multiple choice, pick the picture, pick the description, circle every dual | 41 | `choice` | exact |
| Draw a line from letter to name | 34 pairs | `match` | exact |
| Add vowels, mark the vowel that shows definiteness | ~30 | `choice` (pick the pointed form) | exact |
| Fill missing alef-bet letters, vowel attribute table, metre scan | 6 | `grid` | exact, pattern |
| Verb paradigm charts | 38 charts, 1,941 cells | `grid` from the chart library | exact, consonants |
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
| Vowel points | Students at this level never type vowels. Every Hebrew answer, verb charts included, is graded on consonants. Answers are shown with vowels after grading. Exercises whose whole point is a vowel become pick-the-form `choice` items. Grading with vowels stays in the design for higher levels; see "Mark modes". |
| Hebrew input | Students use their own Hebrew keyboard. No on-screen keyboard. Laptop first; phones should work but are not promised. |
| Beyond paper | The online version adds audio and video beside the pictures. See "Beyond paper". |
| Handwriting and tracing | Stay on paper, shown online as a printable page with a "done" checkbox. |
| Matching | Click to match. |
| Videos and audio | There is no master list. The professor uploads files or pastes links himself, so the media library must make that quick. Watching stays on the honor system. |
| Stories | Stories 01–16 are on Populi and YouTube and can be brought into Glossias. Jonah is a printed comic that students buy. |
| Languages | Hebrew first. Greek next, on the same engine, with samples from its professor shortly. |
| Answer keys | Not secret. Students get the keys today and self-check on trust. The app still withholds an item's key until the student has checked that item, so a recorded score reflects a real attempt. After the check the key is shown. |
| Reporting | A per-student gradebook. |
| Content entry | The editor comes first. The Hebrew professor reviews AI-imported drafts and maintains them there. The Greek professor builds everything there from scratch. |
| Timeline | Within the 2026–27 academic year. |

## Where it lives

The worksheets live inside Glossias, as a second kind of course content next to stories. Courses, sections, roles, Clerk auth, the paywall and entitlements, audio and image storage, migrations, the integration harness, alerting and the AI grading client all carry over unchanged. Worksheets attach to courses through `course_worksheets`, which works exactly like `course_stories` (`00016_course_stories.sql`). One worksheet set can then serve several sections, and the paywall covers worksheets with no new logic. Glossias already handles Greek text, with a per-language font table in `frontend/app/lib/languageFonts.ts`.

The main workbook is built around Stories 01a–16c and then Jonah. Its comprehension questions, grammar finds, line-number finds and retellings all need the story text, which is not on the worksheet pages.

- **Stories 01–16** come into Glossias as stories from Populi and YouTube. Each worksheet's passage then links to its story, including the per-line audio Glossias already stores, and story video and audio items play in the page.
- **Jonah** stays in the printed comic. Only the verses an item must act on appear on screen (open question 5 for the professor).

A standalone app would have to rebuild auth, courses, roster, storage, payments, alerting and the test harness before any worksheet work started.

## Beyond paper

Every place the paper workbook shows a picture can also hold audio or video, and media can sit in prompts, options and shared stimuli.

- **Embedded media.** Videos play in the page instead of opening a new tab: YouTube and Populi links, or uploaded clips. A video can be trimmed to a start and end time, so a question can show only the scene it asks about. When the player reports that a video finished, its `task` checkbox ticks itself. The student can still tick it by hand, keeping the honor system.
- **Audio anywhere.** Rich text can carry an audio clip: a word's pronunciation, a story line, a dialogue read aloud, the "Verb Answers" recording. Story passages linked to Glossias reuse its per-line audio.
- **Listening items.** The existing types cover listening exercises with no new code. A `response` with an audio prompt is a dictation or a listening question. A `choice` with audio options or an audio prompt is "pick the picture you hear". A `cloze` can play the dialogue before the student fills the verb.
- **Pictures that move.** A picture prompt can be a short looping clip, which makes actions and directions clearer than arrows on paper.
- **Later, if wanted.** Recording a student reading aloud for the speed-read items needs microphone capture and storage. It fits the `duration` type but is not in this plan.

## Languages

A course has one target language. The language pack supplies everything language-specific, and item types never branch on language.

| Part of the pack | Hebrew | Greek |
|---|---|---|
| Direction and font | right to left; the existing Hebrew font | left to right; the existing Greek font |
| Normalizer | removes vowels, accents and maqaf; see "Normalization" | removes accents and breathings, folds final sigma; see "Normalization" |
| Marks that can be graded | vowel points, dagesh, shin and sin dots | accents, breathings, iota subscript, diaeresis |
| Default mark mode | `letters` | `letters` until the Greek professor says otherwise |
| Chart shapes | qatal, yiqtol, qotel person grids | taken from the Greek samples: conjugations, declensions, principal parts |
| AI grading notes | Biblical Hebrew, the course's terminology | Koine Greek, the course's terminology |

Rich text, the editor and the importer treat the target language and English the same way regardless of which language it is.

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
| `answer_key` | JSON validated against the type's key schema. Sent to a student only after they have checked that item. Keys aren't secret, since students already get them on paper, but this keeps scores meaningful. The key has its own column so it is never sent by accident. |
| `points` | The workbook's "(1 pt)". Zero for instructions. |
| `grading` | `auto`, `auto_then_ai`, `ai`, `teacher`, `completion`, or `none`. Each type declares which modes it allows. |
| `review_flags` | Set by the importer and cleared in the editor, for example `keys_disagree`, `low_confidence`, `crop_check`, `media_missing_url`, `source_typo`. A worksheet can't be published while any flag remains. |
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

Target-language runs render with the language pack's direction, `lang` attribute and font, for example `dir="rtl" lang="he"` for Hebrew. Because it is data, the importer, the editor and the AI grader all read the same structure.

### Shared libraries

These are defined once per course and referenced from items, so fixing one fixes every use.

- **Media.** Videos, audio, images, flashcard decks and readings. Each has a name, a kind (`youtube`, `populi`, `video`, `audio`, `image`, `flashcards`, `reading`, `link`, `glossias_story`) and either an uploaded file or a URL. Examples: "Puppet Story 01a", "Story 01a Audio (with text)", "07a Verb Answers", "Logos Demo 11", "Chapter 07.1: 91–95". The inventory found about 15 naming patterns and roughly 600 references. There is no master list, so the professor fills these himself:
  - The importer creates every named resource with no file or link yet.
  - The "missing media" view lists them in course order.
  - Dropping a batch of files onto it matches each file to a resource by name, so "07a Verb Answers.mp3" fills "07a Verb Answers".
  - Pasting a YouTube or Populi link fills one resource and every worksheet that uses it.
  - Uploaded audio and images use the existing Supabase buckets. Large videos should stay on YouTube or Populi.
- **Passages.** A passage is a story or Jonah section with numbered lines. For Stories 01–16 it points at the Glossias story. For Jonah it holds only the verses items need, numbered to match the comic. It can show or hide vowels and cantillation, and keeps the printed line numbering, including Hebrew-letter numbering. Items show the passage in a side panel, and `select` items act on it.
- **Charts.** The 38 Hebrew verb charts, and later the Greek paradigms; see the `grid` type and "Paradigm charts" below.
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
- `language`: `target` (the course's language), `en`, `translit` or `number`. Sets direction, font and normalization.
- `size`: `word`, `phrase`, `sentence` or `paragraph`.
- `answer_shape`: `single`, or `set` for order-free multi-answers ("find the five vayyiqtol forms", a list of verse references), with `slots` for the number of inputs.
- `timer_seconds`: for "write for 5 minutes". The timer is advisory and never throws away text.
- `required_words`: lexemes a composition must use ("at least 2 of these 5"), with the count needed.

Answer key:

- `accepted`: answers that count as correct, written with full vowels or accents. That form is what students see after grading; grading compares them under the item's mark mode.
- `aliases`: extra spellings for English and transliteration, for example aleph and alef, or tsade and tsadi.
- `tolerance`: for numbers, such as Logos counts that depend on how the search was run.
- `reference`: a model answer for AI and teacher grading.
- `rubric`: plain-language grading notes.
- `marks`: see "Mark modes".

Grading: `auto`, `auto_then_ai`, `ai`, `teacher` or `completion`. For sets, the key says whether credit is all-or-nothing or proportional, and how many must match ("2 of 3 pausal forms").

### 5. `cloze`

A rich-text line with blanks inside it. Covers:

- The 137 dialogue verb fills, with a grey speaker tag on the question and on the answer frame. The blank can sit at the start, middle or end, and some frames are negated.
- Word completion ("write the missing letters").
- Numeral frames ("__ שְׁנֵי").
- Two-clause picture items joined by a printed וְגַם.

Config: the text, with blanks marked by id and an optional width. Answer key: accepted answers and a mark mode for each blank. Grading: `auto` per blank. Item points are split across blanks, or the item scores all-or-nothing as the key specifies; the workbook has three dialogue items with two blanks worth one point together. `auto_then_ai` is available for clozes whose second clause must agree with the first.

### 6. `choice`

Pick one or several options. Covers:

- True/false. The workbook's `{אֱמֶת\שֶׁקֶר}` brace becomes a two-option toggle in front of the statement.
- Multiple choice with Hebrew options א–ד.
- Choose the picture for a phrase. Options can be images.
- Choose the phrase for a picture. The image keeps any circle drawn on the relevant detail.
- Circle every word that has a dual ending. Multi-select laid out as a grid.
- Classify a marked position in a word (ms/fs/mp/fp, vocal or silent shewa, which dagesh). The word is shown with the target mark highlighted, one choice per mark.
- Pick the pointed form, for every exercise whose point is a vowel. "Add a different long vowel to each aleph" and "indicate the vowel under the preposition" become this. In 4.3 the student types the consonants and picks definite or indefinite.

Config: prompt, options (text, image, audio or video), single or multi, layout, and whether to shuffle. Answer key: the correct option or options. Grading: `auto`.

### 7. `match`

Two or three columns paired by clicking. The three-column version covers the sound → name → symbol chain. Config: the columns, whether each is shuffled, and an optional "also write the letter" follow-up, which becomes a `response` in the same group. Answer key: the pairs or chains. Grading: `auto`, per pair.

### 8. `grid`

A table where each cell is given, blank or disabled. Covers the alef-bet sequence fill, the vowel attribute table (a different subset of cells is given in each row), the 91-syllable transliteration drill, the metre-scan row ("3+2" per bicolon, with a pattern check), and the verb charts.

Config: column headers, row headers, the cell map, an optional per-cell input pattern, and an optional reference panel. A blank cell can be a dropdown instead of a text box; the vowel attribute table's symbol column uses this, since students don't type vowels. For verb charts the config is `chart_ref`: a chart id and the rows this item covers. Answer key: accepted answers per blank cell, with a mark mode. Grading: `auto` per cell. Points are spread across blank cells and rounded to the item total.

### 9. `select`

Select words or lines in a passage or a given text. Covers:

- "Find the line number". The student clicks the line instead of typing a number, which removes numbering mismatches.
- "Find the words marked by zaqef qaton and etnahta". The passage shows its cantillation.
- "Circle the guttural letters".
- The poetry scavenger hunt in 28.1. Each selection is tagged with a feature label, such as metaphor or refrain, shown in its own color. This replaces the suggested colored pencils. The key answers by line ("between lines 1 & 2", "'to your holy temple' in lines 6 & 11"), so the poem is shown as its 14 numbered bicola and a selection matches when it falls on the keyed lines.

Config: the target passage or text, the selection unit (letter, word or line), the labels on offer, and min/max selections. Answer key: correct selections per label, or a rubric when many selections can be right. Grading: `auto` where a key fixes the answer, otherwise `ai` or `teacher`.

### 10. `print`

A page or region of the original workbook to print and complete on paper, such as alphabet tracing and handwriting practice. The config holds one or more images or a PDF plus instructions. The student ticks "done". Grading is `completion`.

### 11. `group`

A container with a shared stimulus and child items. Covers:

- A picture shared by the two questions in a row.
- A scene strip shared by eight questions. The stimulus stays on screen while the student scrolls.
- A passage with its questions.
- A legend that applies to a whole page.
- The scavenger hunt's credit rule: full marks for any seven of the nine features in the current key.

Config: shared rich text, image, passage, legend and layout. Scoring is `sum` (the default), `best_k` with k, or `all_or_nothing`. Children can be any other type, one level deep.

### Picture facts and person cues

Each picture carries a short text description of what matters for grading: who is shown, who holds what, which objects have arrows, whether the negation circle is present, one panel or two. The importer drafts it with a vision model and the professor checks it. It serves two purposes. It is the image's alt text for screen readers, and it is what the AI grader reads, so grading doesn't rely on the model reinterpreting the drawing each time.

Person cues are a small enum on `response`, `cloze` and `group`: 1cs, 2ms, 3fp and so on. They render as the workbook's hand icon with a text label, since the first- and second-person icons are easy to confuse. "Answer as if you are the person addressed" is a flag the grader sees as well.

### Mark modes

Every target-language answer key has a `marks` mode. "Marks" means Hebrew vowel points and dots, or Greek accents and breathings.

| Mode | Rule | Use |
|---|---|---|
| `letters` (default) | All marks are removed from both sides before comparing. | Everything in this Hebrew course, verb charts included. |
| `key_marks` | Letters must match, and every mark written in the key must appear on the same letter of the answer. Extra marks are ignored. | Higher levels that grade one mark, such as a preposition's vowel. The key is written with only the marks that matter. |
| `exact` | Letters and all marks must match after normalization. | Higher-level paradigm charts, or Greek accents if the Greek professor wants them graded. |

The two stricter modes ship with the grader and its tests so a later course can switch them on per item. No item in this Hebrew course uses them, so the student UI needs no vowel palette now. A course that needs one adds a small mark palette to the input.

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

**Keys.** The "07 Verb Answers" and "08 Verb Answers" documents are complete, fully pointed charts typed in Word, so chart keys import as text with no AI. Students see the pointed forms after grading. Grading compares consonants, which means אתה and את forms that share consonants (מָצָאתָ, מָצָאת) both accept מצאת.

The editor can also generate a chart from a template and a verb list. The model drafts the answer cells, they are checked against the template's vowel pattern, and the professor reviews them like any other key.

## Grading

### Normalization

Each language pack has one normalizer, written in Go with a TypeScript port, both tested against the same fixture file.

**Hebrew:**

1. Apply Unicode NFC. This also puts combining marks in a fixed order, so dagesh-then-vowel and vowel-then-dagesh compare equal. Fold presentation forms (U+FB1D–U+FB4F) to base letters plus marks.
2. Remove cantillation (U+0591–U+05AF), meteg (U+05BD) and the stress marks the charts print, such as oleh.
3. Treat qamets qatan (U+05C7) as qamets, and holem haser for vav (U+05BA) as holem.
4. In `consonants` mode, also remove all vowel points and the dagesh, shin and sin dots: U+05B0–U+05BC, U+05BF, U+05C1, U+05C2, U+05C4, U+05C5.
5. Treat maqaf (U+05BE) and hyphens as a space.
6. Remove punctuation: sof pasuq, geresh, gershayim, quotes, and ? . , ! and the like.
7. Collapse whitespace and trim.
8. Keep final letters (ך ם ן ף ץ) distinct by default. A course setting can accept a final-form slip with a note, since that is a week-1 teaching point.

**Greek:**

1. Apply Unicode NFD so every accent and breathing becomes a separate combining mark.
2. In `letters` mode, remove the combining marks: acute, grave, circumflex (U+0301, U+0300, U+0342), smooth and rough breathing (U+0313, U+0314), diaeresis (U+0308), iota subscript (U+0345), and macron and breve. Coronis and apostrophe are treated as elision marks and kept as one character.
3. Lower-case, and fold final sigma (ς) and lunate sigma (ϲ) to σ.
4. Remove punctuation: Greek question mark (U+037E), ano teleia (U+0387, U+00B7), and Latin punctuation.
5. Collapse whitespace, trim, and recompose with NFC before storing.

English and transliteration answers are lower-cased and trimmed, punctuation is removed, and aliases are applied. Transliteration accepts the alternates that dagesh creates (b/v, p/f, k/kh).

### Pipeline

1. **Exact match.** Normalize per the item's mark mode and compare with each accepted answer. A match is correct.
2. **Verdict cache.** If the same normalized answer to the same item already has a verdict, reuse it. Many students give identical answers, so this removes most repeat AI calls.
3. **AI judgement** for `auto_then_ai` and `ai` items. The model receives the prompt, picture facts, person cue, passage lines, accepted answers, reference answer, rubric and the student's answer. It returns `correct`, `partially_correct` or `incorrect`, a confidence, and one sentence of feedback. It exists mainly for word-order and wording variation, which the professor's keys show he accepts.
4. **Teacher queue.** Everything the AI marks partial or low-confidence goes here. So does every `teacher` item and every answer a student disputes. The queue groups answers by item, so the professor grades one question across the whole class at once.
5. **Override and learning.** A teacher verdict always wins and is stored next to the automatic ones. Accepting an answer can add it to `accepted`, which re-grades everyone who gave it.

The AI tier reuses the Produce grading client in `src/pkg/models/ai_grading.go`. That means the same SDK client and model setting, versioned prompts in a table like `produce_grading_prompts`, and a log like `produce_grading_log` with token counts. It is fail-open on the `ai_grading` alert key. During an outage answers wait as "pending" for the teacher rather than failing the student.

### Points

Item points come from the workbook. `completion` items earn full points when ticked. `cloze`, `grid`, `match` and set answers earn points in proportion or all-or-nothing, as the key specifies. `group` applies its scoring rule. The worksheet score is the sum. Feedback timing and checks per item are worksheet settings with course defaults. The default gives each item one check, after which the key is shown, matching today's paper self-check. A worksheet can allow more checks before the key appears.

## Student experience

- **Course page.** Worksheets listed by week, each showing its status (not started, in progress, submitted, graded) and score.
- **Worksheet page.** Items in workbook order. Answers autosave as the student types, so closing the laptop loses nothing.
- **Target-language inputs.** Direction and `lang` from the language pack, spellcheck off, and a "no vowels needed" hint for Hebrew.
- **Passage panel.** Opens beside the questions on desktop and as a sheet on phones, with line numbers, an option to show or hide vowels, and line audio for Glossias stories.
- **Media.** Videos and audio play in the page, trimmed to the part an item needs. A video that plays to the end ticks its checkbox.
- **Feedback.** After grading, each item shows whether it was right, the pointed answer, and any AI or teacher comment.
- **Progress.** A reading-speed chart and running totals.
- **Phone.** A single column. Grids and charts scroll sideways inside their own box; the page itself never does.

## Teacher experience

- **Gradebook.** Students down the side, worksheets across the top, points in each cell and totals at the end. Clicking a cell shows that student's answers. Exports to CSV.
- **Review queue.** Pending answers grouped by item, each with an accept, reject or partial verdict, optional feedback, and "add as accepted answer".
- **Editor.** See "Editor" below.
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
| Inspector (right) | Settings for the selected item: type, points, grading mode, accepted answers, mark mode, media, passage, and person cue. |

A toolbar holds **Preview as student**, which hides all editing controls, **Try it**, **History** and **Publish**. Because the canvas uses the student renderers, the editor and the student view can't drift apart.

### Adding items

- **Insert menu** with plain names instead of type ids: Instructions, Checkbox task, Reading time, Short answer, Fill in the blanks, Multiple choice, Matching, Table or chart, Pick from passage, Printable page, Group with shared picture.
- **Item templates.** Any finished item can be saved as a template. The workbook's common shapes ship as starting templates: dialogue verb fill, story comprehension question, speed-read, watch video, true/false. Templates are per course, so Greek gets its own.
- **Keyboard.** Typing `/` opens the insert menu. Enter at the end of an item adds another of the same kind. Ctrl+D duplicates and Alt+↑/↓ moves an item. Ctrl+Z undoes across the whole worksheet.
- **Quick entry.** Paste several lines and each becomes an item. Its small syntax is below.
- **Worksheet templates.** Each main-workbook week repeats three sheet shapes. A template holds the shared skeleton with variables such as `{story}`, `{chapter}`, `{cards}` and `{lecture}`. Making "Worksheet 8.1" from the "a" template with story `02a` fills in "Watch Puppet Story 02a", "Story 02a Audio", the flashcard range and the media links. The professor then only writes that week's questions. Greek can define its own templates the same way.
- **Copy.** Copy items between worksheets, copy a whole worksheet, or copy a course's set to next term's course.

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

Answers can also be pasted as a second block in the same order. That suits a key typed separately from the questions. Paste cleanup applies to all of it (see below).

### Answer tools

- **Accepted answers** are a list with "+ alternative". Beside each one the inspector shows **graded as**: the normalized form the grader compares, such as מצאת for מָצָאתָ. That makes consonant-only matching visible. It warns when two answers normalize to the same thing, or when an answer contains no target-language letters.
- **Try an answer.** Type what a student might write and see the verdict from the real grader: exact match, the AI tier's verdict and feedback, or "goes to the teacher queue". AI tries are logged as previews and never touch the verdict cache.
- **Suggest answers.** The AI drafts accepted answers and likely alternatives, such as other word orders, from the prompt, picture facts and passage. The professor ticks the ones to keep. The same button drafts picture facts for a new image.
- **Mark mode** appears only when the course's level enables stricter modes, so the Hebrew course never shows it.

### Typing Hebrew and Greek

Professors type keys and prompts with full vowels or accents, and they mix them with English. That is the hardest part of the UI to get right.

- **Language runs.** The rich-text editor (TipTap, built on ProseMirror, which stores JSON and fits the rich-text model) tags each run as target language or English. Typing with a Hebrew keyboard starts a Hebrew run automatically. Each run renders with bidi isolation, so punctuation and numbers land where the professor expects. Separate fields exist where the workbook separates them, such as a prompt and its answer frame, so most items never mix directions inside one field.
- **Mark palette.** A small row of buttons inserts vowel points and dagesh for Hebrew, or accents, breathings and iota subscript for Greek. It is for professors whose keyboard lacks them; students never need it in this course.
- **Paste cleanup.** Text pasted from Word, Logos, Accordance or a PDF is normalized to NFC. Invisible direction marks (LRM, RLM, embeddings) and stray formatting are removed, and Hebrew presentation forms are folded. Word's red text is kept as "answer" so a pasted key lands in the answer fields.
- **Mixed-script warnings.** A word that mixes alphabets is underlined. Greek ο next to a Latin o, or a Latin v standing in for ν, looks right and silently breaks grading.

### Media tools

- Drop an image, audio file or video onto any item, option or group. It uploads and attaches in one step, and also lands in the media library.
- Paste a YouTube or Populi link to embed it. A scrubber sets start and end times so an item can show one scene.
- **Record audio** in the browser, for a pronunciation or a read-aloud prompt, without leaving the editor.
- **Picture overlays.** Stamp a circle, arrow, negation sign or person-cue hand onto a picture. Overlays are stored as data on top of the image, so they stay editable and the same drawing can be reused with different marks. This replaces the Word layering the paper workbook relies on, which matters most for Greek worksheets built from scratch.

### Charts

The chart builder works like a small spreadsheet. Paste a table from Word or Excel and it becomes a grid. Click cells to mark them given, blank or not applicable. Pick a shape preset, such as Hebrew qatal or a Greek conjugation, to fill the headers, or define custom headers. Answer cells take a pasted key table in one step.

### Safety

- **Autosave** after every change, with a small "saved" indicator. There is no save button.
- **History.** Every save is a revision. History lists them by time and editor, shows what changed, and restores any of them.
- **Two editors at once.** Each save carries the version it started from. If someone else saved in between, the editor shows who and what changed, and offers to reload or keep both edits where they don't overlap. Live co-editing isn't needed.
- **Editing a published worksheet.** A banner shows how many students have started it. Changing a key re-grades automatically (see "Teacher experience"). Deleting an item that has answers hides it from students but keeps it for the gradebook (soft delete).
- **Publish checklist.** It lists errors that block publishing: an auto-graded item with no key, a media reference with no file or link, a group with no children. It also lists warnings that don't block: point total differs from `expected_points`, a picture with no picture facts, mixed-script words, unresolved import flags.

### Permissions

Course admins edit worksheets in their own courses, and super admins edit everything. These are Glossias's existing `course_admin` and `super_admin` roles. Students never see drafts.

### How the editor gets tested

- **Component tests** for every inspector form and the quick-entry parser, using the shared fixtures from W2.
- **End-to-end tests** in Playwright, with Chromium already installed in the dev container. They build one worksheet of every item type from an empty course, preview it as a student, answer it, and check the grades.
- **Professor sessions** (task W17). These matter more than any automated test. Each professor builds a real worksheet from scratch while Titus watches. The first Greek worksheet is the real acceptance test of the editor.

## Importer

The importer is a command-line tool in `scripts/worksheet_import/` that Titus runs. It is not part of the app. It posts drafts to an admin endpoint that validates them against the registry schemas, so the backend never parses Word or PDF files.

1. **Inputs.** The current `.docx` for each worksheet, both blank and key, supplies the exact text with vowels and the embedded images. The PDF render supplies layout and crops. The keys show the 2022 PDFs are out of date in places, so the newest Word files win (open question 1 for Titus).
2. **Split.** Worksheet boundaries come from the headings: the boxed `1.1` in the Picture Workbook and `Worksheet 7.1 (Story 01a)` in the main workbook. Charts and notes pages come from the appendix titles.
3. **Draft items.** A model reads each worksheet's text and page images and returns items in the registry schema. Output that fails validation is retried once, then becomes an `instruction` flagged `low_confidence`.
4. **Images.** Each picture item uses the PDF page cropped to the item's region at high resolution. This keeps Word's layered pictures, hand icons, arrows and circles exactly as printed. Picture facts are drafted from the crop.
5. **Answer keys come in two forms:**
   - **Typed keys (weeks 7–28 and the chart keys).** These are the worksheet's own Word document with the answers in red. The importer reads the red text runs and maps each one to its blank, true/false brace or chart cell. No AI is needed, so these keys are exact.
   - **Handwritten keys (weeks 1–6).** These are scans of the printed page, some rotated sideways. The importer straightens each page, and a vision model transcribes the answers against the item list.
   Separately, the model solves every item itself. Items where both sources agree are marked as agreeing. Disagreements and items with only one source get `keys_disagree`. Compositions, retellings and essays have no fixed key. Where the key gives a model answer, as 26.3 does for its Logos question, that answer becomes the AI grader's reference.
6. **Media and passages.** Every named resource becomes a library entry, empty until the professor fills it. Passage references link to Glossias stories.
7. **Source typos.** Known slips are corrected and flagged `source_typo` for the professor to confirm. The inventory found about 30, listed in the appendix below.

## Pilot

The golden set is every worksheet with a key in hand:

| Key form | Worksheets |
|---|---|
| Handwritten scans | 1.1, 2.1, 3.1, 4.3, 5.1, 5.3, 6.1 |
| Typed, answers in red | 7.2, 7.3, 19.1, 26.3, 28.1 |
| Typed chart keys | 07 Verb Answers (qatal, qotel), 08 Verb Answers (qatal, participle) |

The importer runs on these first, and these are measured:

| Measure | Target before the full import |
|---|---|
| Items with the right type and structure, needing no structural edit | 95% |
| Typed-key answers mapped to the right blank | 100% |
| Handwritten-key answers transcribed correctly | 95% |
| Auto-gradable items where the model's own answer matches the key | 90% |
| Professor review time per worksheet | 30 minutes or less |

If a target is missed, the importer's prompts get tuned and the pilot runs again. If review time stays above 30 minutes, plan content for the slower pace in the original estimate. A yiqtol chart key, such as "11 Verb Answers", would add the third chart shape to the set.

## Data model

New tables, as goose migrations after `00019`. Names follow the existing schema.

```sql
CREATE TABLE media_resources (
    media_id    SERIAL PRIMARY KEY,
    course_id   INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    name        TEXT NOT NULL,                -- "Puppet Story 01a"
    kind        TEXT NOT NULL,
    url         TEXT,                         -- YouTube, Populi or other link
    bucket      TEXT,                         -- uploaded file, same pattern as audio_files.go
    file_path   TEXT,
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
    language_code     TEXT NOT NULL,           -- "he", "grc"; picks the language pack
    passage_id        INTEGER REFERENCES passages (passage_id) ON DELETE SET NULL,
    expected_points   NUMERIC,
    status            TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    settings          JSONB NOT NULL DEFAULT '{}',
    version           INTEGER NOT NULL DEFAULT 1, -- bumped on every save; detects editing conflicts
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
    review_flags    TEXT[] NOT NULL DEFAULT '{}',
    deleted_at      TIMESTAMPTZ                -- soft delete once students have answered
);

CREATE TABLE worksheet_templates (            -- worksheet skeletons with {variables}, and saved item templates
    template_id  SERIAL PRIMARY KEY,
    course_id    INTEGER NOT NULL REFERENCES courses (course_id) ON DELETE CASCADE,
    kind         TEXT NOT NULL CHECK (kind IN ('worksheet', 'item')),
    name         TEXT NOT NULL,
    body         JSONB NOT NULL,
    UNIQUE (course_id, kind, name)
);

CREATE TABLE worksheet_revisions (            -- snapshot on every editor save
    revision_id     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    worksheet_id    INTEGER NOT NULL REFERENCES worksheets (worksheet_id) ON DELETE CASCADE,
    snapshot        JSONB NOT NULL,
    saved_by        TEXT REFERENCES users (user_id) ON DELETE SET NULL,
    saved_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE paradigm_charts (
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
    chart_id    INTEGER NOT NULL REFERENCES paradigm_charts (chart_id) ON DELETE CASCADE,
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
