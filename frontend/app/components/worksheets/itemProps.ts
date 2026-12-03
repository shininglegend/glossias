import type { ReactNode } from "react";
import type {
  AnswerValue,
  SheetChart,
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
  charts?: SheetChart[];
  childItems?: StudentItem[];
  renderChild?: (item: StudentItem) => ReactNode;
}
