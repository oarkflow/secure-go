import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./tests/e2e",
  timeout: 30_000,
  webServer: [
    {
      command: "go run . -config config.e2e.json -addr :8444",
      cwd: ".",
      port: 8444,
      reuseExistingServer: false,
    },
    {
      command: "VITE_SECURE_HTTP_BACKEND_URL=http://127.0.0.1:8444 npm run dev -- --host 127.0.0.1 --port 5174",
      cwd: ".",
      port: 5174,
      reuseExistingServer: false,
    },
  ],
  use: {
    baseURL: "http://127.0.0.1:5174",
    headless: true,
  },
});
