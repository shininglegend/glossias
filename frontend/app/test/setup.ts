import "@testing-library/jest-dom/vitest";
import { afterEach } from "vitest";

// Remembered picks (the selected course) must not leak between tests.
afterEach(() => {
  try {
    localStorage.clear();
  } catch {
    // Not every test environment has storage.
  }
});
