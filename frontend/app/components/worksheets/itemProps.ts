import type { ReactNode } from "react";
import type {
  AnswerValue,
  StudentItem,
  StudentPassage,
} from "~/types/worksheetStudent";

export interface ItemBodyProps {
  item: StudentItem;
  languageCode: string;
  value: AnswerValue;
  onChange: (value: AnswerValue) => void;
  locked: boolean;
  passages: StudentPassage[];
  childItems?: StudentItem[];
  renderChild?: (item: StudentItem) => ReactNode;
}
