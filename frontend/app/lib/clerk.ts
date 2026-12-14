/**
 * The one place the app imports Clerk from. Everything else uses
 * `~/lib/clerk`, so the dev bypass (see vite.config.ts) swaps a single module.
 */
export * from "@clerk/react-router";
