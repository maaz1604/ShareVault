import { test, expect } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { readFile } from "node:fs/promises";
test("share and revoke", async ({ page, browser }) => {
  await page.goto("/register");
  await page.getByLabel("Name").fill("Sam");
  await page.getByLabel("Email").fill(randomUUID() + "@example.org");
  await page.getByLabel("Password").fill(randomUUID());
  await page.getByRole("button", { name: "Create account" }).click();
  await page
    .locator("input[type=file]")
    .setInputFiles({
      name: "example.txt",
      mimeType: "text/plain",
      buffer: Buffer.from("hello"),
    });
  await page.getByTitle("Share", { exact: true }).click();
  await page.getByText("Generate link").click();
  const url = await page.getByLabel("Public link").inputValue();
  const recipient = await browser.newPage({
    viewport: { width: 375, height: 800 },
  });
  await recipient.goto(url);
  const event = recipient.waitForEvent("download");
  await recipient.getByRole("button", { name: "Download file" }).click();
  expect(await readFile(await (await event).path(), "utf8")).toBe("hello");
  await page.getByText("Revoke").click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await recipient.reload();
  await expect(recipient.getByText("Link unavailable")).toBeVisible();
  await recipient.close();
  await page.reload();
  await expect(page.getByText("Welcome back")).toBeVisible();
});
