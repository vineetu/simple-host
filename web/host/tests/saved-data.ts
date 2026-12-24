import { expect, test, type Page } from "@playwright/test";

async function open(page: Page, list: string) {
  await page.setViewportSize({ width: 390, height: 800 });
  await page.goto("/catalogue.html?id=site-data-" + list);
  await page.waitForSelector("body[data-ready]");
  return page.getByRole("dialog");
}

test.describe("site-data interactions", () => {
  test("visitor text stays literal and booking edits can be undone", async ({ page }) => {
    const d = await open(page, "rows");
    await page.getByRole("button", { name: /View Meera/ }).click();
    await expect(d.getByText("<img src=x onerror=alert(1)>")).toBeVisible();
    await expect(d.locator("img")).toHaveCount(0);
    await d.getByText("Edit row", { exact: true }).click();
    await d.getByLabel("Status").fill("Confirmed");
    await d.getByText("Save").click();
    await expect(page.getByText("Confirmed", { exact: true }).filter({ visible: true })).toHaveCount(1);
    await page.getByText("Undo", { exact: true }).click();
    await expect(page.getByText("Pending", { exact: true }).filter({ visible: true })).toHaveCount(1);
  });

  test("add to an empty table, then confirm deletion", async ({ page }) => {
    const d = await open(page, "rows-empty");
    await page.getByText("Add row").click();
    await d.getByLabel("Name", { exact: true }).fill("Ravi");
    await d.getByText("Add row", { exact: true }).click();
    await page.getByRole("button", { name: /View Ravi/ }).click();
    await d.getByRole("button", { name: /Actions/ }).click();
    await page.getByRole("menuitem", { name: "Delete row" }).click();
    await d.getByText("Delete row", { exact: true }).click();
    await expect(page.getByText("No rows yet.")).toBeVisible();
  });

  test("a name on another page cannot be overwritten by Add", async ({ page }) => {
    const d = await open(page, "values");
    await page.getByText("Add value").click();
    await d.getByLabel("Name").fill("zine");
    await d.getByLabel("Value", { exact: true }).fill("0012");
    await d.getByText("Add value", { exact: true }).click();
    await expect(d.getByRole("alert")).toContainText("already exists");
    await d.getByLabel("Name").fill("account");
    await d.getByText("Add value", { exact: true }).click();
    await page.getByRole("button", { name: /Edit account/ }).click();
    await expect(d.getByLabel("Value", { exact: true })).toHaveValue("0012");
  });

  test("an edit can change format and Undo restores the full JSON value", async ({ page }) => {
    const d = await open(page, "value-json");
    await d.getByLabel("Format").selectOption("text");
    await d.getByLabel("Value", { exact: true }).fill("false");
    await d.getByText("Save").click();
    await expect(page.getByText("false", { exact: true })).toBeVisible();
    await page.getByText("Undo", { exact: true }).click();
    await expect(page.getByText('{"opens":"09:00"}')).toBeVisible();
  });

  test("paging goes back and switching stores closes the list", async ({ page }) => {
    await open(page, "values-page");
    await expect(page.getByText("zine", { exact: true })).toBeVisible();
    await page.getByText("Previous").click();
    await expect(page.getByText("shop_name", { exact: true })).toBeVisible();
    await page.locator("#store").selectOption("guestbook");
    await expect(page.getByRole("button", { name: "Values" })).toHaveAttribute("aria-expanded", "false");
    await expect(page.getByText("shop_name")).toHaveCount(0);
  });

  test("signed-in file links and byte-for-byte replacement", async ({ page }) => {
    const d = await open(page, "files");
    const link = page.getByRole("link", { name: /Open receipts/ });
    const path = "/v1/sites/recipes/storage/files/shop/objects/receipts/a%20%231.pdf";
    await expect(link).toHaveAttribute("href", path);
    await expect(link).toHaveAttribute("target", "_blank");
    await expect(link).toHaveAttribute("rel", "noopener");
    await page.getByText("Upload file", { exact: true }).click();
    const buffer = Buffer.from([0, 12, 255, 31]);
    await d.locator("input[type=file]").setInputFiles({ name: "a.pdf", mimeType: "application/pdf", buffer });
    await d.getByLabel("File path").fill("receipts/a #1.pdf");
    await d.getByText("Upload", { exact: true }).click();
    await d.getByText("Cancel").click();
    await expect(d.getByLabel("File path")).toHaveValue("receipts/a #1.pdf");
    await d.getByText("Upload", { exact: true }).click();
    await page.route("**" + path, (r) => r.fulfill({ json: {} }));
    const sent = page.waitForRequest("**" + path);
    await d.getByText("Replace file", { exact: true }).click();
    const request = await sent;
    expect(request.method()).toBe("PUT");
    expect(request.postDataBuffer()).toEqual(buffer);
    expect(request.headers()["content-type"]).toBe("application/pdf");
    await expect(d).toHaveCount(0);
  });
});
