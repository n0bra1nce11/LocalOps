import { test, expect } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";

test("sign-in and overview satisfy automated WCAG A/AA checks", async ({
  page,
}) => {
  await page.goto("/");
  await expect(page.getByLabel("Passphrase")).toBeVisible();
  const signIn = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"])
    .analyze();
  expect(
    signIn.violations.map((violation) => ({
      id: violation.id,
      targets: violation.nodes.map((node) => node.target),
    })),
  ).toEqual([]);
  await page
    .getByLabel("Passphrase")
    .fill("localops disposable browser test passphrase");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByText("Live data", { exact: false })).toBeVisible();
  const overview = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"])
    .analyze();
  expect(
    overview.violations.map((violation) => ({
      id: violation.id,
      targets: violation.nodes.map((node) => node.target),
    })),
  ).toEqual([]);
});

test("module pages and light theme satisfy automated WCAG A/AA checks", async ({
  page,
}) => {
  test.setTimeout(120_000);
  await page.goto("/");
  await page
    .getByLabel("Passphrase")
    .fill("localops disposable browser test passphrase");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByText("Live data", { exact: false })).toBeVisible();
  for (const name of [
    "System",
    "Ports",
    "Processes",
    "Docker",
    "Services",
    "Storage",
    "Network",
    "Activity",
    "Settings",
  ]) {
    await page.getByRole("button", { name, exact: true }).click();
    await expect(page.locator(".topbar h1")).toHaveText(name);
    const result = await new AxeBuilder({ page })
      .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"])
      .analyze();
    expect(
      result.violations.map((violation) => ({
        page: name,
        id: violation.id,
        targets: violation.nodes.slice(0, 3).map((node) => node.target),
        count: violation.nodes.length,
      })),
    ).toEqual([]);
  }
  await page.getByRole("button", { name: "Switch to light theme" }).click();
  const light = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"])
    .analyze();
  expect(
    light.violations.map((violation) => ({
      id: violation.id,
      targets: violation.nodes.slice(0, 3).map((node) => node.target),
      count: violation.nodes.length,
    })),
  ).toEqual([]);
});

test("core dashboard controls work from the keyboard", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByLabel("Passphrase")).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(page.getByLabel("Passphrase")).toBeFocused();
  await page.keyboard.type("localops disposable browser test passphrase");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("button", { name: "Sign in" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { name: "Overview" })).toBeVisible();

  const skip = page.getByRole("link", { name: "Skip to main content" });
  await page.keyboard.press("Tab");
  await expect(skip).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.locator("main.workspace")).toBeFocused();

  const overview = page.getByRole("button", { name: "Overview", exact: true });
  await overview.focus();
  await page.keyboard.press("Tab");
  await expect(
    page.getByRole("button", { name: "System", exact: true }),
  ).toBeFocused();
  const ports = page.getByRole("button", { name: "Ports", exact: true });
  await ports.focus();
  await page.keyboard.press("Enter");
  await expect(page.locator(".topbar h1")).toHaveText("Ports");
  const search = page.getByRole("searchbox", {
    name: "Search ports or processes",
  });
  await search.focus();
  await page.keyboard.type("9876");
  await expect(search).toHaveValue("9876");
  const theme = page.getByRole("button", { name: "Switch to light theme" });
  await theme.focus();
  await page.keyboard.press("Enter");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");

  const keyboard = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"])
    .analyze();
  expect(
    keyboard.violations.map((violation) => ({
      id: violation.id,
      targets: violation.nodes.map((node) => node.target),
    })),
  ).toEqual([]);
});
