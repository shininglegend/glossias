import { useCallback, useState } from "react";

const KEY = "glossias.admin.courseId";

/** The course last picked on an admin page, or undefined. */
export function readSelectedCourse(): number | undefined {
  try {
    const id = Number(localStorage.getItem(KEY));
    return Number.isInteger(id) && id > 0 ? id : undefined;
  } catch {
    return undefined;
  }
}

export function writeSelectedCourse(id: number | undefined): void {
  try {
    if (id) localStorage.setItem(KEY, String(id));
    else localStorage.removeItem(KEY);
  } catch {
    // Storage can be unavailable (private mode); the pick just won't persist.
  }
}

/**
 * Course selection that survives reloads and carries between the worksheet
 * admin pages. A stored course that no longer exists is cleared by
 * CourseSelector once it has loaded the course list.
 */
export function useSelectedCourse() {
  const [courseId, setCourseId] = useState<number | undefined>(
    readSelectedCourse,
  );
  const select = useCallback((id: number | undefined) => {
    setCourseId(id);
    writeSelectedCourse(id);
  }, []);
  return [courseId, select] as const;
}
