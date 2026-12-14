# Pages, drill mode and the attempt log

Draft, December 14 2026. This spec covers what the Greek professor's sketches need and the decisions Titus made in response. It says **what** to build and leaves **how** to the implementer. Where it names a table, column or setting, treat the name as a suggestion and the behavior as the requirement. It extends `WORKSHEETS.md`. Add a task line there when work starts.

The sketches are in `docs/worksheets/greek-sketches/`:

- `sketch-1-select-all-and-cloze.jpg`: "choose all the Greek expressions that correspond to the picture", and two fill-in-the-blank picture items (dropdown or typed).
- `sketch-2-pick-picture-and-answer.jpg`: "choose the picture that matches the Greek expression" (2×2 picture grid with an audio prompt), and "Ποῦ ἐστιν ὁ ἵππος;" answered by picking a sentence.

Every picture in the sketches may be a still image or a moving one (a short clip or video).

## What already works

The media pieces exist, so this work is mostly about flow and behavior, not storage.

- **Media:** the media library and uploads, `MediaClip` (image, audio, video, YouTube, trimming, overlays).
- **Choice options:** options that carry an image, audio or video.
- **Shared pictures:** a group's shared picture.
- **Media in text:** media nodes in rich text.

Each sketch is already expressible as an item:

- Choice: `multi` with an image prompt; grid layout with image options and an audio prompt; single choice with sentence options.
- Cloze: a blank in a sentence under a picture.

The pieces below are what is missing.

## 1. Sections become pages

The current `section` item becomes a **page**. A page starts at its heading and runs until the next page. A worksheet with no page items is a single page.

- **Fields:** a page keeps title, kind and intro, and gains an optional **mode** that overrides the worksheet's default.
- **Editor:** the professor can add, edit, reorder and delete pages in the editor. Titus reports that sections can't be added in the professor view today, but `insertMenu` in `frontend/app/lib/worksheets/editor.ts` lists "Section heading". Check whether it is broken or just hard to find, and fix whichever it is. Pages need to be obvious in the item list, because they now change how the student moves through the sheet.
- **Rewrite in place:** the rename may change stored data, schemas, generated types, the importer and fixtures. Rewrite rather than alias. Nothing outside dev depends on `section`.

### Page modes

There is a worksheet-level default page mode, and each page can override it.

| Mode | Student experience |
|---|---|
| `scroll` | Today's behavior. All pages appear on one long screen, each under its heading. |
| `paged` | One page per screen, with Back and Next. The progress display shows which page the student is on. |
| `drill` | The professor's sketches. See below. |

One worksheet can mix modes, for example a scrolled "learn" page followed by two drill blocks.

### Drill mode

1. **Directions screen.** The page's intro (the English directions) appears alone on an otherwise blank screen, with a button to start. It shows once per block. After that the student sees only Greek prompts.
2. **One item per screen.** The prompt audio, if any, plays automatically when the item appears, and a button replays it. Clicking Start on the directions screen counts as the user interaction browsers require before autoplay.
3. **Immediate judgment, per part.** Each click on an option, each dropdown pick and each Enter in a typed blank is judged on the spot:
   - **Correct:** the option or blank turns green and its audio plays. That is the option's own audio, or for a blank the item's answer audio.
   - **Incorrect:** it turns red and plays no sound.
   - **Picture options:** the border turns green or red. On a correct pick, the prompt audio plays again before the next item appears.
4. **Gated advance.** The student moves to the next item only when every correct part has been found. For "choose all" items, that means every correct option is selected. Wrong picks don't block finishing, but they are recorded.
5. **Reveal after N misses.** After N wrong attempts on a part, the answer is shown in place, so a stuck student can go on.
   - N is a worksheet setting with a default of **5**. A per-item override is optional.
   - A revealed part never scores, under any scoring mode.
   - Revealing should still make the student engage with the answer, for example by entering or clicking it to continue. Leave the exact behavior to UX judgment.
6. **End of block.** After the last item, go to the next page, or to the worksheet's normal end and submit state.

These behaviors need authoring support in the editor:

- An audio clip for each option, possibly already covered by `audio_media_id`.
- An answer audio for each typed or dropdown blank.
- Dropdown blanks in `cloze`. The second sketch says "dropdown menu or typing options". Check whether cloze supports a dropdown blank today. `grid` cells do.

Drill mode replaces per-item check limits on its pages: there the student retries until right or revealed. `scroll` and `paged` keep the existing feedback and check settings.

### Scoring

There is a new worksheet setting for drill scoring:

- **First-try correctness** (default). A part earns credit only if the student's first attempt on it was correct.
- **Completion.** Finishing the item earns full credit, whatever the misses. Revealed parts still earn nothing.

For "choose all" items, a part is an option. Points split across parts as they do today, or all-or-nothing where the key says so. First-try means each correct option was picked before any wrong one, or per option. The implementer should choose one rule, write it down, and put it in the professor-facing help text.

The gradebook, the student's results and the CSV export use whichever mode the worksheet is set to.

## 2. Attempt log

Every judged answer is recorded: each click, pick and Enter in drills, and each check or submit grade elsewhere. The log has to serve two audiences.

- **Students and current state** (the gradebook, the student view, the review queue) keep reading one current-state row per student, item and part. Building state from the log on every read is not acceptable under the query budgets.
- **Professors** can see:
  - every attempt one student made on one worksheet, in order, with times;
  - first-try correctness for each item across a class;
  - which wrong options (distractors) students chose, and how often;
  - attempts until correct, and reveals.

Recommended shape, which the implementer may change if they keep the behavior:

- **Current-state row:** keep `worksheet_responses` as the current state and add an attempt count (replacing `checks_used`), a first-try-correct flag and a revealed flag.
- **New attempt table:** add an append-only attempts table with a row per judged answer. It records user, worksheet, item, part, an attempt number for that part, the value answered, the verdict and points, how long since the item appeared (sent by the client, nullable), and the time.
- **Foreign keys** follow the existing worksheet integrity rules.
- **Indexes:** one for "one student's attempts on a worksheet" and one for "all attempts on an item and part".
- **Writes:** recording an attempt and updating the current state should cost one statement per attempt, so a drill click stays within the query budget.
- **Events audit:** `worksheet_events` keeps the audit of grading actions (submit, AI grade, teacher grade, regrade, dispute). Its `check` rows move to the attempt log.
- **Expected volume:** roughly 300k rows a year. It needs no partitioning or retention job.

**Professor-facing views.** At minimum:
- the per-student attempt history, reachable from the gradebook or the review page;
- per-item first-try rate and distractor counts on the worksheet.

Their layout is the implementer's call.

## 3. Database changes: rewrite, don't migrate

The worksheet module has only run in dev. The implementer may **rewrite migrations 00020–00023 in place**, for example by folding them into one clean worksheet migration, instead of adding a new one. Integration seed data, the query baseline and the integration tests must be updated to match.

Titus applies the change to his local Supabase by hand. Don't write a migration that drops tables. When the migrations are final, give him:

1. The exact `psql` command that drops every worksheet table and deletes the `goose_db_version` rows for the rewritten versions, all in one transaction.
2. A warning that this also drops `worksheet_grading_prompts`, with a command to export it first if he has edited the prompt.
3. The steps after the drop: restart the backend so the migrations reapply, then re-import the worksheets (name the command or page).

## Out of scope

- Recording students' speech.
- Changes to stories.
- Any media storage beyond what exists.

## Done when

- **Greek sketches:** each of the four exercises in the Greek sketches can be built in the editor without code changes, and plays in drill mode as described.
- **Hebrew sheets:** existing Hebrew worksheets play as before in `scroll` mode after re-import.
- **Settings:** page mode (worksheet default and per page), drill scoring and reveal-after-N are editable in the worksheet settings.
- **Records:** the attempt log records every judged answer, and the professor can see one student's attempts and one item's distractor counts.
- **Checks:** backend and frontend checks, `make test-integration` and the query baseline pass.
