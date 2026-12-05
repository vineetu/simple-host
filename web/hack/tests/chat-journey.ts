// Exercise the actions exposed by the two shipped cards. Every call, including
// a refresh after a write, goes through the signed-in person's MCP connection.
import { expect, type FrameLocator, type Page } from "@playwright/test";
import { openCard, screenshot, type Payload } from "./chat-host";

type Account = {
  page: Page;
  setOperator(enabled: boolean): void;
  read(path: string): Promise<Payload>;
  call(name: string, args: Payload): Promise<{ structuredContent: Payload; isError?: boolean; content: { text?: string }[] }>;
};

function omittedFields(raw: unknown, projected: unknown, path: string[] = []): string[][] {
  if (!raw || typeof raw !== "object" || !projected || typeof projected !== "object") return [];
  const result = projected as Payload;
  return Object.entries(raw).flatMap(([key, value]) => {
    const child = [...path, key];
    return key in result ? omittedFields(value, result[key], child) : [child];
  });
}

async function observeCard(actor: Account, errors: string[], invoked: Set<string>) {
  await actor.page.exposeFunction("callScreenTool", async (name: string, args: Payload) => {
    invoked.add(name);
    const r = await actor.call(name, args);
    if (r.isError) errors.push(name + ": " + r.content[0].text);
    const path = "/v1/hack/events/" + args.slug;
    const reads: Record<string, string> = {
      hack_get_event: "", hack_get_teams: "/teams", hack_get_people: "/people", hack_get_rubric: "/rubric",
      hack_get_judging_dashboard: "/judging/dashboard", hack_get_judge_queue: "/judge/queue", hack_preview_results: "/results",
    };
    let raw: Payload = {};
    if (name in reads) raw = await actor.read(path + reads[name]);
    if (name === "hack_show_organiser" || name === "hack_show_judge") raw.event = await actor.read(path);
    if (name === "hack_show_judge") raw.queue = await actor.read(path + "/judge/queue");
    return { ...r, omitted: omittedFields(raw, r.structuredContent) };
  });
  actor.page.on("pageerror", e => errors.push(e.message));
  actor.page.on("console", m => {
    if (m.type() === "error") errors.push(m.text());
  });
  await actor.page.context().grantPermissions(["clipboard-read", "clipboard-write"], { origin: "https://frame.test" });
  // Catch exceptions swallowed by screen renderers and click handlers too.
  const cdp = await actor.page.context().newCDPSession(actor.page);
  const scripts = new Set<string>();
  cdp.on("Debugger.scriptParsed", e => { if (e.url === "https://frame.test/screen") scripts.add(e.scriptId); });
  cdp.on("Debugger.paused", async e => {
    if (scripts.has(e.callFrames[0].location.scriptId)) errors.push(e.data?.description || e.reason);
    await cdp.send("Debugger.resume");
  });
  await cdp.send("Debugger.enable");
  await cdp.send("Debugger.setPauseOnExceptions", { state: "all" });
  await actor.page.addInitScript(() => {
    // Observe every property read, including reads followed by a silent fallback.
    window.addEventListener("message", ({ data }) => {
      const result = data.result || data.params;
      if (!data.toolName || !result?.structuredContent) return;
      // Optional fields can be absent for this role or stage. A presence
      // check must still fail if projection discarded a value the route supplied.
      const watch = (target: Payload, omitted: string[][], prefix: string): Payload => {
        const missing = new Set(omitted.filter(path => path.length === 1).map(path => path[0]));
        for (const [child, value] of Object.entries(target)) {
          if (value && typeof value === "object") {
            const paths = omitted.filter(path => path[0] === child).map(path => path.slice(1));
            target[child] = watch(value as Payload, paths, prefix + child + ".");
          }
        }
        const report = (key: string) => console.error(data.toolName + " reply lacks " + prefix + key);
        return new Proxy(target, {
          get(obj, key) {
            if (typeof key === "string" && key !== "then" && !(key in obj)) report(key);
            return Reflect.get(obj, key);
          },
          has(obj, key) {
            if (typeof key === "string" && missing.has(key)) report(key);
            return Reflect.has(obj, key);
          },
        });
      };
      result.structuredContent = watch(result.structuredContent, result.omitted || [], "");
    });
  });
}

async function scoreTeams(queue: FrameLocator, width: number) {
  const scoreEntry = async () => {
    const groups = queue.getByRole("radiogroup");
    await expect(groups.first()).toBeVisible();
    for (const group of await groups.all()) {
      const chip = group.getByRole("radio").last();
      await chip.click();
      await expect(chip).not.toHaveAttribute("aria-disabled", "true");
    }
  };
  await queue.locator('[data-tab="conflicts"]').click();
  await queue.locator("[data-declare-conflict]").first().click();
  await queue.locator("[data-confirm]").click();
  await expect(queue.locator("[data-remove-conflict]")).toHaveCount(1);
  await queue.locator('[data-tab="conflicts"]').click();
  await queue.locator("[data-remove-conflict]").click();
  await queue.locator("[data-confirm]").click();
  await expect(queue.locator("[data-remove-conflict]")).toHaveCount(0);
  await queue.locator('[data-tab="to-score"]').click();
  const shot = queue.locator("[data-shot]").first();
  await shot.click();
  await expect(queue.locator(".site-frame img:visible")).toBeVisible();
  await shot.click();
  const firstRow = queue.locator('[data-panel="to-score"] .r').first();
  const first = await firstRow.locator(".main b").innerText();
  const second = first === "Our project" ? "Zebra project" : "Our project";
  await firstRow.getByRole("link", { name: "Score this team" }).click();
  for (const title of [first, second]) {
    await expect(queue.getByRole("heading", { name: title })).toBeVisible();
    if (title === "Our project") {
      await queue.getByText("More detail from the team", { exact: true }).click();
      for (const link of await queue.locator('a[target="_blank"]').all()) await link.click();
      // The wide layout shows the score alongside the entry.
      if (width === 390) await queue.locator("#jsc-goscore").click();
      await queue.getByRole("link", { name: "Rubric & brief" }).click();
      await expect(queue.getByRole("heading", { name: "Rubric & brief" })).toBeVisible();
      await queue.locator("[data-app-back]").click();
      await expect(queue.getByRole("heading", { name: title })).toBeVisible();
    }
    await scoreEntry();
    if (title === first) {
      await queue.locator("#jsc-comment").fill("Nice work");
      await queue.locator("#jsc-next").click();
    }
  }
  await queue.locator("#jsc-prev").click();
  await expect(queue.getByRole("heading", { name: first })).toBeVisible();
  await queue.locator("#jsc-next").click();
  await expect(queue.getByRole("heading", { name: second })).toBeVisible();
  await queue.getByRole("button", { name: "Save & finish" }).click();
  await queue.locator('[data-tab="scored"]').click();
  await expect(queue.getByRole("link", { name: "Edit your score" })).toHaveCount(2);
  await queue.locator('[data-panel="scored"] .r').filter({ hasText: "Our project" }).getByRole("link", { name: "Edit your score" }).click();
  await expect(queue.getByRole("heading", { name: "Our project" })).toBeVisible();
  await queue.locator("#jsc-conflict").click();
  await queue.locator("[data-confirm]").click();
  await expect(queue.getByRole("heading", { name: "Zebra project" })).toBeVisible();
  await queue.getByRole("link", { name: /My teams/ }).click();
  await queue.locator('[data-tab="conflicts"]').click();
  await queue.locator("[data-remove-conflict]").click();
  await queue.locator("[data-confirm]").click();
  await expect(queue.locator("[data-remove-conflict]")).toHaveCount(0);
}

// Opening a tab consumes the original show result. Switching tabs asks the
// adapter to refresh it. Exercise each screen through both paths.
async function checkOrganiserContext(actor: Account, slug: string, width: number, inspection: boolean | undefined, notice?: string) {
  const show = await actor.call("hack_show_organiser", { slug });
  expect((show.structuredContent.event as Payload).admin_view).toBe(inspection);
  const views = ["overview", "people", "judging"];
  const check = async (frame: FrameLocator, view: string) => {
    // A tab change rereads several MCP tools before the navigation is repainted.
    await expect(frame.locator(`[data-app-view="${view}"]`)).toHaveAttribute("aria-current", "page", { timeout: 20_000 });
    const banner = frame.getByText(/viewing as (a )?platform admin/i);
    if (inspection) await expect(banner).toBeVisible();
    else await expect(banner).toHaveCount(0);
    const controls = view === "overview" ? ["#ov-change-stage", "#ov-next-move"]
      : view === "people" ? ["[data-remove-person]"] : ["#jg-conflicts-card button[type=submit]"];
    for (const selector of controls) {
      const control = frame.locator(selector).first();
      if (inspection) await expect(control).toBeDisabled();
      else await expect(control).toBeEnabled();
    }
    if (view === "overview" && notice) await expect(frame.getByText(notice, { exact: false })).toBeVisible();
  };
  for (const [i, view] of views.entries()) {
    const frame = await openCard(actor.page, "organiser", { slug, view }, {}, width === 390 ? "dark" : "light", true);
    await frame.getByRole("button", { name: "Open fullscreen" }).click();
    await check(frame, view);
    const next = views[(i + 1) % views.length];
    await frame.locator(`[data-app-view="${next}"]`).click();
    await check(frame, next);
  }
}

export async function chatJourney(account: (name: string) => Promise<Account>, width: number) {
  const slug = "chat-" + width;
  const org = await account("chat-orga");
  const judge = await account("chat-judge");
  const member = await account("chat-builder");
  const run = async (p: Account, name: string, args: Payload = {}) => {
    const result = await p.call("hack_" + name, { slug, ...args });
    expect(result.isError, name + " " + (result.isError ? result.content[0].text : "")).not.toBe(true);
    return result.structuredContent;
  };
  await run(org, "create_event", { title: "In-chat event" });
  const links = (await run(org, "get_event")).organiser as Record<string, string>;
  const extra = await account("chat-extra");
  const second = await account("chat-second");
  const joinCode = links.join_url.split("/").pop();
  await run(judge, "accept_link", { kind: "judge", code: links.judge_url.split("/").pop(), accept_coc: true });

  const errors: string[] = [];
  const invoked = new Set<string>();
  for (const actor of [org, judge]) await observeCard(actor, errors, invoked);
  const open = async (role: "organiser" | "judge", args: Payload = {}) => {
    const actor = role === "organiser" ? org : judge;
    const frame = await openCard(actor.page, role, { slug, ...args }, {}, width === 390 ? "dark" : "light", true);
    await frame.getByRole("button", { name: "Open fullscreen" }).click();
    return frame;
  };
  const stage = async () => ((await run(org, "get_event")).event as Payload).stage;
  for (const current of ["draft", "open", "building", "judging", "results", "archived"]) {
    expect(await stage()).toBe(current);
    if (current === "open") {
      await run(org, "set_registration", { approval_required: true });
      for (const p of [member, extra, second]) {
        await run(p, "accept_link", { kind: "join", code: joinCode, accept_coc: true });
      }
    }
    if (current === "building") {
      await run(member, "message_team", { text: "When does the hall open?" });
      const view = (await run(org, "show_organiser")).event as Payload;
      const news = (view.needs_you as { kind: string; text: string }[]).find(item => item.kind === "news" && item.text.includes("Builders"));
      expect(news?.text).toBeTruthy();
      await checkOrganiserContext(org, slug, width, undefined, news!.text);
      const inspector = await account("chat-inspector");
      inspector.setOperator(true);
      await observeCard(inspector, errors, invoked);
      await checkOrganiserContext(inspector, slug, width, true);
      org.setOperator(true);
      await checkOrganiserContext(org, slug, width, false, news!.text);
      org.setOperator(false);
    }
    let frame = await open("organiser");
    if (current === "building") {
      const site = await member.call("publish_site", { owner: slug, site: "builders", files: { "index.html": "<h1>Builders</h1>" } });
      expect(site.isError).not.toBe(true);
      for (const kind of ["judge", "join"]) {
        await frame.locator("#ov-" + kind + "-copy").click();
        await expect(frame.locator("#ov-" + kind + "-copy")).toHaveText("Copied");
      }
    }
    const tab = async (view: string) => {
      await frame.locator(`[data-app-view="${view}"]`).click();
      await expect(frame.locator(`[data-app-view="${view}"]`)).toHaveAttribute("aria-current", "page");
    };
    await tab("people");
    await frame.getByRole("link", { name: "Sign-up settings" }).click();
    if (current === "open") {
      await frame.getByRole("link", { name: "Organisers", exact: true }).first().click();
      await frame.locator("#app-filter-sort").selectOption("newest");
      for (const [name, decision] of [["builder", "approve"], ["second", "approve"], ["extra", "reject"]]) {
        const application = frame.locator("[data-app]").filter({ hasText: "chat-" + name + "-" + width + "@example.com" });
        await application.locator("[data-app-" + decision + "]").click();
        if (decision === "reject") await frame.locator("[data-confirm]").click();
        await expect(application).toHaveCount(0);
      }
    }
    for (const role of ["Organisers", "Judges", "Participants", "Everyone"]) await frame.locator("#role-filter").selectOption(role);
    frame = await open("organiser", { view: "judging" });
    await expect(frame.locator("#jg-progress-card")).toContainText("Teams");
    for (const label of ["Judging settings", "Open the assignment grid"]) await frame.getByRole("link", { name: label }).click();
    if (current !== "archived") await frame.getByRole("button", { name: "Refresh" }).click();
    if (current === "judging") {
      if (width === 390) await run(judge, "set_conflict", { team: "builders", on: false });
      const rubric = (await run(org, "get_rubric")).criteria as { id: string }[];
      await run(extra, "score_team", { team: "builders", points: Object.fromEntries(rubric.map(c => [c.id, 1])) });
      await run(extra, "leave_event");
      await frame.getByRole("button", { name: "Refresh" }).click();
      await frame.getByRole("button", { name: "Delete scores" }).click();
      await frame.getByRole("dialog").getByRole("textbox").fill(slug);
      await frame.getByRole("dialog").getByRole("button", { name: "Delete scores" }).click();
      await expect(frame.getByRole("button", { name: "Delete scores" })).toHaveCount(0);
    }
    if (current === "building") {
      await frame.getByRole("button", { name: "Add", exact: true }).click();
      await frame.locator("#jg-conflicts-card").getByRole("button", { name: "Remove" }).click();
      await frame.locator("[data-confirm]").click();
      await expect(frame.locator("#jg-conflicts-card")).toContainText("None yet");
      if (width === 390) await run(judge, "set_conflict", { team: "builders", on: true });
    }
    await tab("overview");
    if (current === "draft") {
      const refusal = await judge.call("hack_show_judge", { slug });
      expect(refusal.isError).toBe(true);
      expect(refusal.content[0].text).toMatch(/^event_not_found:/);
    } else {
      const queue = await open("judge");
      await expect(queue.getByRole("heading", { name: "My teams" })).toBeVisible();
      if (current === "open" || current === "building") {
        await queue.getByRole("link", { name: "Back to Overview" }).click();
        await expect(queue.getByRole("heading", { name: "Scoring not open" })).toBeVisible();
      } else if (current === "archived") {
        await expect(queue.getByText("Results are out.", { exact: true })).toBeVisible();
        await queue.locator('[data-tab="scored"]').click();
        const scored = queue.locator('[data-panel="scored"]');
        await expect(scored.getByText(/Your score:/)).toHaveCount(2);
        const card = await open("judge", { team: "builders" });
        await expect(card.getByText("Scoring is locked.", { exact: true })).toBeVisible();
        await expect(card.getByRole("radio")).toHaveCount(0);
      }
    }
    if (current === "open") {
      await run(extra, "leave_event");
      await run(second, "create_team", { name: "Zebras" });
      await run(second, "update_entry", { card: { title: "Zebra project", description: "A second entry." } });

      await run(member, "create_team", { name: "Builders" });
      await run(member, "update_entry", { card: { title: "Our project", tagline: "A working demo", description: "A detailed report.", video_url: "https://example.test/video", code_url: "https://example.test/demo" }, screenshot_base64: screenshot });
      for (const mode of ["every", "assigned"] as const) {
        await run(org, "set_judging_settings", { assignment_mode: mode, judges_per_team: 2 });
        const dashboard = await run(org, "get_judging_dashboard");
        const coverage = dashboard.coverage as { target: number; short: { name: string; have: number }[] };
        expect(coverage.target).toBe(mode === "every" ? 1 : 2);
        expect(coverage.short).toHaveLength(mode === "every" ? 0 : 2);
        const progress = (await open("organiser", { view: "judging" })).locator("#jg-progress-card");
        await expect(progress).toContainText("Builders", { timeout: 20_000 });
        await expect(progress.locator(".pill.warn")).toHaveCount(coverage.short.length);
        for (const team of coverage.short) {
          await expect(progress.locator(".r").filter({ hasText: team.name })).toContainText(`Needs ${coverage.target} judges, ${team.have} can score it`);
        }
      }
      await run(org, "set_judging_settings", { assignment_mode: "every" });
      await run(extra, "accept_link", { kind: "judge", code: links.judge_url.split("/").pop(), accept_coc: true });
      frame = await open("organiser");
    }
    if (current === "judging") {
      const queue = judge.page.frameLocator("iframe");
      await scoreTeams(queue, width);
    }
    if (current === "results") {
      await tab("people");
      const people = (await run(org, "get_people")).people as { user_id: string; email: string }[];
      const removed = people.find(p => p.email.startsWith("chat-second-"))!;
      const row = frame.locator("#people-list .r").filter({ has: frame.locator(`[data-remove-person="${removed.user_id}"]`) });
      await row.locator("summary").click();
      await row.locator("[data-remove-person]").click();
      await frame.locator("[data-confirm]").click();
      await expect(row).toHaveCount(0);
      frame = await open("organiser");
    }
    if (current === "archived") {
      await expect(frame.locator("#ov-change-stage")).toBeDisabled();
      break;
    }
    if (current === "results") {
      await frame.locator("#ov-next-move").click();
      const places = frame.locator(".tie-group input");
      await expect(places).toHaveCount(2);
      await places.nth(0).fill("2");
      await places.nth(1).fill("1");
      await frame.locator("[data-confirm]").click();
      await expect.poll(async () => ((await run(org, "get_event")).event as Payload).results_published).toBe(true);
      // Reopen scoring, edit one published score, then publish the changed standings.
      await frame.locator("#ov-change-stage").click();
      await frame.locator("#stage-pick").selectOption("judging");
      await frame.locator("[data-confirm]").click();
      await expect.poll(stage).toBe("judging");
      const score = await open("judge", { team: "builders" });
      await score.getByRole("radio").first().click();
      await expect(score.locator("#jsc-saved")).toHaveText("Score saved");
      await frame.locator("#ov-change-stage").click();
      await frame.locator("#stage-pick").selectOption("results");
      await frame.locator("[data-confirm]").click();
      await expect.poll(stage).toBe("results");
      await frame.getByRole("button", { name: "Publish again", exact: true }).click();
      await frame.locator("[data-confirm]").click();
      await expect(frame.getByRole("button", { name: "Publish again", exact: true })).toHaveCount(0);
      await frame.getByRole("button", { name: "End the event", exact: true }).click();
    } else if (current === "building") {
      await run(org, "set_judging_settings", { assignment_mode: "assigned" });
      await frame.locator("#ov-change-stage").click();
      await frame.locator("#stage-pick").selectOption("judging");
      await expect(frame.locator("[data-judging-setup]")).toContainText("Mode: Assigned");
      await expect(frame.locator("[data-judging-setup]")).toContainText("Judges per team: 2");
      await frame.locator("[data-cancel]").click();
      await run(org, "set_judging_settings", { assignment_mode: "every" });
      await frame.locator("#ov-end").click();
      await frame.locator("[data-cancel]").click();
      await frame.locator("#ov-change-stage").click();
      await frame.locator("#stage-pick").selectOption("judging");
      await expect(frame.locator("[data-judging-setup]")).toContainText("Mode: Every");
      const coverageLink = frame.locator("[data-judging-setup] a").last();
      await expect(coverageLink).toHaveAttribute("href", "/e/" + slug + "/manage?s=judging");
      await coverageLink.click();
      await frame.getByRole("button", { name: "Start judging", exact: true }).click();
      await expect(frame.getByRole("dialog")).toContainText("Who judges:");
      await expect(frame.locator("[data-judging-setup]")).toContainText(width === 390 ? "Builders (1 of 2)" : "Every team has at least 2 judges");
    } else if (current === "draft") {
      await frame.locator("#ov-change-stage").click();
      await frame.locator("#stage-pick").selectOption("open");
    } else {
      await frame.locator("#ov-next-move").click();
    }
    await frame.locator("[data-confirm]").click();
    await expect.poll(stage).not.toBe(current);
  }
  expect([...new Set(errors)]).toEqual([]);
  expect([...invoked].sort()).toEqual([
    "decide_application", "delete_former_judge_scores", "get_entry_screenshot", "get_event", "get_judge_queue",
    "get_judging_dashboard", "get_people", "get_rubric", "get_teams", "preview_results", "publish_results",
    "remove_person", "score_team", "set_conflict", "set_event_stage", "show_judge", "show_organiser",
  ].map(name => "hack_" + name).sort());
}
