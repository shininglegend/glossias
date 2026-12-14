import { promptOf } from "~/lib/worksheets/student/config";
import {
  ClozeItem,
  DurationItem,
  InstructionItem,
  PrintItem,
  ResponseItem,
  TaskItem,
} from "./items/PromptItems";
import { renderStructured } from "./items/StructuredItems";
import { RichText } from "./RichText";
import { SectionHeading } from "./Sections";
import { sectionInfo } from "~/lib/worksheets/student/sections";
import type { ItemBodyProps } from "./itemProps";

export function ItemBody(props: ItemBodyProps) {
  switch (props.item.type) {
    case "instruction":
      return <InstructionItem {...props} />;
    case "section":
      return (
        <SectionHeading
          info={sectionInfo(props.item.config)}
          languageCode={props.languageCode}
        />
      );
    case "task":
      return <TaskItem {...props} />;
    case "duration":
      return <DurationItem {...props} />;
    case "response":
      return <ResponseItem {...props} />;
    case "cloze":
      return <ClozeItem {...props} />;
    case "print":
      return <PrintItem {...props} />;
    default: {
      const structured = renderStructured(props);
      if (structured) return structured;
      return (
        <RichText
          value={promptOf(props.item.config)}
          languageCode={props.languageCode}
        />
      );
    }
  }
}

export type { ItemBodyProps };
