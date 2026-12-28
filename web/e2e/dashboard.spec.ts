import { test, expect } from "@playwright/test";

test("signs in, reads real local modules, and signs out", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "LocalOps" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Ports" })).toHaveCount(0);
  await page
    .getByLabel("Passphrase")
    .fill("localops disposable browser test passphrase");
  const streamResponse = page.waitForResponse((response) =>
    response.url().endsWith("/api/v1/system/events"),
  );
  await page.getByRole("button", { name: "Sign in" }).click();
  expect((await streamResponse).headers()["content-type"]).toContain(
    "text/event-stream",
  );
  await expect(page.getByRole("heading", { name: "Overview" })).toBeVisible();
  await expect(page.getByText("Live data", { exact: false })).toBeVisible();
  await page.getByRole("button", { name: "Storage", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Mounted filesystems" }),
  ).toBeVisible();
  await expect(page.locator("tbody tr").first()).toBeVisible();
  await page.getByRole("button", { name: "Sign out" }).click();
  await expect(page.getByLabel("Passphrase")).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Storage", exact: true }),
  ).toHaveCount(0);
});

test("renders light theme and mobile navigation without page overflow", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/");
  await page
    .getByLabel("Passphrase")
    .fill("localops disposable browser test passphrase");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("heading", { name: "Overview" })).toBeVisible();
  await page.getByRole("button", { name: "Switch to light theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  const clippedMeters = await page.locator(".meter-row").evaluateAll(
    (rows) =>
      rows.filter((row) => {
        const value = row.querySelector(".meter-value");
        return (
          value &&
          value.getBoundingClientRect().right >
            row.getBoundingClientRect().right + 1
        );
      }).length,
  );
  expect(clippedMeters).toBe(0);
  await page.getByRole("button", { name: "Ports", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Ports" })).toBeVisible();
  const width = await page.evaluate(() => ({
    document: document.documentElement.scrollWidth,
    viewport: window.innerWidth,
  }));
  expect(width.document).toBeLessThanOrEqual(width.viewport + 1);
});

test("measures a cold authenticated dashboard render", async ({
  page,
  browser,
}) => {
  await page.goto("/");
  await page
    .getByLabel("Passphrase")
    .fill("localops disposable browser test passphrase");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByText("Live data", { exact: false })).toBeVisible();
  const context = await browser.newContext({
    storageState: await page.context().storageState(),
  });
  try {
    const fresh = await context.newPage();
    const start = performance.now();
    await fresh.goto("/");
    await expect(fresh.getByText("Live data", { exact: false })).toBeVisible();
    console.log(
      `cold authenticated dashboard: ${Math.round(performance.now() - start)} ms`,
    );
  } finally {
    await context.close();
  }
});

test("saves a local port baseline and opts into a disk alert rule", async ({
  page,
}) => {
  await page.goto("/");
  await page
    .getByLabel("Passphrase")
    .fill("localops disposable browser test passphrase");
  await page.getByRole("button", { name: "Sign in" }).click();
  await page.getByRole("button", { name: "Ports", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Listening port baseline" }),
  ).toBeVisible();
  await page
    .getByRole("button", { name: /^(Save|Replace) port baseline$/ })
    .click();
  await page
    .getByLabel("Type SAVE PORT BASELINE to confirm")
    .fill("SAVE PORT BASELINE");
  await page.getByRole("button", { name: "Confirm baseline" }).click();
  await expect(
    page.getByRole("status").getByText("Port baseline saved."),
  ).toBeVisible();
  await page.getByRole("button", { name: "Settings", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Alert rules" }),
  ).toBeVisible();
  await page.getByLabel("Disk usage above 90%").check();
  await page.getByRole("button", { name: "Save alert rules" }).click();
  await expect(page.getByText("Alert rules saved.")).toBeVisible();
  await page.getByRole("button", { name: "System", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "What changed?" }),
  ).toBeVisible();
});
