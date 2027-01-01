import path from "node:path";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

// Inline projects do not inherit the root Vite `resolve` or `plugins`
// options, so every project entry repeats them via the consts below.
const alias = {
  "@": path.resolve(import.meta.dirname, "./src"),
};

export default defineConfig({
  plugins: [react()],
  test: {
    env: {
      NEXT_PUBLIC_FRONTEND_APP_URL: "http://localhost:3000",
      NEXT_PUBLIC_FRONTEND_LANDER_URL: "http://localhost:3001",
      NEXT_PUBLIC_BACKEND_API_URL: "http://localhost:8080",
    },
    coverage: {
      provider: "v8",
      include: ["src/**"],
      exclude: ["src/test/**", "src/**/*.test.*", "src/**/*.bench.ts"],
    },
    projects: [
      {
        plugins: [react()],
        resolve: { alias },
        test: {
          name: "unit",
          globals: false,
          // `src/**/*.test.{ts,tsx}` also suffix-matches `*.fuzz.test.ts` and
          // `*.integration.test.ts`, which belong to the node/fuzz and
          // jsdom+MSW/integration projects; exclude them to keep the
          // partition exclusive.
          include: ["src/**/*.test.{ts,tsx}"],
          exclude: ["src/**/*.fuzz.test.ts", "src/**/*.integration.test.ts"],
          environment: "jsdom",
          setupFiles: ["src/test/setup.ts"],
          benchmark: { include: [] },
        },
      },
      {
        plugins: [react()],
        resolve: { alias },
        test: {
          name: "fuzz",
          globals: false,
          include: ["src/**/*.fuzz.test.ts"],
          environment: "node",
          testTimeout: 10000,
          benchmark: { include: [] },
        },
      },
      {
        plugins: [react()],
        resolve: { alias },
        test: {
          name: "integration",
          globals: false,
          include: ["src/**/*.integration.test.ts"],
          environment: "jsdom",
          setupFiles: ["src/test/setup.ts", "src/test/setup-msw.ts"],
          benchmark: { include: [] },
        },
      },
      {
        plugins: [react()],
        resolve: { alias },
        test: {
          name: "bench",
          globals: false,
          // Bench files run via `vitest bench` (benchmark mode) only; a plain
          // `vitest run` selects test-mode includes, so this project stays
          // empty there and `src/**/*.bench.ts` is matched by
          // `benchmark.include`.
          include: [],
          environment: "node",
          benchmark: { include: ["src/**/*.bench.ts"] },
        },
      },
    ],
  },
});
