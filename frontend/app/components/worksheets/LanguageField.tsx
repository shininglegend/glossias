import type { ChangeEvent } from "react";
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
  /** Set answers share one hint instead of repeating it under every box. */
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
  hint = true,
  className,
  id,
  labelledBy,
  label,
}: LanguageFieldProps) {
  const field = fieldDirection(languageCode, answerLanguage);
  const multiline = !compact && (size === "sentence" || size === "paragraph");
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
    className: cn(
      field.dir === "rtl" && "text-right",
      locked && "bg-slate-50",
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
      {hint && field.vowelHint && !locked && !compact && (
        <span className="mt-1 block text-xs text-slate-500">
          No vowels needed.
        </span>
      )}
    </span>
  );
}
