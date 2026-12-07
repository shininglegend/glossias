import type { ReactNode } from "react";
import { Footer } from "~/components/Footer";

/**
 * Page shell for routes that span the viewport and end in the footer.
 * Cancels the padded, centred `container` in root.tsx (`50% - 50vw` shifts the
 * box from the container's centre to the viewport edge), so every page that
 * uses it starts from the same origin. Put page content in PageContainer.
 */
export default function FullBleed({ children }: { children: ReactNode }) {
  return (
    <div className="-my-4 mx-[calc(50%-50vw)] flex-1 flex flex-col">
      <div className="flex-1 flex flex-col">{children}</div>
      <Footer />
    </div>
  );
}
