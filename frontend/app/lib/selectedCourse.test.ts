import { beforeEach, describe, expect, it } from "vitest";
import { readSelectedCourse, writeSelectedCourse } from "./selectedCourse";

describe("selected course storage", () => {
  beforeEach(() => localStorage.clear());

  it("round-trips a course id and clears it", () => {
    expect(readSelectedCourse()).toBeUndefined();
    writeSelectedCourse(4);
    expect(readSelectedCourse()).toBe(4);
    writeSelectedCourse(undefined);
    expect(readSelectedCourse()).toBeUndefined();
  });

  it("ignores a corrupt stored value", () => {
    localStorage.setItem("glossias.admin.courseId", "abc");
    expect(readSelectedCourse()).toBeUndefined();
    localStorage.setItem("glossias.admin.courseId", "-3");
    expect(readSelectedCourse()).toBeUndefined();
  });
});
