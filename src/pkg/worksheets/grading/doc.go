// Package grading holds the worksheet module's pure grading functions: text
// normalization per language pack, answer matching with slip detection, set
// matching, numeric ranges, input patterns, and one auto-grader per item type
// (WORKSHEETS.md, task W3).
//
// Nothing here touches the database, the network or the clock. The same logic
// is ported to TypeScript in frontend/app/lib/worksheets/grading, and both
// implementations run the shared fixtures in testdata/. Change one, change
// both, and add a fixture that pins the change.
//
// # Grader contract
//
// Grade takes an Item (type, points, grading mode, effective language and
// graded marks, plus the raw config and answer_key JSON) and the student's raw
// response JSON. It reads only the config and key fields it needs and ignores
// the rest, so W2's schemas can add fields freely. The field names it does
// read are listed per type in WORKSHEETS.md under "Grader contract".
//
// The caller resolves two things before calling Grade:
//   - Item.Language is the worksheet's target language ("he", "grc").
//   - Item.GradedMarks is the item's override if set, else the worksheet's
//     setting. EffectiveGradedMarks does this.
//
// For grid items that reference a paradigm chart, the caller expands the
// chart's rows into config.cells and answer_key.cells first.
package grading
