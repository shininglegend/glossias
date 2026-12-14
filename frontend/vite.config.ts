import { reactRouter } from "@react-router/dev/vite";
import tailwindcss from "@tailwindcss/vite";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";

// Dev-only sign-in bypass: `npm run dev:bypass`. Swaps Clerk for a stub that
// reports a signed-in user and has the dev proxy send the backend's `dev_auth`
// header (honoured only when the backend runs with DEV_USER). `command ===
// "serve"` keeps it out of every build.
const DEV_BYPASS_HEADER = "12345678";

export default defineConfig(({ command }) => {
  const bypass =
    command === "serve" &&
    process.env.VITE_DEV_BYPASS === "1" &&
    !process.env.VITEST;
  return {
    plugins: [tailwindcss(), !process.env.VITEST && reactRouter()].filter(
      Boolean,
    ) as any,
    resolve: {
      // Resolve the `~/*` alias from tsconfig.json natively (Vite 8+).
      tsconfigPaths: true,
      alias: bypass
        ? [
            {
              find: /^~\/lib\/clerk$/,
              replacement: fileURLToPath(
                new URL("./app/dev/clerkStub.tsx", import.meta.url),
              ),
            },
          ]
        : [],
    },
    optimizeDeps: {
      // SPA mode has no index.html for Vite to scan, so without entries every
      // dependency is discovered while pages load. A route that brings a new
      // one (the worksheet editor's dnd-kit and TipTap) then re-bundles the
      // deps mid-session, and a browser holding the old bundles (Safari caches
      // them as immutable) breaks until a hard reload. Scanning every route up
      // front bundles all deps once, at startup.
      entries: ["app/root.tsx", "app/routes/**/*.tsx", "!app/**/*.test.tsx"],
    },
    test: {
      globals: true,
      environment: "happy-dom",
      setupFiles: ["./app/test/setup.ts"],
    },
    server: {
      proxy: {
        "/api": {
          target: "http://localhost:8080",
          changeOrigin: true,
          configure: (proxy, options) => {
            proxy.on("proxyReq", (proxyReq, req, res) => {
              // Explicitly preserve Authorization header
              if (req.headers.authorization) {
                proxyReq.setHeader("Authorization", req.headers.authorization);
              }
              if (bypass) proxyReq.setHeader("dev_auth", DEV_BYPASS_HEADER);
            });
          },
        },
      },
    },
  };
});
