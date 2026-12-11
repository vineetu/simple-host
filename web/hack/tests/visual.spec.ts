// Every catalogue entry at 390 and 1280 px (the kit's checks; baselines in tests/baseline).
import { expect, test } from "@playwright/test";
import { axe, fitViewport, layout } from "../../kit/tests/checks";
import { catalogueTests } from "../../kit/tests/visual";
import { pageEntries } from "../src/pages/catalogue";
import { NOW } from "../src/catalogue/fixtures";
import { entries } from "./entries";

catalogueTests(entries, NOW);

// The pages the server writes (src/pages/catalogue.ts): opened as they are,
// at the catalogue's clock, with the same checks.
for (const e of pageEntries) {
  for (const width of [390, 1280]) {
    test(`${e.id} @${width}`, async ({ page }) => {
      test.setTimeout(120_000); // the features page is long; axe takes a while on it
      const errors: string[] = [];
      page.on("console", (m) => m.type() === "error" && !e.allow?.test(m.text()) && errors.push(m.text()));
      page.on("pageerror", (err) => errors.push(err.message));
      await page.clock.install({ time: NOW }); // the films' and countdown's timers stay still
      await page.setViewportSize({ width, height: 800 });
      await page.goto(e.page, { waitUntil: "load" });
      await page.evaluate(() => document.fonts.ready);
      const problems = [...errors.map((x) => "console: " + x), ...(await layout(page)), ...(await axe(page))];
      expect(problems, e.title).toEqual([]);
      // A film shows its poster in the picture, not whichever frame it reached.
      await page.evaluate(() =>
        document.querySelectorAll("video").forEach((v) => {
          v.pause();
          v.removeAttribute("src");
          v.querySelectorAll("source").forEach((s) => s.remove());
          v.load();
        }),
      );
      await fitViewport(page);
      await expect(page).toHaveScreenshot(`${e.id}-${width}.png`, { timeout: 30_000 });
    });
  }
}

test("organiser Teams does not flag participants without a team as waiting", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto("/catalogue.html?id=organiser-entries.loaded");
  await page.waitForSelector("body[data-ready]");
  await expect(page.getByRole("link", { name: /^Teams/ }).first()).toHaveAccessibleName("Teams");
});
for (const [id, remaining] of [["judge-home.ask", 10], ["participant-entry.ask", 10], ["organiser-overview.ask-empty", 18]] as const) {
  test(`Ask shows the daily balance in ${id}`, async ({ page }) => {
    await page.goto(`/catalogue.html?id=${id}`);
    await expect(page.getByRole("dialog").getByText(`${remaining} questions left today.`)).toBeVisible();
  });
}

for (const id of ["judge-home.walkthrough", "participant-home.walkthrough", "organiser-overview.walkthrough-1"]) {
  test(`the walkthrough names its replay link in ${id}`, async ({ page }) => {
    await page.goto(`/catalogue.html?id=${id}`);
    const tour = page.getByRole("dialog");
    const next = tour.getByRole("button", { name: "Next" });
    await expect(next).toBeVisible();
    while (await next.isVisible()) await next.click();
    const replay = page.locator('aside a[href*="walkthrough=1"]');
    await expect(tour).toContainText(await replay.innerText());
  });
}

for (const id of ["judge-queue.mixed", "judge-scoring.default"]) {
  test(`judge sees the track name in ${id}`, async ({ page }) => {
    await page.goto(`/catalogue.html?id=${id}`);
    await expect(page.getByText("Payments track", { exact: true })).toBeVisible();
  });
}
