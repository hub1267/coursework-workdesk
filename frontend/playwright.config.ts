import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "tests",
  timeout: 90000,
  workers: 1,
  use: {
    baseURL: "http://127.0.0.1:18089",
    viewport: { width: 1672, height: 941 },
  },
  expect: { timeout: 6000 },
});
