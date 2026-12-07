import type { ReactNode } from "react";
import { cn } from "~/lib/cn";

/** Shared width and spacing for top-level student pages, so content does not shift between them. */
export default function PageContainer({
  children,
  className,
}: {
  children: ReactNode;
  className?: string;
}) {
  return (
    <div className={cn("w-full max-w-5xl mx-auto px-4 py-10", className)}>
      {children}
    </div>
  );
}
