import React from "react";
import { useCoursesApi, type Course } from "~/services/coursesApi";
import Label from "./Label";

interface CourseSelectorProps {
  value?: number;
  onChange: (courseId: number | undefined) => void;
  label?: string;
  required?: boolean;
  disabled?: boolean;
  placeholder?: string;
  className?: string;
  id?: string;
  excludeIds?: number[];
  parentsOnly?: boolean;
}

export default function CourseSelector({
  value,
  onChange,
  label = "Course",
  required = false,
  disabled = false,
  placeholder = "Select a course",
  className = "",
  id = "courseSelector",
  excludeIds,
  parentsOnly = false,
}: CourseSelectorProps) {
  const coursesApi = useCoursesApi();
  const [courses, setCourses] = React.useState<Course[]>([]);
  const [loading, setLoading] = React.useState(true);
  const [error, setError] = React.useState<string | null>(null);

  React.useEffect(() => {
    let cancelled = false;

    const loadCourses = async () => {
      try {
        setLoading(true);
        setError(null);
        const response = await coursesApi.getCourses();
        if (!cancelled) {
          setCourses(response.courses);
          // A remembered course that no longer exists must not stay selected.
          if (
            value != null &&
            !response.courses.some((course) => course.course_id === value)
          ) {
            onChange(undefined);
          }
        }
      } catch (err) {
        if (!cancelled) {
          console.error("Failed to load courses:", err);
          setError("Failed to load courses");
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };

    loadCourses();

    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const handleChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const selectedValue = e.target.value;
    onChange(selectedValue ? parseInt(selectedValue, 10) : undefined);
  };

  return (
    <div className={className}>
      {label && (
        <Label htmlFor={id} className="mb-2">
          {label}
          {required && <span className="text-red-500 ml-1">*</span>}
        </Label>
      )}
      <select
        id={id}
        value={value || ""}
        onChange={handleChange}
        disabled={disabled || loading}
        required={required}
        className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 disabled:bg-gray-100 disabled:cursor-not-allowed"
      >
        <option value="">{loading ? "Loading courses..." : placeholder}</option>
        {courses
          .filter((course) => {
            if (excludeIds?.includes(course.course_id)) return false;
            if (parentsOnly && course.parent_course_id) return false;
            return true;
          })
          .map((course) => (
            <option key={course.course_id} value={course.course_id}>
              {course.course_number} - {course.name}
            </option>
          ))}
      </select>
      {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
    </div>
  );
}
