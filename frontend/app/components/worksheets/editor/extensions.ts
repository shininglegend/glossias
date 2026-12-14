import { Extension, Mark, Node, mergeAttributes } from "@tiptap/core";
import Bold from "@tiptap/extension-bold";
import Document from "@tiptap/extension-document";
import Italic from "@tiptap/extension-italic";
import Paragraph from "@tiptap/extension-paragraph";
import Text from "@tiptap/extension-text";
import { history, redo, undo } from "@tiptap/pm/history";
import { Fragment, type Node as ProseNode } from "@tiptap/pm/model";
import { Plugin, type Transaction } from "@tiptap/pm/state";
import { Decoration, DecorationSet } from "@tiptap/pm/view";
import { worksheetDirection } from "~/lib/worksheets/student/direction";
import { safeHref } from "~/lib/worksheets/student/richText";
import {
  mixedScriptRanges,
  segmentByLang,
} from "~/lib/worksheets/richtext/runs";

export function buildExtensions(languageCode: string) {
  const rightToLeft = worksheetDirection(languageCode) === "rtl";
  return [
    Document,
    Paragraph,
    Text,
    Bold,
    Italic,
    Underline,
    Hyperlink,
    History,
    Lang.configure({ languageCode, rightToLeft }),
    atom("grammar_ref", { section: "" }, (attrs) => `§${text(attrs.section)}`),
    atom("verse_ref", { ref: "" }, (attrs) => `[${text(attrs.ref)}]`),
    atom(
      "footnote",
      { id: "", text: "" },
      (attrs) => text(attrs.text) || text(attrs.id),
      "text-primary-700 underline decoration-dotted",
    ),
    atom(
      "media",
      {
        kind: "audio",
        media_id: null,
        url: "",
        alt: "",
        start_seconds: null,
        end_seconds: null,
        overlays: null,
      },
      (attrs) => text(attrs.alt) || text(attrs.kind) || "media",
    ),
    atom("person_cue", { cue: "2ms" }, (attrs) => text(attrs.cue)),
    atom("legend", { name: "" }, (attrs) => text(attrs.name)),
    atom(
      "speaker",
      { name: "" },
      (attrs) => text(attrs.name),
      "text-slate-500",
    ),
    atom(
      "link",
      { target: "media", name: "", id: null },
      (attrs) => text(attrs.name) || text(attrs.target),
      "underline",
    ),
    atom("placeholder", {}, () => "◌"),
    atom(
      "blank",
      { id: "", width: "medium" },
      (attrs) => text(attrs.id) || "____",
    ),
    LanguageRuns,
    MixedScript,
  ];
}

declare module "@tiptap/core" {
  interface Commands<ReturnType> {
    history: {
      undo: () => ReturnType;
      redo: () => ReturnType;
    };
    underline: {
      toggleUnderline: () => ReturnType;
    };
    hyperlink: {
      /** Link the selection, or the whole link the cursor is in. */
      setHyperlink: (href: string) => ReturnType;
      unsetHyperlink: () => ReturnType;
    };
  }
}

const Underline = Mark.create({
  name: "underline",
  parseHTML() {
    return [
      { tag: "u" },
      {
        style: "text-decoration",
        consuming: false,
        getAttrs: (value) =>
          String(value).includes("underline") ? null : false,
      },
    ];
  },
  renderHTML() {
    return ["u", 0];
  },
  addCommands() {
    return {
      toggleUnderline:
        () =>
        ({ commands }) =>
          commands.toggleMark(this.name),
    };
  },
  addKeyboardShortcuts() {
    return { "Mod-u": () => this.editor.commands.toggleUnderline() };
  },
});

/**
 * A web or email link on a run of text. Named "hyperlink" because "link" is
 * the worksheet's media/passage/chart reference atom.
 */
const Hyperlink = Mark.create({
  name: "hyperlink",
  inclusive: false,
  addAttributes() {
    return { href: { default: null } };
  },
  parseHTML() {
    return [
      {
        tag: "a[href]",
        getAttrs: (element) => {
          const href = safeHref(element.getAttribute("href"));
          return href ? { href } : false;
        },
      },
    ];
  },
  renderHTML({ HTMLAttributes }) {
    return [
      "a",
      {
        href: HTMLAttributes.href,
        title: HTMLAttributes.href,
        rel: "noopener noreferrer",
        class: "text-primary-700 underline",
      },
      0,
    ];
  },
  addCommands() {
    return {
      setHyperlink:
        (href) =>
        ({ chain, editor }) => {
          const safe = safeHref(href);
          if (!safe) return false;
          // With nothing selected there is no text to link.
          if (editor.state.selection.empty && !editor.isActive(this.name)) {
            return false;
          }
          return chain()
            .extendMarkRange(this.name)
            .setMark(this.name, { href: safe })
            .run();
        },
      unsetHyperlink:
        () =>
        ({ chain }) =>
          chain().extendMarkRange(this.name).unsetMark(this.name).run(),
    };
  },
});

/**
 * Undo and redo inside one field. The worksheet's own Cmd+Z skips focused
 * text, so without this the browser's native undo fights ProseMirror.
 */
const History = Extension.create({
  name: "history",
  addCommands() {
    return {
      undo:
        () =>
        ({ state, dispatch }) =>
          undo(state, dispatch),
      redo:
        () =>
        ({ state, dispatch }) =>
          redo(state, dispatch),
    };
  },
  addProseMirrorPlugins() {
    return [history()];
  },
  addKeyboardShortcuts() {
    return {
      "Mod-z": () => this.editor.commands.undo(),
      "Shift-Mod-z": () => this.editor.commands.redo(),
      "Mod-y": () => this.editor.commands.redo(),
    };
  },
});

const Lang = Mark.create({
  name: "lang",
  addOptions() {
    return { languageCode: "he", rightToLeft: true };
  },
  addAttributes() {
    return {
      lang: {
        default: "en",
        parseHTML: (element) => element.getAttribute("data-lang") ?? "en",
        renderHTML: (attributes) => ({ "data-lang": attributes.lang }),
      },
    };
  },
  parseHTML() {
    return [{ tag: "bdi[data-lang]" }];
  },
  renderHTML({ HTMLAttributes }) {
    const target = HTMLAttributes["data-lang"] === "target";
    return [
      "bdi",
      mergeAttributes(HTMLAttributes, {
        dir: target && this.options.rightToLeft ? "rtl" : "ltr",
        lang: target ? this.options.languageCode : "en",
        style: "unicode-bidi: isolate",
      }),
      0,
    ];
  },
});

function atom(
  name: string,
  defaults: Record<string, unknown>,
  label: (attrs: Record<string, unknown>) => string,
  className = "",
) {
  return Node.create({
    name,
    group: "inline",
    inline: true,
    atom: true,
    selectable: true,
    addAttributes() {
      const attributes: Record<string, { default: unknown }> = {};
      for (const [key, value] of Object.entries(defaults)) {
        attributes[key] = { default: value };
      }
      return attributes;
    },
    parseHTML() {
      return [{ tag: `span[data-rich="${name}"]` }];
    },
    renderHTML({ node }) {
      const attrs = node.attrs as Record<string, unknown>;
      return [
        "span",
        {
          "data-rich": name,
          contenteditable: "false",
          class: [
            "mx-0.5 inline-flex cursor-pointer rounded bg-slate-100 px-1 align-middle text-sm [&.ProseMirror-selectednode]:ring-2 [&.ProseMirror-selectednode]:ring-primary-500",
            className,
          ]
            .filter(Boolean)
            .join(" "),
          title: label(attrs),
        },
        label(attrs),
      ];
    },
  });
}

function text(value: unknown): string {
  return typeof value === "string" ? value : "";
}

const LanguageRuns = Extension.create({
  name: "languageRuns",
  addProseMirrorPlugins() {
    return [
      new Plugin({
        appendTransaction(transactions, _old, state) {
          if (!transactions.some((tr) => tr.docChanged)) return null;
          return markLanguages(state.doc, state.tr);
        },
      }),
    ];
  },
});

function markLanguages(doc: ProseNode, tr: Transaction): Transaction | null {
  const fixes: { from: number; to: number; nodes: ProseNode[] }[] = [];
  doc.descendants((node, pos) => {
    if (!node.isText || !node.text) return;
    const segments = segmentByLang(node.text);
    const current = node.marks.find((mark) => mark.type.name === "lang")?.attrs
      .lang as string | undefined;
    if (
      segments.length === 1 &&
      (segments[0].lang ?? undefined) === (current ?? undefined)
    ) {
      return;
    }
    const kept = node.marks.filter((mark) => mark.type.name !== "lang");
    const langType = node.type.schema.marks.lang;
    const nodes = segments.map((segment) => {
      const marks = segment.lang
        ? [...kept, langType.create({ lang: segment.lang })]
        : kept;
      return node.type.schema.text(segment.text, marks);
    });
    fixes.push({ from: pos, to: pos + node.nodeSize, nodes });
  });
  if (fixes.length === 0) return null;
  for (const fix of fixes.reverse()) {
    tr.replaceWith(fix.from, fix.to, Fragment.fromArray(fix.nodes));
  }
  return tr.docChanged ? tr : null;
}

const MixedScript = Extension.create({
  name: "mixedScript",
  addProseMirrorPlugins() {
    return [
      new Plugin({
        props: {
          decorations(state) {
            const decorations: Decoration[] = [];
            state.doc.descendants((node, pos) => {
              if (node.type.name !== "paragraph") return;
              const pieces: { from: number; text: string; start: number }[] =
                [];
              let combined = "";
              node.forEach((child, offset) => {
                if (!child.isText || !child.text) {
                  combined += " ";
                  return;
                }
                pieces.push({
                  from: pos + 1 + offset,
                  text: child.text,
                  start: combined.length,
                });
                combined += child.text;
              });
              for (const range of mixedScriptRanges(combined)) {
                for (const piece of pieces) {
                  const pieceEnd = piece.start + piece.text.length;
                  const start = Math.max(range.start, piece.start);
                  const end = Math.min(range.end, pieceEnd);
                  if (start < end) {
                    decorations.push(
                      Decoration.inline(
                        piece.from + (start - piece.start),
                        piece.from + (end - piece.start),
                        {
                          class:
                            "underline decoration-wavy decoration-amber-700",
                          title: "Mixed scripts",
                        },
                      ),
                    );
                  }
                }
              }
              return false;
            });
            return DecorationSet.create(state.doc, decorations);
          },
        },
      }),
    ];
  },
});
