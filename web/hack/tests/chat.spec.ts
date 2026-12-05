// Exercise the embedded pages over their normal host message transport.
import { readFileSync } from "node:fs";
import { expect, test, type Page } from "@playwright/test";

test.use({ actionTimeout: 10_000 });
type Payload = Record<string, unknown>;
const fixture = new URL("../../../next/products/hack/tools/screens/", import.meta.url);
const source = (file: string) => readFileSync(new URL(file, fixture), "utf8");

async function openCard(page: Page, name: string, initial: Payload, tools: Record<string, Payload>, theme: string) {
  const prefix = "hack-" + name;
  const html = source(prefix + ".html").replaceAll("__NONCE__", "test-nonce")
    .replace("__ORIGIN__", "https://hack.test")
    .replace("__STYLE__", () => source(prefix + "-kit.css") + source("host.css"))
    .replace("__BRIDGE__", () => source("bridge.js"))
    .replace("__BUNDLE__", () => source(prefix + "-bundle.js"))
    .replace("__VIEW__", () => source(prefix + "-view.js"));
  await page.route("https://frame.test/**", (r) => r.fulfill({ contentType: "text/html", body: html }));
  await page.goto("about:blank");
  await page.evaluate(({ initial, tools, theme }) => {
    const frame = document.createElement("iframe");
    frame.style.cssText = "border:0;width:100%;height:95vh";
    window.addEventListener("message", ({ data, source }) => {
      if (source !== frame.contentWindow) return;
      const send = (msg: Record<string, unknown>) => frame.contentWindow!.postMessage({ jsonrpc: "2.0", ...msg }, "*");
      switch (data.method) {
        case "ui/initialize":
          send({ id: data.id, result: { hostContext: { theme, displayMode: "inline", availableDisplayModes: ["inline", "fullscreen"],
            styles: { variables: { "--color-background-primary": theme === "dark" ? "#171717" : "#ffffff", "--color-text-secondary": theme === "dark" ? "#dddddd" : "#333333" } } } } }); break;
        case "ui/notifications/initialized":
          send({ method: "ui/notifications/tool-result", params: { structuredContent: initial } }); break;
        case "ui/request-display-mode":
          send({ id: data.id, result: { mode: data.params.mode } }); break;
        case "tools/call":
          send({ id: data.id, result: { structuredContent: tools[data.params.name] || {} } }); break;
      }
    });
    document.body.append(frame);
    frame.src = "https://frame.test/screen";
  }, { initial, tools, theme });
  return page.frameLocator("iframe");
}

const event = { slug: "fair", title: "Science fair", url: "https://fair.hack.test", stage: "judging", tracks: [{ slug: "city", name: "City life" }] };
const second = { team_id: "id-b", team: { slug: "second", name: "Second team" }, title: "Project Two",
  track: "city", one_line: "Count garden birds", fields: { audience: "Gardeners", problem: "Missing counts",
    tools: '["Binoculars"]', maturity: "partial", description: "We built a garden counter." },
  evidence: { video_url: "https://video.example/demo", code_url: "https://code.example/demo" }, has_screenshot: true };
const queue = { queue: [{ team_id: "id-a", team: { slug: "first", name: "First team" }, title: "Project One" }, second], scoring_open: true, left: 2 };

for (const [width, theme] of [[390, "dark"], [1280, "light"]] as const) {
  test(`judge opens the requested entry and its evidence at ${width}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 850 });
    const view = { slug: event.slug, team: "second", view: "score", event: { event }, queue };
    const tools = { hack_get_judge_queue: queue, hack_get_rubric: { criteria: [{ id: "c", name: "Originality", weight: 100, max_points: 5 }] },
      hack_get_entry_screenshot: { content_type: "image/png", content_base64: "iVBORw0KGgoAAAANSUhEUgAAAHgAAABACAIAAABeLyRFAAAAnUlEQVR42u3csQ2AIBRAQTFOxih0TkTnKKzBCAxB4w4mENR7PQWXHwINoba+aXw7AtCgBRo0aIEGLdCrdvx58ymXx2uvM5poRwdogQYt0KBBCzRovfwJPvNlbKIdHQINWqBBg9bge/Qnr7cmGrRAgxZo0KAFGrRAgwYt0KBBIwANWqBBgxZo0AINGrRmFHzHZqJBCzRo0AINWqBX7QYGtw73Txnt2gAAAABJRU5ErkJggg==" } };
    const frame = await openCard(page, "judge", view, tools, theme);
    await expect(frame.getByText("Requested team: second")).toBeVisible();
    await expect(frame.getByRole("radio")).toHaveCount(0);
    await frame.getByRole("button", { name: "Open fullscreen" }).click();
    await expect(frame.getByRole("heading", { name: "Project Two" })).toBeVisible();
    await frame.getByText("More detail from the team", { exact: true }).click();
    for (const text of ["Gardeners", "Missing counts", "Count garden birds", "Binoculars", "We built a garden counter.", "City life track", "Partly working"]) {
      await expect(frame.getByText(text, { exact: true }).first()).toBeVisible();
    }
    await expect(frame.locator('a[href="https://video.example/demo"]').first()).toBeVisible();
    await expect(frame.locator('a[href="https://code.example/demo"]').first()).toBeVisible();
    const screenshot = frame.locator("#jsc-shot");
    await expect(screenshot).toBeVisible();
    expect(await screenshot.evaluate(async (image: HTMLImageElement) => {
      await image.decode();
      return [image.naturalWidth, image.naturalHeight];
    })).toEqual([120, 64]);
    await expect(frame.locator(".crit .w").first()).toHaveCSS("color", theme === "dark" ? "rgb(221, 221, 221)" : "rgb(51, 51, 51)");
    const contrast = await frame.locator(".crit .w").first().evaluate((label) => {
      const light = (css: string) => {
        const channels = css.match(/\d+/g)!.slice(0, 3).map((value) => {
          const s = Number(value) / 255;
          return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
        });
        return channels[0] * 0.2126 + channels[1] * 0.7152 + channels[2] * 0.0722;
      };
      let surface: Element = label;
      while (surface.parentElement && getComputedStyle(surface).backgroundColor === "rgba(0, 0, 0, 0)") surface = surface.parentElement;
      const background = light(getComputedStyle(surface).backgroundColor);
      const foreground = light(getComputedStyle(label).color);
      return (Math.max(background, foreground) + 0.05) / (Math.min(background, foreground) + 0.05);
    });
    expect(contrast).toBeGreaterThanOrEqual(4.5);
    await page.screenshot({ path: test.info().outputPath("judge.png") });
    await frame.getByRole("link", { name: "Rubric & brief" }).click();
    await frame.getByRole("button", { name: /Back/ }).click();
    await expect(frame.getByRole("heading", { name: "Project Two" })).toBeVisible();
    await page.evaluate((v) => document.querySelector("iframe")!.contentWindow!.postMessage({
      jsonrpc: "2.0", method: "ui/notifications/tool-result", params: { structuredContent: v }
    }, "*"), { ...view, team: "unavailable" });
    await expect(frame.getByRole("alert")).toHaveText("This team is unavailable in your judging queue.");
    await expect(frame.getByRole("radio")).toHaveCount(0);
    await page.evaluate(() => document.querySelector("iframe")!.contentWindow!.postMessage({
      jsonrpc: "2.0", method: "ui/notifications/host-context-changed", params: { displayMode: "inline" }
    }, "*"));
    await expect(frame.getByRole("button", { name: "Open fullscreen" })).toHaveCount(0);
  });

  test(`organiser sees admissions, live ties and changed standings at ${width}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 850 });
    const detail = { event: { ...event, stage: "results" }, organiser: { counts: { participants: 2 } } };
    const view = { slug: event.slug, event: detail, view: "people" };
    const rows = [{ team_id: "a", team_name: "First team", rank: 1, total: 5, tied: true },
      { team_id: "b", team_name: "Second team", rank: 1, total: 5, tied: true }];
    const tools = { hack_show_organiser: view, hack_get_event: detail,
      hack_get_people: { organisers: [{ name: "Mina", user_id: "m" }], people: [
        { name: "Ari", user_id: "a", role: "participant", status: "waiting" }, { name: "Jules", user_id: "j", role: "participant", status: "turned_down" }] },
      hack_preview_results: { results: null, standings: rows } };
    const frame = await openCard(page, "organiser", view, tools, theme);
    await expect(frame.getByRole("navigation")).toHaveCount(0);
    await frame.getByRole("button", { name: "Open fullscreen" }).click();
    await expect(frame.getByText("Mina", { exact: true })).toBeVisible();
    await expect(frame.getByRole("heading", { name: "Ari" })).toBeVisible();
    await expect(frame.locator("#people-list .r").filter({ hasText: "Jules" })).toContainText("Not approved");
    await page.screenshot({ path: test.info().outputPath("organiser.png") });
    await frame.locator('[data-app-view="overview"]').click();
    await frame.locator("#ov-next-move").click();
    await expect(frame.getByRole("cell", { name: "Second team", exact: true })).toBeVisible();
    const published = { ...detail, event: { ...detail.event, results_published: true } };
    const after = { ...view, view: "overview", event: published };
    const changed = await openCard(page, "organiser", after, { ...tools, hack_get_event: published,
      hack_preview_results: { results: rows, standings: [{ ...rows[0], total: 6 }, rows[1]] } }, theme);
    await changed.getByRole("button", { name: "Open fullscreen" }).click();
    await expect(changed.locator("#ov-next-move")).toHaveText("Publish again");
    await expect(changed.locator("#ov-end-target")).toContainText("three idle months");
    await changed.locator("#ov-end").click();
    await expect(changed.getByRole("dialog")).toContainText("seven days");
  });
}
