import { test, expect } from "@playwright/test";

test.beforeEach(async ({ page }) => {
  await page.addStyleTag({
    content: "*, *::before, *::after { animation: none !important; transition: none !important; caret-color: transparent !important; }",
  });
});

async function waitForStablePage(page: import("@playwright/test").Page) {
  await page.evaluate(() => document.fonts?.ready);
  await page.waitForLoadState("networkidle");
  await expect(page.locator("body")).toBeVisible();
}

async function captureActualScreenshot(
  page: import("@playwright/test").Page,
  filename: string,
) {
  await page.screenshot({ path: `tests/screenshots/${filename}`, fullPage: true });
}

test("front page", async ({ page }) => {
  await page.goto("/");
  await waitForStablePage(page);
  await captureActualScreenshot(page, "frontpage.png");
});

test("music board", async ({ page }) => {
  await page.goto("/#board/music");
  await waitForStablePage(page);
  await captureActualScreenshot(page, "board.png");
});

test("thread route", async ({ page }) => {
  await page.goto("/#thread/essential-post-punk");
  await waitForStablePage(page);
  await captureActualScreenshot(page, "thread.png");
});
