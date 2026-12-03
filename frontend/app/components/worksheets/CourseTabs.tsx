import { NavLink } from "react-router";
import { cn } from "~/lib/cn";

/** Stories and worksheets on the course page. */
export function CourseTabs() {
  const tab = ({ isActive }: { isActive: boolean }) =>
    cn(
      "rounded-md px-3 py-1.5 text-sm font-medium",
      isActive
        ? "bg-primary-500 text-white"
        : "text-slate-600 hover:bg-slate-100",
    );
  return (
    <nav aria-label="Course" className="mb-6 flex gap-2">
      <NavLink to="/" end className={tab}>
        Stories
      </NavLink>
      <NavLink to="/worksheets" className={tab}>
        Worksheets
      </NavLink>
    </nav>
  );
}
