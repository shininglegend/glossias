import { useId, type ChangeEvent } from "react";
import Input from "~/components/ui/Input";
import Textarea from "~/components/ui/Textarea";
import { cn } from "~/lib/cn";
import { fieldDirection } from "~/lib/worksheets/student/direction";

interface LanguageFieldProps {
  languageCode: string;
  answerLanguage: string;
  value: string;
  onChange: (value: string) => void;
  locked?: boolean;
  size?: "word" | "phrase" | "sentence" | "paragraph";
  compact?: boolean;
  /**
   * Show the "Type without vowels" tag under a Hebrew box. Set answers show it
   * once; blanks in a line and chart cells never do (their item shows one).
   */
  hint?: boolean;
  className?: string;
  id?: string;
  /** Ids of the elements that name this box (the prompt, a row and column). */
  labelledBy?: string;
  /** Accessible name when no visible element names the box. */
  label?: string;
}

/** An answer box whose direction, lang, and spellcheck follow the language. */
export function LanguageField({
  languageCode,
  answerLanguage,
  value,
  onChange,
  locked,
  size = "word",
  compact,
  hint = false,
  className,
  id,
  labelledBy,
  label,
}: LanguageFieldProps) {
  const field = fieldDirection(languageCode, answerLanguage);
  const multiline = !compact && (size === "sentence" || size === "paragraph");
  const generatedId = useId();
  const hintId = `${id ?? generatedId}-hint`;
  const showHint = field.vowelHint && hint && !compact && !locked;
  const shared = {
    id,
    "aria-labelledby": labelledBy,
    "aria-label": label,
    dir: field.dir,
    lang: field.lang,
    spellCheck: field.spellCheck,
    autoCorrect: "off" as const,
    autoCapitalize: "off" as const,
    value,
    readOnly: locked,
    onChange: (event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
      onChange(event.target.value),
    title: field.vowelHint ? VOWEL_HINT : undefined,
    "aria-describedby": showHint ? hintId : undefined,
    className: cn(
      "transition-colors",
      field.dir === "rtl" && "text-right",
      // Pointed Hebrew is hard to read at body size (see RichText).
      field.lang === "he" && "text-lg!",
      // Boxes grow with what is typed, so an answer never scrolls out of
      // sight: a blank widens past its starting width, a textarea gets taller.
      compact && "field-sizing-content max-w-full",
      multiline && "field-sizing-content",
      multiline && (size === "paragraph" ? "min-h-36" : "min-h-16"),
      locked && "bg-slate-50 text-slate-700",
      className,
    ),
    "data-answer-language": answerLanguage,
    inputMode: answerLanguage === "number" ? ("decimal" as const) : undefined,
  };

  return (
    <span className={cn(!compact && "block")}>
      {multiline ? (
        <Textarea {...shared} rows={size === "paragraph" ? 6 : 2} />
      ) : (
        <Input {...shared} fullWidth={!compact} />
      )}
      {showHint && <VowelHint id={hintId} className="mt-1.5" />}
    </span>
  );
}

const VOWEL_HINT = "Type without vowels";

/**
 * A Hebrew answer is graded on its consonants: say so beside the box, on the
 * side the Hebrew starts from.
 */
export function VowelHint({
  id,
  className,
}: {
  id?: string;
  className?: string;
}) {
  return (
    <span dir="rtl" className={cn("flex", className)}>
      <span
        id={id}
        dir="ltr"
        className="inline-flex items-center gap-1.5 rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-600"
      >
        <span
          aria-hidden
          lang="he"
          className="text-sm leading-none text-slate-500"
        >
          א
        </span>
        {VOWEL_HINT}
      </span>
    </span>
  );
}
