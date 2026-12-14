/* eslint-disable */
// Generated from schemas/worksheets. Do not edit.

export type WorksheetItemType =
  | "instruction"
  | "task"
  | "duration"
  | "response"
  | "cloze"
  | "choice"
  | "match"
  | "grid"
  | "select"
  | "print"
  | "group"
  | "section";

export namespace ChartAnswerKey {
  export interface ParadigmChartAnswerKey {
    cells: {
      [k: string]: {
        /**
         * @minItems 1
         */
        accepted: [string, ...string[]];
      };
    };
  }
}
export namespace ChartDefinition {
  export type Id = string;
  export type Row = {
    id: Id;
    lexeme?: string;
    gloss?: string;
    root?: string;
    state: "fill" | "given" | "not_applicable";
    given_col?: Id;
    asterisk?: boolean;
  } & {
    id: Id;
    lexeme?: string;
    gloss?: string;
    root?: string;
    state: "fill" | "given" | "not_applicable";
    given_col?: Id;
    asterisk?: boolean;
  };

  export interface ParadigmChartDefinition {
    shape: "qatal" | "yiqtol" | "qotel" | "custom";
    /**
     * @minItems 1
     */
    columns: [Column, ...Column[]];
    /**
     * @minItems 1
     */
    rows: [Row, ...Row[]];
    cells?: {
      [k: string]: Cell;
    };
    panels?: Panel[];
    hints?: Hint[];
  }
  export interface Column {
    id: Id;
    label: WorksheetRichText;
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
  export interface Cell {
    state?: "given" | "blank" | "disabled";
    text?: string;
  }
  export interface Panel {
    id: Id;
    kind: "vowel_template" | "model" | "infinitive" | "custom";
    body: WorksheetRichText;
  }
  export interface Hint {
    id: Id;
    rows?: Id[];
    show?: "always" | "after_grading";
    body: WorksheetRichText;
    link?: {
      chart_key: string;
      label?: string;
    };
  }
}
export namespace ChoiceAnswerKey {
  export interface ChoiceAnswerKey {
    /**
     * @minItems 1
     */
    correct: [string, ...string[]];
    credit?: "proportional" | "all_or_nothing";
  }
}
export namespace ChoiceConfig {
  export interface ChoiceConfig {
    prompt: WorksheetRichText;
    /**
     * @minItems 2
     */
    options: [
      {
        id: string;
        content?: WorksheetRichText;
        image_media_id?: number;
        audio_media_id?: number;
        video_media_id?: number;
      },
      {
        id: string;
        content?: WorksheetRichText;
        image_media_id?: number;
        audio_media_id?: number;
        video_media_id?: number;
      },
      ...{
        id: string;
        content?: WorksheetRichText;
        image_media_id?: number;
        audio_media_id?: number;
        video_media_id?: number;
      }[],
    ];
    multi: boolean;
    layout?: "list" | "toggle" | "grid";
    shuffle?: boolean;
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace ClozeAnswerKey {
  export interface ClozeAnswerKey {
    credit?: "all_or_nothing" | "proportional";
    blanks: {
      [k: string]: {
        /**
         * @minItems 1
         */
        accepted: [string, ...string[]];
      };
    };
  }
}
export namespace ClozeConfig {
  export interface ClozeConfig {
    prompt: WorksheetRichText;
    language?: "target" | "en" | "translit" | "notation" | "number";
    person_cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
    answer_as_addressed?: boolean;
    picture_facts?: string;
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace DurationAnswerKey {
  export type DurationAnswerKey = null;
}
export namespace DurationConfig {
  export interface DurationConfig {
    prompt: WorksheetRichText;
    media_id?: number;
    pair_key?: string;
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace GridAnswerKey {
  export interface GridAnswerKey {
    credit?: "proportional" | "all_or_nothing";
    cells: {
      [k: string]: {
        /**
         * @minItems 1
         */
        accepted: [string, ...string[]];
      };
    };
  }
}
export namespace GridConfig {
  export type Cell = {
    state?: "given" | "blank" | "disabled";
    text?: WorksheetRichText;
    input?: "text" | "dropdown";
    /**
     * Dropdown choices. The answer key and the response store option ids, not the option text.
     *
     * @minItems 1
     */
    options?: [
      {
        id: string;
        text: WorksheetRichText;
      },
      ...{
        id: string;
        text: WorksheetRichText;
      }[],
    ];
    /**
     * Full-match pattern. Must compile in both RE2 and JavaScript (no lookaround, backreferences, or named groups).
     */
    pattern?: string;
    language?: "target" | "en" | "translit" | "notation" | "number";
  };

  export interface GridConfig {
    prompt?: WorksheetRichText;
    language?: "target" | "en" | "translit" | "notation" | "number";
    /**
     * @minItems 1
     */
    columns?: [Header, ...Header[]];
    /**
     * @minItems 1
     */
    rows?: [Header, ...Header[]];
    cells?: {
      [k: string]: Cell;
    };
    reference_panel?: WorksheetRichText;
    chart_ref?: {
      chart_key?: string;
      chart_id?: number;
      /**
       * @minItems 1
       */
      rows: [string, ...string[]];
      audio_media_id?: number;
    };
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
  export interface Header {
    id: string;
    label: WorksheetRichText;
  }
}
export namespace GroupAnswerKey {
  export type GroupAnswerKey = null;
}
export namespace GroupConfig {
  export type GroupConfig = {
    stimulus?: WorksheetRichText;
    image_media_id?: number;
    audio_media_id?: number;
    video_media_id?: number;
    passage_id?: number;
    legend?: {
      name: string;
      label: WorksheetRichText;
      image_media_id?: number;
    }[];
    layout?: "stack" | "sticky" | "columns";
    scoring?: "sum" | "best_k" | "all_or_nothing";
    best_k?: number;
    person_cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
    answer_as_addressed?: boolean;
    picture_facts?: string;
  };

  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace InstructionAnswerKey {
  export type InstructionAnswerKey = null;
}
export namespace InstructionConfig {
  export interface InstructionConfig {
    prompt: WorksheetRichText;
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace MatchAnswerKey {
  export interface MatchAnswerKey {
    /**
     * Left entry id to right entry id. Entry ids are unique across columns, so a three-column item stores the middle-to-right links here too.
     */
    pairs: {
      [k: string]: string;
    };
    credit?: "proportional" | "all_or_nothing";
  }
}
export namespace MatchConfig {
  export interface MatchConfig {
    prompt?: WorksheetRichText;
    /**
     * @minItems 2
     * @maxItems 3
     */
    columns:
      | [
          {
            id: string;
            label?: WorksheetRichText;
            /**
             * @minItems 1
             */
            entries: [
              {
                id: string;
                content: WorksheetRichText;
              },
              ...{
                id: string;
                content: WorksheetRichText;
              }[],
            ];
          },
          {
            id: string;
            label?: WorksheetRichText;
            /**
             * @minItems 1
             */
            entries: [
              {
                id: string;
                content: WorksheetRichText;
              },
              ...{
                id: string;
                content: WorksheetRichText;
              }[],
            ];
          },
        ]
      | [
          {
            id: string;
            label?: WorksheetRichText;
            /**
             * @minItems 1
             */
            entries: [
              {
                id: string;
                content: WorksheetRichText;
              },
              ...{
                id: string;
                content: WorksheetRichText;
              }[],
            ];
          },
          {
            id: string;
            label?: WorksheetRichText;
            /**
             * @minItems 1
             */
            entries: [
              {
                id: string;
                content: WorksheetRichText;
              },
              ...{
                id: string;
                content: WorksheetRichText;
              }[],
            ];
          },
          {
            id: string;
            label?: WorksheetRichText;
            /**
             * @minItems 1
             */
            entries: [
              {
                id: string;
                content: WorksheetRichText;
              },
              ...{
                id: string;
                content: WorksheetRichText;
              }[],
            ];
          },
        ];
    shuffle?: string[];
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace PrintAnswerKey {
  export type PrintAnswerKey = null;
}
export namespace PrintConfig {
  export interface PrintConfig {
    prompt: WorksheetRichText;
    /**
     * @minItems 1
     */
    pages: [
      {
        media_id?: number;
        url?: string;
      },
      ...{
        media_id?: number;
        url?: string;
      }[],
    ];
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace ResponseAnswerKey {
  export interface ResponseAnswerKey {
    /**
     * @minItems 1
     */
    accepted?: [string, ...string[]];
    aliases?: string[];
    range?: {
      min: number;
      max: number;
    };
    reference?: string;
    rubric?: string;
    targets?: [string, ...string[]][];
    need?: number;
    credit?: "all_or_nothing" | "proportional";
  }
}
export namespace ResponseConfig {
  export type ResponseConfig = {
    prompt: WorksheetRichText;
    language: "target" | "en" | "translit" | "notation" | "number";
    size: "word" | "phrase" | "sentence" | "paragraph";
    answer_shape?: "single" | "set";
    slots?: number;
    timer_seconds?: number;
    required_words?: {
      /**
       * @minItems 1
       */
      lexemes: [string, ...string[]];
      count: number;
    };
    person_cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
    answer_as_addressed?: boolean;
    picture_facts?: string;
  };

  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace Richtext {
  export type Inline =
    | Text
    | GrammarRef
    | VerseRef
    | Footnote
    | Media
    | PersonCue
    | Legend
    | Speaker
    | Link
    | Placeholder
    | Blank;
  export type Cue =
    | "1cs"
    | "1cp"
    | "2ms"
    | "2fs"
    | "2mp"
    | "2fp"
    | "3ms"
    | "3fs"
    | "3mp"
    | "3fp";

  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: Inline[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?: Cue;
  }
  export interface PersonCue {
    type: "person_cue";
    cue: Cue;
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace SectionAnswerKey {
  export type SectionAnswerKey = null;
}
export namespace SectionConfig {
  /**
   * A heading that starts a part of the lesson. The items after it, up to the next section, belong to it. Sections sit at the top level only.
   */
  export interface SectionConfig {
    title: string;
    /**
     * What the part is for; picks the section's icon and wording.
     */
    kind?: "learn" | "practice" | "charts" | "review" | "other";
    intro?: WorksheetRichText;
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace SelectAnswerKey {
  export interface SelectAnswerKey {
    credit?: "all_or_nothing" | "proportional";
    /**
     * How many targets must be found. 0 means all of them. This is how a "2 of 3" item is written.
     */
    need?: number;
    /**
     * One entry per thing to find. label is config.labels[].id, or empty when the item has no labels. units are 0-based indexes of config.unit (word, phrase, or line). text is that unit's text so the editor can re-anchor after a passage edit; the grader does not read it.
     *
     * @minItems 1
     */
    targets: [
      {
        label?: string;
        /**
         * @minItems 1
         */
        units: [number, ...number[]];
        text: string;
      },
      ...{
        label?: string;
        /**
         * @minItems 1
         */
        units: [number, ...number[]];
        text: string;
      }[],
    ];
  }
}
export namespace SelectConfig {
  export interface SelectConfig {
    prompt: WorksheetRichText;
    passage_id?: number;
    unit: "word" | "phrase" | "line";
    labels?: {
      id: string;
      name: string;
    }[];
    max_selections?: number;
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
export namespace TaskAnswerKey {
  export type TaskAnswerKey = null;
}
export namespace TaskConfig {
  export interface TaskConfig {
    /**
     * Must equal the number of checks. The grader awards the point only when this many boxes are ticked.
     */
    boxes: number;
    /**
     * @minItems 1
     */
    checks: [
      {
        id: string;
        label: WorksheetRichText;
        media_id?: number;
      },
      ...{
        id: string;
        label: WorksheetRichText;
        media_id?: number;
      }[],
    ];
  }
  export interface WorksheetRichText {
    type: "doc";
    /**
     * @minItems 1
     */
    content: [Block, ...Block[]];
  }
  export interface Block {
    type: "paragraph";
    content: (
      | Text
      | GrammarRef
      | VerseRef
      | Footnote
      | Media
      | PersonCue
      | Legend
      | Speaker
      | Link
      | Placeholder
      | Blank
    )[];
  }
  export interface Text {
    type: "text";
    text: string;
    lang?: "en" | "target";
    bold?: boolean;
    italic?: boolean;
    underline?: boolean;
    /**
     * A web or email link on this run of text.
     */
    href?: string;
  }
  export interface GrammarRef {
    type: "grammar_ref";
    section: string;
  }
  export interface VerseRef {
    type: "verse_ref";
    ref: string;
  }
  export interface Footnote {
    type: "footnote";
    id: string;
    text: string;
  }
  export interface Media {
    type: "media";
    kind: "image" | "audio" | "video";
    media_id?: number;
    url?: string;
    alt?: string;
    start_seconds?: number;
    end_seconds?: number;
    overlays?: Overlay[];
  }
  /**
   * A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.
   */
  export interface Overlay {
    id: string;
    kind: "circle" | "arrow" | "negation" | "person_cue";
    x: number;
    y: number;
    x2?: number;
    y2?: number;
    r?: number;
    cue?:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface PersonCue {
    type: "person_cue";
    cue:
      | "1cs"
      | "1cp"
      | "2ms"
      | "2fs"
      | "2mp"
      | "2fp"
      | "3ms"
      | "3fs"
      | "3mp"
      | "3fp";
  }
  export interface Legend {
    type: "legend";
    name: string;
  }
  export interface Speaker {
    type: "speaker";
    name: string;
  }
  export interface Link {
    type: "link";
    target: "media" | "passage" | "chart";
    name?: string;
    id?: number;
  }
  export interface Placeholder {
    type: "placeholder";
  }
  export interface Blank {
    type: "blank";
    id: string;
    width?: "short" | "medium" | "long";
  }
}
