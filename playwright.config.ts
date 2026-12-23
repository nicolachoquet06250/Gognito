import { defineConfig } from "@playwright/test";

const base = (process.env.BASE_PATH || "/").replace(/\/$/, "") + "/";
const baseURL = new URL(base, "http://127.0.0.1:4337").href;
export default defineConfig({
  testDir: "./tests/e2e",
  forbidOnly: true,
  workers: 1,
  reporter: [["list"], ["html", { open: "never" }]],
  use: {
    baseURL,
    browserName: "chromium",
    launchOptions: {
      executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH,
    },
    permissions: ["clipboard-read", "clipboard-write"],
    reducedMotion: "reduce",
    trace: "retain-on-failure",
  },
  webServer: {
    command:
      'vite preview --outDir dist --host 127.0.0.1 --port 4337 --strictPort --base "$BASE_PATH"',
    env: { BASE_PATH: base },
    gracefulShutdown: { signal: "SIGTERM", timeout: 5000 },
    url: baseURL,
  },
});
