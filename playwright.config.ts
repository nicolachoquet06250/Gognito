import { defineConfig } from "@playwright/test";

const baseURL = "http://127.0.0.1:4337";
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
      "python3 -m http.server 4337 --bind 127.0.0.1 --directory dist",
    url: baseURL,
  },
});
