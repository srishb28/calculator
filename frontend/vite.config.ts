import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

// The API runs separately on :8080. Proxying keeps the browser on a single
// origin, so no CORS configuration is needed anywhere.
const backend = "http://localhost:8080";

export default defineConfig({
  plugins: [react()],
  server: { proxy: { "/api": backend, "/health": backend } },
  test: {
    environment: "jsdom",
    setupFiles: "./src/setupTests.ts",
    coverage: {
      provider: "v8",
      include: ["src/**/*.{ts,tsx}"],
      exclude: ["src/main.tsx", "src/setupTests.ts", "src/vite-env.d.ts", "src/**/*.test.{ts,tsx}"],
      reporter: ["text"],
    },
  },
});
