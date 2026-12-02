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
  | "group";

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
  export type ChoiceConfig = {
    prompt: WorksheetRichText;
    /**
     * @minItems 2
     */
    options: [
      (
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
      ) & {
        id: string;
        content?: WorksheetRichText;
        image_media_id?: number;
        audio_media_id?: number;
        video_media_id?: number;
      } & (
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
        ) & {
          id: string;
          content?: WorksheetRichText;
          image_media_id?: number;
          audio_media_id?: number;
          video_media_id?: number;
        } & (
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
        ) & {
          id: string;
          content?: WorksheetRichText;
          image_media_id?: number;
          audio_media_id?: number;
          video_media_id?: number;
        },
      (
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
      ) & {
        id: string;
        content?: WorksheetRichText;
        image_media_id?: number;
        audio_media_id?: number;
        video_media_id?: number;
      } & (
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
        ) & {
          id: string;
          content?: WorksheetRichText;
          image_media_id?: number;
          audio_media_id?: number;
          video_media_id?: number;
        } & (
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
        ) & {
          id: string;
          content?: WorksheetRichText;
          image_media_id?: number;
          audio_media_id?: number;
          video_media_id?: number;
        },
      ...((
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
      ) & {
        id: string;
        content?: WorksheetRichText;
        image_media_id?: number;
        audio_media_id?: number;
        video_media_id?: number;
      } & (
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
        ) & {
          id: string;
          content?: WorksheetRichText;
          image_media_id?: number;
          audio_media_id?: number;
          video_media_id?: number;
        } & (
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
        ) & {
          id: string;
          content?: WorksheetRichText;
          image_media_id?: number;
          audio_media_id?: number;
          video_media_id?: number;
        })[],
    ];
    select: "single" | "multi";
    multi?: boolean;
    layout?: "list" | "toggle" | "grid";
    shuffle?: boolean;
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
  export type GridConfig = {
    [k: string]: unknown;
  } & {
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
      [k: string]: unknown;
    } & {
      chart_key?: string;
      chart_id?: number;
      /**
       * @minItems 1
       */
      rows: [string, ...string[]];
      audio_media_id?: number;
    };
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
  export interface Cell {
    state?: "given" | "blank" | "disabled";
    text?: WorksheetRichText;
    input?: "text" | "dropdown";
    options?: WorksheetRichText[];
    pattern?: string;
    language?: "target" | "en" | "translit" | "notation" | "number";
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
    scoring: "sum" | "best_k" | "all_or_nothing";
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
    pairs: {
      [k: string]: string;
    };
    credit?: "proportional" | "all_or_nothing";
    /**
     * @minItems 1
     */
    chains?: [
      [string, string] | [string, string, string],
      ...([string, string] | [string, string, string])[],
    ];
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
      (
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
      ) & {
        media_id?: number;
        url?: string;
      } & (
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
        ) & {
          media_id?: number;
          url?: string;
        },
      ...((
        | {
            [k: string]: unknown;
          }
        | {
            [k: string]: unknown;
          }
      ) & {
        media_id?: number;
        url?: string;
      } & (
          | {
              [k: string]: unknown;
            }
          | {
              [k: string]: unknown;
            }
        ) & {
          media_id?: number;
          url?: string;
        })[],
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
  export type ResponseAnswerKey = {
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
    credit?: "all_or_nothing" | "proportional" | "at_least";
    match_count?: number;
  };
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
  export type SelectAnswerKey = {
    credit?: "all_or_nothing" | "proportional" | "at_least";
    need?: number;
    match_count?: number;
    /**
     * @minItems 1
     */
    targets: [
      {
        label?: string;
        /**
         * @minItems 1
         */
        units: [number, ...number[]];
      },
      ...{
        label?: string;
        /**
         * @minItems 1
         */
        units: [number, ...number[]];
      }[],
    ];
    /**
     * @minItems 1
     */
    selections?: [
      {
        label?: string;
        /**
         * @minItems 1
         */
        positions: [
          {
            line: number;
            token_start?: number;
            token_end?: number;
            text: string;
          },
          ...{
            line: number;
            token_start?: number;
            token_end?: number;
            text: string;
          }[],
        ];
      },
      ...{
        label?: string;
        /**
         * @minItems 1
         */
        positions: [
          {
            line: number;
            token_start?: number;
            token_end?: number;
            text: string;
          },
          ...{
            line: number;
            token_start?: number;
            token_end?: number;
            text: string;
          }[],
        ];
      }[],
    ];
  };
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
