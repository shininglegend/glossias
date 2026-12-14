// Generated from schemas/worksheets. Do not edit.
export const worksheetSchemas = {
  "https://glossias.local/schemas/worksheets/chart.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/chart.answer_key.schema.json",
    title: "paradigm chart answer key",
    $comment:
      "Accepted forms for blank cells only. Cell ids are rowId/colId, the same ids ExpandChart writes into a grid key. A pointed form and the consonants a student types compare equal when vowels are not graded.",
    type: "object",
    additionalProperties: false,
    required: ["cells"],
    properties: {
      cells: {
        type: "object",
        propertyNames: {
          pattern: "^[A-Za-z][A-Za-z0-9_-]*/[A-Za-z][A-Za-z0-9_-]*$",
        },
        additionalProperties: {
          type: "object",
          additionalProperties: false,
          required: ["accepted"],
          properties: {
            accepted: {
              type: "array",
              minItems: 1,
              items: {
                type: "string",
                minLength: 1,
              },
            },
          },
        },
      },
    },
  },
  "https://glossias.local/schemas/worksheets/chart.definition.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/chart.definition.schema.json",
    title: "paradigm chart definition",
    $comment:
      "Hebrew qatal, yiqtol, and qotel, or custom columns. Greek shape presets are W16. Row and column ids are ASCII so stored cells survive a vowel fix.",
    type: "object",
    additionalProperties: false,
    required: ["shape", "columns", "rows"],
    properties: {
      shape: {
        enum: ["qatal", "yiqtol", "qotel", "custom"],
      },
      columns: {
        type: "array",
        minItems: 1,
        items: {
          $ref: "#/$defs/column",
        },
      },
      rows: {
        type: "array",
        minItems: 1,
        items: {
          $ref: "#/$defs/row",
        },
      },
      cells: {
        type: "object",
        propertyNames: {
          pattern: "^[A-Za-z][A-Za-z0-9_-]*/[A-Za-z][A-Za-z0-9_-]*$",
        },
        additionalProperties: {
          $ref: "#/$defs/cell",
        },
      },
      panels: {
        type: "array",
        items: {
          $ref: "#/$defs/panel",
        },
      },
      hints: {
        type: "array",
        items: {
          $ref: "#/$defs/hint",
        },
      },
    },
    $defs: {
      id: {
        type: "string",
        pattern: "^[A-Za-z][A-Za-z0-9_-]*$",
      },
      column: {
        type: "object",
        additionalProperties: false,
        required: ["id", "label"],
        properties: {
          id: {
            $ref: "#/$defs/id",
          },
          label: {
            $ref: "richtext.schema.json",
          },
        },
      },
      row: {
        type: "object",
        additionalProperties: false,
        required: ["id", "state"],
        properties: {
          id: {
            $ref: "#/$defs/id",
          },
          lexeme: {
            type: "string",
          },
          gloss: {
            type: "string",
          },
          root: {
            type: "string",
          },
          state: {
            enum: ["fill", "given", "not_applicable"],
          },
          given_col: {
            $ref: "#/$defs/id",
          },
          asterisk: {
            type: "boolean",
          },
        },
        allOf: [
          {
            if: {
              properties: {
                state: {
                  const: "fill",
                },
              },
              required: ["state"],
            },
            then: {
              required: ["given_col"],
            },
          },
        ],
      },
      cell: {
        type: "object",
        additionalProperties: false,
        properties: {
          state: {
            enum: ["given", "blank", "disabled"],
          },
          text: {
            type: "string",
          },
        },
      },
      panel: {
        type: "object",
        additionalProperties: false,
        required: ["id", "kind", "body"],
        properties: {
          id: {
            $ref: "#/$defs/id",
          },
          kind: {
            enum: ["vowel_template", "model", "infinitive", "custom"],
          },
          body: {
            $ref: "richtext.schema.json",
          },
        },
      },
      hint: {
        type: "object",
        additionalProperties: false,
        required: ["id", "body"],
        properties: {
          id: {
            $ref: "#/$defs/id",
          },
          rows: {
            type: "array",
            items: {
              $ref: "#/$defs/id",
            },
          },
          show: {
            enum: ["always", "after_grading"],
          },
          body: {
            $ref: "richtext.schema.json",
          },
          link: {
            type: "object",
            additionalProperties: false,
            required: ["chart_key"],
            properties: {
              chart_key: {
                type: "string",
                minLength: 1,
              },
              label: {
                type: "string",
              },
            },
          },
        },
      },
    },
  },
  "https://glossias.local/schemas/worksheets/choice.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/choice.answer_key.schema.json",
    title: "choice answer key",
    type: "object",
    additionalProperties: false,
    required: ["correct"],
    properties: {
      correct: {
        type: "array",
        minItems: 1,
        uniqueItems: true,
        items: {
          type: "string",
          minLength: 1,
        },
      },
      credit: {
        enum: ["proportional", "all_or_nothing"],
      },
    },
  },
  "https://glossias.local/schemas/worksheets/choice.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/choice.config.schema.json",
    title: "choice config",
    type: "object",
    additionalProperties: false,
    required: ["prompt", "options", "multi"],
    properties: {
      prompt: {
        $ref: "richtext.schema.json",
      },
      options: {
        type: "array",
        minItems: 2,
        items: {
          type: "object",
          additionalProperties: false,
          required: ["id"],
          anyOf: [
            {
              required: ["content"],
            },
            {
              required: ["image_media_id"],
            },
            {
              required: ["audio_media_id"],
            },
            {
              required: ["video_media_id"],
            },
          ],
          properties: {
            id: {
              type: "string",
              minLength: 1,
            },
            content: {
              $ref: "richtext.schema.json",
            },
            image_media_id: {
              type: "integer",
              minimum: 1,
            },
            audio_media_id: {
              type: "integer",
              minimum: 1,
            },
            video_media_id: {
              type: "integer",
              minimum: 1,
            },
          },
        },
      },
      multi: {
        type: "boolean",
      },
      layout: {
        enum: ["list", "toggle", "grid"],
      },
      shuffle: {
        type: "boolean",
      },
    },
  },
  "https://glossias.local/schemas/worksheets/cloze.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/cloze.answer_key.schema.json",
    title: "cloze answer key",
    type: "object",
    additionalProperties: false,
    required: ["blanks"],
    properties: {
      credit: {
        enum: ["all_or_nothing", "proportional"],
      },
      blanks: {
        type: "object",
        minProperties: 1,
        additionalProperties: {
          type: "object",
          additionalProperties: false,
          required: ["accepted"],
          properties: {
            accepted: {
              type: "array",
              minItems: 1,
              items: {
                type: "string",
                minLength: 1,
              },
            },
          },
        },
      },
    },
  },
  "https://glossias.local/schemas/worksheets/cloze.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/cloze.config.schema.json",
    title: "cloze config",
    type: "object",
    additionalProperties: false,
    required: ["prompt"],
    properties: {
      prompt: {
        $ref: "richtext.schema.json",
      },
      language: {
        enum: ["target", "en", "translit", "notation", "number"],
      },
      person_cue: {
        $ref: "richtext.schema.json#/$defs/cue",
      },
      answer_as_addressed: {
        type: "boolean",
      },
      picture_facts: {
        type: "string",
      },
    },
  },
  "https://glossias.local/schemas/worksheets/duration.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/duration.answer_key.schema.json",
    title: "duration answer key",
    type: "null",
  },
  "https://glossias.local/schemas/worksheets/duration.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/duration.config.schema.json",
    title: "duration config",
    type: "object",
    additionalProperties: false,
    required: ["prompt"],
    properties: {
      prompt: {
        $ref: "richtext.schema.json",
      },
      media_id: {
        type: "integer",
        minimum: 1,
      },
      pair_key: {
        type: "string",
        minLength: 1,
      },
    },
  },
  "https://glossias.local/schemas/worksheets/grid.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/grid.answer_key.schema.json",
    title: "grid answer key",
    type: "object",
    additionalProperties: false,
    required: ["cells"],
    properties: {
      credit: {
        enum: ["proportional", "all_or_nothing"],
      },
      cells: {
        type: "object",
        additionalProperties: {
          type: "object",
          additionalProperties: false,
          required: ["accepted"],
          properties: {
            accepted: {
              type: "array",
              minItems: 1,
              items: {
                type: "string",
                minLength: 1,
              },
            },
          },
        },
      },
    },
  },
  "https://glossias.local/schemas/worksheets/grid.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/grid.config.schema.json",
    title: "grid config",
    type: "object",
    additionalProperties: false,
    anyOf: [
      {
        required: ["columns", "rows", "cells"],
      },
      {
        required: ["chart_ref"],
      },
    ],
    properties: {
      prompt: {
        $ref: "richtext.schema.json",
      },
      language: {
        enum: ["target", "en", "translit", "notation", "number"],
      },
      columns: {
        type: "array",
        minItems: 1,
        items: {
          $ref: "#/$defs/header",
        },
      },
      rows: {
        type: "array",
        minItems: 1,
        items: {
          $ref: "#/$defs/header",
        },
      },
      cells: {
        type: "object",
        additionalProperties: {
          $ref: "#/$defs/cell",
        },
      },
      reference_panel: {
        $ref: "richtext.schema.json",
      },
      chart_ref: {
        type: "object",
        additionalProperties: false,
        required: ["rows"],
        anyOf: [
          {
            required: ["chart_key"],
          },
          {
            required: ["chart_id"],
          },
        ],
        properties: {
          chart_key: {
            type: "string",
            minLength: 1,
          },
          chart_id: {
            type: "integer",
            minimum: 1,
          },
          rows: {
            type: "array",
            minItems: 1,
            items: {
              type: "string",
              minLength: 1,
            },
          },
          audio_media_id: {
            type: "integer",
            minimum: 1,
          },
        },
      },
    },
    $defs: {
      header: {
        type: "object",
        additionalProperties: false,
        required: ["id", "label"],
        properties: {
          id: {
            type: "string",
            minLength: 1,
          },
          label: {
            $ref: "richtext.schema.json",
          },
        },
      },
      cell: {
        type: "object",
        additionalProperties: false,
        properties: {
          state: {
            enum: ["given", "blank", "disabled"],
          },
          text: {
            $ref: "richtext.schema.json",
          },
          input: {
            enum: ["text", "dropdown"],
          },
          options: {
            type: "array",
            minItems: 1,
            description:
              "Dropdown choices. The answer key and the response store option ids, not the option text.",
            items: {
              type: "object",
              additionalProperties: false,
              required: ["id", "text"],
              properties: {
                id: {
                  type: "string",
                  minLength: 1,
                },
                text: {
                  $ref: "richtext.schema.json",
                },
              },
            },
          },
          pattern: {
            type: "string",
            description:
              "Full-match pattern. Must compile in both RE2 and JavaScript (no lookaround, backreferences, or named groups).",
          },
          language: {
            enum: ["target", "en", "translit", "notation", "number"],
          },
        },
        allOf: [
          {
            if: {
              properties: {
                input: {
                  const: "dropdown",
                },
              },
              required: ["input"],
            },
            then: {
              required: ["options"],
            },
          },
        ],
      },
    },
  },
  "https://glossias.local/schemas/worksheets/group.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/group.answer_key.schema.json",
    title: "group answer key",
    type: "null",
  },
  "https://glossias.local/schemas/worksheets/group.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/group.config.schema.json",
    title: "group config",
    type: "object",
    additionalProperties: false,
    properties: {
      stimulus: {
        $ref: "richtext.schema.json",
      },
      image_media_id: {
        type: "integer",
        minimum: 1,
      },
      audio_media_id: {
        type: "integer",
        minimum: 1,
      },
      video_media_id: {
        type: "integer",
        minimum: 1,
      },
      passage_id: {
        type: "integer",
        minimum: 1,
      },
      legend: {
        type: "array",
        items: {
          type: "object",
          additionalProperties: false,
          required: ["name", "label"],
          properties: {
            name: {
              type: "string",
              minLength: 1,
            },
            label: {
              $ref: "richtext.schema.json",
            },
            image_media_id: {
              type: "integer",
              minimum: 1,
            },
          },
        },
      },
      layout: {
        enum: ["stack", "sticky", "columns"],
      },
      scoring: {
        enum: ["sum", "best_k", "all_or_nothing"],
      },
      best_k: {
        type: "integer",
        minimum: 1,
      },
      person_cue: {
        $ref: "richtext.schema.json#/$defs/cue",
      },
      answer_as_addressed: {
        type: "boolean",
      },
      picture_facts: {
        type: "string",
      },
    },
    allOf: [
      {
        if: {
          properties: {
            scoring: {
              const: "best_k",
            },
          },
          required: ["scoring"],
        },
        then: {
          required: ["best_k"],
        },
      },
    ],
  },
  "https://glossias.local/schemas/worksheets/instruction.answer_key.schema.json":
    {
      $schema: "https://json-schema.org/draft/2020-12/schema",
      $id: "https://glossias.local/schemas/worksheets/instruction.answer_key.schema.json",
      title: "instruction answer key",
      type: "null",
    },
  "https://glossias.local/schemas/worksheets/instruction.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/instruction.config.schema.json",
    title: "instruction config",
    type: "object",
    additionalProperties: false,
    required: ["prompt"],
    properties: {
      prompt: {
        $ref: "richtext.schema.json",
      },
    },
  },
  "https://glossias.local/schemas/worksheets/match.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/match.answer_key.schema.json",
    title: "match answer key",
    type: "object",
    additionalProperties: false,
    required: ["pairs"],
    properties: {
      pairs: {
        type: "object",
        minProperties: 1,
        additionalProperties: {
          type: "string",
          minLength: 1,
        },
        description:
          "Left entry id to right entry id. Entry ids are unique across columns, so a three-column item stores the middle-to-right links here too.",
      },
      credit: {
        enum: ["proportional", "all_or_nothing"],
      },
    },
  },
  "https://glossias.local/schemas/worksheets/match.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/match.config.schema.json",
    title: "match config",
    type: "object",
    additionalProperties: false,
    required: ["columns"],
    properties: {
      prompt: {
        $ref: "richtext.schema.json",
      },
      columns: {
        type: "array",
        minItems: 2,
        maxItems: 3,
        items: {
          type: "object",
          additionalProperties: false,
          required: ["id", "entries"],
          properties: {
            id: {
              type: "string",
              minLength: 1,
            },
            label: {
              $ref: "richtext.schema.json",
            },
            entries: {
              type: "array",
              minItems: 1,
              items: {
                type: "object",
                additionalProperties: false,
                required: ["id", "content"],
                properties: {
                  id: {
                    type: "string",
                    minLength: 1,
                  },
                  content: {
                    $ref: "richtext.schema.json",
                  },
                },
              },
            },
          },
        },
      },
      shuffle: {
        type: "array",
        items: {
          type: "string",
          minLength: 1,
        },
      },
    },
  },
  "https://glossias.local/schemas/worksheets/print.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/print.answer_key.schema.json",
    title: "print answer key",
    type: "null",
  },
  "https://glossias.local/schemas/worksheets/print.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/print.config.schema.json",
    title: "print config",
    type: "object",
    additionalProperties: false,
    required: ["prompt", "pages"],
    properties: {
      prompt: {
        $ref: "richtext.schema.json",
      },
      pages: {
        type: "array",
        minItems: 1,
        items: {
          type: "object",
          additionalProperties: false,
          anyOf: [
            {
              required: ["media_id"],
            },
            {
              required: ["url"],
            },
          ],
          properties: {
            media_id: {
              type: "integer",
              minimum: 1,
            },
            url: {
              type: "string",
              minLength: 1,
            },
          },
        },
      },
    },
  },
  "https://glossias.local/schemas/worksheets/response.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/response.answer_key.schema.json",
    title: "response answer key",
    type: "object",
    additionalProperties: false,
    minProperties: 1,
    properties: {
      accepted: {
        type: "array",
        minItems: 1,
        items: {
          type: "string",
          minLength: 1,
        },
      },
      aliases: {
        type: "array",
        items: {
          type: "string",
          minLength: 1,
        },
      },
      range: {
        type: "object",
        additionalProperties: false,
        required: ["min", "max"],
        properties: {
          min: {
            type: "number",
          },
          max: {
            type: "number",
          },
        },
      },
      reference: {
        type: "string",
      },
      rubric: {
        type: "string",
      },
      targets: {
        type: "array",
        items: {
          type: "array",
          minItems: 1,
          items: {
            type: "string",
            minLength: 1,
          },
        },
      },
      need: {
        type: "integer",
        minimum: 0,
      },
      credit: {
        enum: ["all_or_nothing", "proportional"],
      },
    },
  },
  "https://glossias.local/schemas/worksheets/response.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/response.config.schema.json",
    title: "response config",
    type: "object",
    additionalProperties: false,
    required: ["prompt", "language", "size"],
    properties: {
      prompt: {
        $ref: "richtext.schema.json",
      },
      language: {
        enum: ["target", "en", "translit", "notation", "number"],
      },
      size: {
        enum: ["word", "phrase", "sentence", "paragraph"],
      },
      answer_shape: {
        enum: ["single", "set"],
      },
      slots: {
        type: "integer",
        minimum: 1,
      },
      timer_seconds: {
        type: "integer",
        minimum: 1,
      },
      required_words: {
        type: "object",
        additionalProperties: false,
        required: ["lexemes", "count"],
        properties: {
          lexemes: {
            type: "array",
            minItems: 1,
            items: {
              type: "string",
              minLength: 1,
            },
          },
          count: {
            type: "integer",
            minimum: 1,
          },
        },
      },
      person_cue: {
        $ref: "richtext.schema.json#/$defs/cue",
      },
      answer_as_addressed: {
        type: "boolean",
      },
      picture_facts: {
        type: "string",
      },
    },
    allOf: [
      {
        if: {
          properties: {
            answer_shape: {
              const: "set",
            },
          },
          required: ["answer_shape"],
        },
        then: {
          required: ["slots"],
        },
      },
    ],
  },
  "https://glossias.local/schemas/worksheets/richtext.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/richtext.schema.json",
    title: "Worksheet rich text",
    type: "object",
    additionalProperties: false,
    required: ["type", "content"],
    properties: {
      type: {
        const: "doc",
      },
      content: {
        type: "array",
        minItems: 1,
        items: {
          $ref: "#/$defs/block",
        },
      },
    },
    $defs: {
      cue: {
        type: "string",
        enum: [
          "1cs",
          "1cp",
          "2ms",
          "2fs",
          "2mp",
          "2fp",
          "3ms",
          "3fs",
          "3mp",
          "3fp",
        ],
      },
      overlay: {
        type: "object",
        additionalProperties: false,
        required: ["id", "kind", "x", "y"],
        description:
          "A mark drawn on top of an image. Coordinates are fractions of the picture, so the same drawing can take different marks.",
        properties: {
          id: {
            type: "string",
            minLength: 1,
          },
          kind: {
            enum: ["circle", "arrow", "negation", "person_cue"],
          },
          x: {
            type: "number",
            minimum: 0,
            maximum: 1,
          },
          y: {
            type: "number",
            minimum: 0,
            maximum: 1,
          },
          x2: {
            type: "number",
            minimum: 0,
            maximum: 1,
          },
          y2: {
            type: "number",
            minimum: 0,
            maximum: 1,
          },
          r: {
            type: "number",
            minimum: 0,
            maximum: 1,
          },
          cue: {
            $ref: "#/$defs/cue",
          },
        },
      },
      block: {
        type: "object",
        additionalProperties: false,
        required: ["type", "content"],
        properties: {
          type: {
            const: "paragraph",
          },
          content: {
            type: "array",
            items: {
              $ref: "#/$defs/inline",
            },
          },
        },
      },
      inline: {
        oneOf: [
          {
            $ref: "#/$defs/text",
          },
          {
            $ref: "#/$defs/grammarRef",
          },
          {
            $ref: "#/$defs/verseRef",
          },
          {
            $ref: "#/$defs/footnote",
          },
          {
            $ref: "#/$defs/media",
          },
          {
            $ref: "#/$defs/personCue",
          },
          {
            $ref: "#/$defs/legend",
          },
          {
            $ref: "#/$defs/speaker",
          },
          {
            $ref: "#/$defs/link",
          },
          {
            $ref: "#/$defs/placeholder",
          },
          {
            $ref: "#/$defs/blank",
          },
        ],
      },
      text: {
        type: "object",
        additionalProperties: false,
        required: ["type", "text"],
        properties: {
          type: {
            const: "text",
          },
          text: {
            type: "string",
          },
          lang: {
            enum: ["en", "target"],
          },
          bold: {
            type: "boolean",
          },
          italic: {
            type: "boolean",
          },
          underline: {
            type: "boolean",
          },
          href: {
            type: "string",
            maxLength: 2048,
            pattern: "^(https?://|mailto:)\\S+$",
            description: "A web or email link on this run of text.",
          },
        },
      },
      grammarRef: {
        type: "object",
        additionalProperties: false,
        required: ["type", "section"],
        properties: {
          type: {
            const: "grammar_ref",
          },
          section: {
            type: "string",
            minLength: 1,
          },
        },
      },
      verseRef: {
        type: "object",
        additionalProperties: false,
        required: ["type", "ref"],
        properties: {
          type: {
            const: "verse_ref",
          },
          ref: {
            type: "string",
            minLength: 1,
          },
        },
      },
      footnote: {
        type: "object",
        additionalProperties: false,
        required: ["type", "id", "text"],
        properties: {
          type: {
            const: "footnote",
          },
          id: {
            type: "string",
            minLength: 1,
          },
          text: {
            type: "string",
            minLength: 1,
          },
        },
      },
      media: {
        type: "object",
        additionalProperties: false,
        required: ["type", "kind"],
        properties: {
          type: {
            const: "media",
          },
          kind: {
            enum: ["image", "audio", "video"],
          },
          media_id: {
            type: "integer",
            minimum: 1,
          },
          url: {
            type: "string",
          },
          alt: {
            type: "string",
          },
          start_seconds: {
            type: "number",
            minimum: 0,
          },
          end_seconds: {
            type: "number",
            minimum: 0,
          },
          overlays: {
            type: "array",
            items: {
              $ref: "#/$defs/overlay",
            },
          },
        },
      },
      personCue: {
        type: "object",
        additionalProperties: false,
        required: ["type", "cue"],
        properties: {
          type: {
            const: "person_cue",
          },
          cue: {
            $ref: "#/$defs/cue",
          },
        },
      },
      legend: {
        type: "object",
        additionalProperties: false,
        required: ["type", "name"],
        properties: {
          type: {
            const: "legend",
          },
          name: {
            type: "string",
            minLength: 1,
          },
        },
      },
      speaker: {
        type: "object",
        additionalProperties: false,
        required: ["type", "name"],
        properties: {
          type: {
            const: "speaker",
          },
          name: {
            type: "string",
            minLength: 1,
          },
        },
      },
      link: {
        type: "object",
        additionalProperties: false,
        required: ["type", "target"],
        properties: {
          type: {
            const: "link",
          },
          target: {
            enum: ["media", "passage", "chart"],
          },
          name: {
            type: "string",
            minLength: 1,
          },
          id: {
            type: "integer",
            minimum: 1,
          },
        },
      },
      placeholder: {
        type: "object",
        additionalProperties: false,
        required: ["type"],
        properties: {
          type: {
            const: "placeholder",
          },
        },
      },
      blank: {
        type: "object",
        additionalProperties: false,
        required: ["type", "id"],
        properties: {
          type: {
            const: "blank",
          },
          id: {
            type: "string",
            minLength: 1,
          },
          width: {
            enum: ["short", "medium", "long"],
          },
        },
      },
    },
  },
  "https://glossias.local/schemas/worksheets/section.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/section.answer_key.schema.json",
    title: "section answer key",
    type: "null",
  },
  "https://glossias.local/schemas/worksheets/section.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/section.config.schema.json",
    title: "section config",
    description:
      "A heading that starts a part of the lesson. The items after it, up to the next section, belong to it. Sections sit at the top level only.",
    type: "object",
    additionalProperties: false,
    required: ["title"],
    properties: {
      title: {
        type: "string",
        minLength: 1,
        maxLength: 120,
      },
      kind: {
        description:
          "What the part is for; picks the section's icon and wording.",
        enum: ["learn", "practice", "charts", "review", "other"],
      },
      intro: {
        $ref: "richtext.schema.json",
      },
    },
  },
  "https://glossias.local/schemas/worksheets/select.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/select.answer_key.schema.json",
    title: "select answer key",
    type: "object",
    additionalProperties: false,
    required: ["targets"],
    properties: {
      credit: {
        enum: ["all_or_nothing", "proportional"],
      },
      need: {
        type: "integer",
        minimum: 0,
        description:
          'How many targets must be found. 0 means all of them. This is how a "2 of 3" item is written.',
      },
      targets: {
        type: "array",
        minItems: 1,
        description:
          "One entry per thing to find. label is config.labels[].id, or empty when the item has no labels. units are 0-based indexes of config.unit (word, phrase, or line). text is that unit's text so the editor can re-anchor after a passage edit; the grader does not read it.",
        items: {
          type: "object",
          additionalProperties: false,
          required: ["units", "text"],
          properties: {
            label: {
              type: "string",
            },
            units: {
              type: "array",
              minItems: 1,
              items: {
                type: "integer",
                minimum: 0,
              },
            },
            text: {
              type: "string",
              minLength: 1,
            },
          },
        },
      },
    },
  },
  "https://glossias.local/schemas/worksheets/select.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/select.config.schema.json",
    title: "select config",
    type: "object",
    additionalProperties: false,
    required: ["prompt", "unit"],
    properties: {
      prompt: {
        $ref: "richtext.schema.json",
      },
      passage_id: {
        type: "integer",
        minimum: 1,
      },
      unit: {
        enum: ["word", "phrase", "line"],
      },
      labels: {
        type: "array",
        items: {
          type: "object",
          additionalProperties: false,
          required: ["id", "name"],
          properties: {
            id: {
              type: "string",
              minLength: 1,
            },
            name: {
              type: "string",
              minLength: 1,
            },
          },
        },
      },
      max_selections: {
        type: "integer",
        minimum: 1,
      },
    },
  },
  "https://glossias.local/schemas/worksheets/task.answer_key.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/task.answer_key.schema.json",
    title: "task answer key",
    type: "null",
  },
  "https://glossias.local/schemas/worksheets/task.config.schema.json": {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    $id: "https://glossias.local/schemas/worksheets/task.config.schema.json",
    title: "task config",
    type: "object",
    additionalProperties: false,
    required: ["boxes", "checks"],
    properties: {
      boxes: {
        type: "integer",
        minimum: 1,
        description:
          "Must equal the number of checks. The grader awards the point only when this many boxes are ticked.",
      },
      checks: {
        type: "array",
        minItems: 1,
        items: {
          type: "object",
          additionalProperties: false,
          required: ["id", "label"],
          properties: {
            id: {
              type: "string",
              minLength: 1,
            },
            label: {
              $ref: "richtext.schema.json",
            },
            media_id: {
              type: "integer",
              minimum: 1,
            },
          },
        },
      },
    },
  },
} as const;
