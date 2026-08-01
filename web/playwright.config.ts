import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./tests",
  testIgnore: "tests/unit/**",
  use: { baseURL: process.env.BASE_URL ?? "http://localhost:8080", channel: "chromium", ignoreHTTPSErrors: true, trace: "retain-on-failure" },
});
