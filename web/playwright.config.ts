import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  workers: 1,
  reporter: "list",
  globalSetup: "./e2e/global-setup.ts",
  use: {
    baseURL: "http://127.0.0.1:18886",
    browserName: "chromium",
    launchOptions: {
      executablePath:
        process.env.LOCALOPS_E2E_CHROMIUM ||
        (process.env.CI ? undefined : "/usr/bin/chromium"),
      chromiumSandbox: true,
    },
  },
});
