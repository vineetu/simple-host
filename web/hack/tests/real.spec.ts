// The real Simple Hack program (next/cmd/simple-hack), clicked through the
// screens at 390 and 1280 px: built from this checkout, on a throwaway
// database in the test Postgres (Docker container sh-next-test,
// 127.0.0.1:54329), with its mail sent to a fake mail service in this test.
// Every request the browser makes for hack.test and its subdomains (the
// event's and the teams' sites) is answered by the program; anything else is
// refused, so nothing leaves the box. Pictures land in test-results/real/ to
// be looked at; they are not baselines.
//
// One whole event per width, as people run it: the organiser signs in by
// emailed code, creates the event and opens sign-ups; a participant joins by
// the link and starts a team; a second joins by the team link; the team
// publishes its site and fills the entry card; the deadline passes; the
// organiser starts judging; a judge scores both teams the same; a visitor
// votes for people's choice; the organiser publishes results with the tie
// left standing; the team sees its place and the judge's comment; the
// organiser downloads the entries zip; an announcement and a team message go
// both ways; and the only organiser cannot delete their account.
import { execFileSync, spawn, type ChildProcess } from "node:child_process";
import { mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync, rmSync, copyFileSync } from "node:fs";
import http from "node:http";
import net from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect as baseExpect, test, type Browser, type BrowserContext, type Page } from "@playwright/test";
import { approvalPath, reviewerConfig, reviewerEmail, reviewerFromEmail, reviewerPassword } from "../../kit/tests/reviewer";
import { axe, layout } from "../../kit/tests/checks";
import { chatJourney } from "./chat-journey";
import type { Payload } from "./chat-host";

test.describe.configure({ mode: "serial", timeout: 600_000 });
test.use({ actionTimeout: 20_000, navigationTimeout: 30_000 });
// A shared, CPU-capped box: a little longer than the default 5 s for each screen to appear.
const expect = baseExpect.configure({ timeout: 20_000 });

const ROOT = join(import.meta.dirname, "../../..");
const SHOTS = join(import.meta.dirname, "../test-results/real");
const PG = "sh-next-test";
const DB = "hk3_" + Date.now().toString(36);
const HOST = "hack.test";
const APP = "https://" + HOST;
let PORT = 0;
let server: ChildProcess;
let mailer: http.Server;
let dir: string;
const mails: { to: string; subject: string; text: string }[] = [];

function psql(sql: string, db = "postgres") {
  return execFileSync("docker", ["exec", PG, "psql", "-U", "postgres", "-d", db, "-tAc", sql], { encoding: "utf8" });
}

function freePort(): Promise<number> {
  return new Promise((resolve) => {
    const s = net.createServer().listen(0, "127.0.0.1", () => {
      const p = (s.address() as net.AddressInfo).port;
      s.close(() => resolve(p));
    });
  });
}

/** get is one GET straight to the program (signed out), on host. */
function get(path: string, host = HOST): Promise<{ status: number; body: string; location?: string }> {
  return new Promise((resolve, reject) => {
    const req = http.request({ host: "127.0.0.1", port: PORT, method: "GET", path, headers: { host, "x-forwarded-proto": "https" } }, (res) => {
      let b = "";
      res.on("data", (c) => (b += c));
      res.on("end", () => resolve({ status: res.statusCode!, body: b, location: res.headers.location }));
    });
    req.on("error", reject);
    req.end();
  });
}

let people = 0;
/** route sends the browser's requests for hack.test and its subdomains to the program, as nginx would (one client address per person). */
async function route(ctx: BrowserContext) {
  const ip = "10.0.0." + ++people;
  await ctx.route(/^https?:\/\/(?!([^/]*\.)?hack\.test(\/|:|$))/, (r) => r.abort());
  await ctx.route(/^https:\/\/([^/]*\.)?hack\.test(\/|$)/, async (r) => {
    const req = r.request();
    const u = new URL(req.url());
    const headers: Record<string, string> = { ...(await req.allHeaders()), host: u.host, "x-forwarded-proto": "https", "x-real-ip": ip };
    delete headers["accept-encoding"];
    const res = await new Promise<{ status: number; headers: Record<string, string>; body: Buffer }>((resolve, reject) => {
      const p = http.request({ host: "127.0.0.1", port: PORT, method: req.method(), path: u.pathname + u.search, headers }, (res) => {
        const chunks: Buffer[] = [];
        res.on("data", (c) => chunks.push(c));
        res.on("end", () => {
          const h: Record<string, string> = {};
          for (const [k, v] of Object.entries(res.headers)) if (v !== undefined) h[k] = Array.isArray(v) ? v.join("\n") : v;
          resolve({ status: res.statusCode!, headers: h, body: Buffer.concat(chunks) });
        });
      });
      p.on("error", reject);
      p.end(req.postDataBuffer() ?? undefined);
    });
    await r.fulfill(res).catch(() => {});
  });
}

test.beforeAll(async () => {
  test.setTimeout(600_000); // the go build and the schema
  PORT = await freePort();
  let mailPort = await freePort();
  while (mailPort === PORT) mailPort = await freePort();
  mailer = http
    .createServer((req, res) => {
      let b = "";
      req.on("data", (c) => (b += c));
      req.on("end", () => {
        const m = JSON.parse(b) as { to: string[]; subject: string; text: string };
        for (const to of m.to) mails.push({ to, subject: m.subject, text: m.text });
        res.setHeader("content-type", "application/json");
        res.end('{"id":"fake"}');
      });
    })
    .listen(mailPort, "127.0.0.1");
  dir = mkdtempSync(join(tmpdir(), "hk3-real-"));
  execFileSync("nice", ["-n", "10", "go", "build", "-o", join(dir, "simple-hack"), "./cmd/simple-hack"], {
    cwd: join(ROOT, "next"),
    stdio: "inherit",
    env: { ...process.env, GOFLAGS: "-p=2" },
  });
  psql(`CREATE DATABASE ${DB}`);
  const env: Record<string, string> = {
    ...reviewerConfig(),
    PATH: process.env.PATH || "/usr/bin:/bin",
    HOME: process.env.HOME || "/tmp",
    DATABASE_URL: `postgres://postgres:test@127.0.0.1:54329/${DB}?sslmode=disable`,
    SH_DATA_DIR: join(dir, "data"),
    SH_APP_DOMAIN: HOST,
    SH_ADDR: "127.0.0.1:" + PORT,
    PASSCODE_ENC_KEY: Buffer.alloc(32, 7).toString("base64"),
    RESEND_API_KEY: "fake",
    SH_MAIL_URL: `http://127.0.0.1:${mailPort}/mail`,
  };
  // Its own process group: a signal to the test runner's group does not stop it; afterAll does.
  server = spawn(join(dir, "simple-hack"), [], { env, detached: true, stdio: ["ignore", openSync(join(dir, "server.log"), "w"), openSync(join(dir, "server.log"), "a")] });
  let up = false;
  for (let i = 0; i < 1200 && !up && server.exitCode === null; i++) {
    up = await get("/").then(
      (r) => r.status === 200,
      () => false,
    );
    if (!up) await new Promise((r) => setTimeout(r, 150));
  }
  if (!up) throw new Error("the program did not start: " + readFileSync(join(dir, "server.log"), "utf8"));
});

test.afterAll(async () => {
  server?.kill();
  mailer?.close();
  if (dir) {
    mkdirSync(SHOTS, { recursive: true });
    copyFileSync(join(dir, "server.log"), join(SHOTS, "server.log"));
  }
  try {
    psql(`DROP DATABASE IF EXISTS ${DB} WITH (FORCE)`);
  } catch {
    /* already gone */
  }
  if (dir) rmSync(dir, { recursive: true, force: true });
});

async function check(page: Page, name: string, width: number) {
  const problems = [...(await layout(page)), ...(await axe(page))];
  mkdirSync(SHOTS, { recursive: true });
  await page.screenshot({ path: `${SHOTS}/${name}-${width}.png`, fullPage: true });
  expect(problems, name).toEqual([]);
}

type Person = { name: string; email: string; ctx: BrowserContext; page: Page; errors: string[] };

/** person is someone in their own browser at this width, signed out. */
async function person(browser: Browser, name: string, width: number): Promise<Person> {
  const ctx = await browser.newContext({ viewport: { width, height: 900 }, acceptDownloads: true });
  await route(ctx);
  const page = await ctx.newPage();
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => m.type() === "error" && !/Failed to load resource/.test(m.text()) && errors.push(m.text()));
  return { name, email: `${name}-${width}@example.com`, ctx, page, errors };
}

/** signIn is the sign-in screen as a person uses it: their email, then the 6-digit code from the email. */
async function signIn(p: Person) {
  await expect(p.page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  const before = mails.filter((m) => m.to === p.email).length;
  await p.page.getByLabel("Email").fill(p.email);
  await p.page.getByRole("button", { name: "Continue", exact: true }).click();
  await expect(p.page.getByRole("heading", { name: "Check your email" })).toBeVisible();
  await expect.poll(() => mails.filter((m) => m.to === p.email).length).toBeGreaterThan(before);
  const mail = mails.filter((m) => m.to === p.email).pop()!;
  expect(mail.subject + mail.text).not.toMatch(/simple[ -]?host/i);
  const code = /\b(\d{6})\b/.exec(mail.text)![1];
  await p.page.getByLabel("Code").fill(code);
}

/** api is one call from the person's page, as the app makes it (their session, X-SH-CSRF on writes). */
async function api<T = Record<string, unknown>>(p: Person, method: string, path: string, body?: unknown): Promise<{ status: number; body: T }> {
  return p.page.evaluate(
    async ([m, u, b]) => {
      const h: Record<string, string> = { "content-type": "application/json" };
      if (m !== "GET") h["x-sh-csrf"] = "1";
      const r = await fetch(u as string, { method: m as string, headers: h, body: b === undefined ? undefined : JSON.stringify(b), credentials: "same-origin" });
      const t = await r.text();
      return { status: r.status, body: t.startsWith("{") || t.startsWith("[") ? JSON.parse(t) : { text: t } };
    },
    [method, path, body] as const,
  ) as Promise<{ status: number; body: T }>;
}

/** skipTour closes a walkthrough that opens by itself the first time. */
async function skipTour(page: Page) {
  await page.waitForLoadState("networkidle");
  const skip = page.getByRole("dialog").getByRole("button", { name: "Skip" });
  if (await skip.isVisible({ timeout: 2000 }).catch(() => false)) await skip.click();
  await expect(skip).toHaveCount(0);
}

/** moveStage is Home's Change stage, told to nobody. */
async function moveStage(p: Person, slug: string, stage: string) {
  await p.page.goto(APP + `/e/${slug}/manage?s=overview`);
  await skipTour(p.page);
  await p.page.locator("[data-tour='change-stage']").click();
  const dlg = p.page.getByRole("dialog", { name: "Change stage" });
  await dlg.getByLabel("New stage").selectOption(stage);
  if (stage === "judging") await expect(dlg.getByRole("link", { name: "Results settings" })).toHaveAttribute("href", /tab=results#voting$/);
  await dlg.getByRole("button", { name: /^(Continue|Start judging|Start anyway)$/ }).click();
  const tell = p.page.getByRole("dialog", { name: "Tell participants?" });
  if (await tell.isVisible({ timeout: 8000 }).catch(() => false)) await tell.getByRole("button", { name: "Don’t post" }).click();
  await skipTour(p.page); // a stage's own walkthrough opens the first time
  await expect.poll(async () => ((await api(p, "GET", `/v1/hack/events/${slug}`)).body.event as { stage: string }).stage).toBe(stage);
}

/** joinEvent is a sign-up link opened signed out: sign in, then the form. */
async function joinEvent(p: Person, joinPath: string, name: string) {
  await p.page.goto(APP + joinPath);
  await p.page.getByRole("button", { name: "Sign in to join" }).click();
  await signIn(p);
  await expect(p.page.getByRole("button", { name: "Join event" })).toBeVisible();
  await p.page.getByLabel("Your name").fill(name);
  await p.page.getByRole("checkbox", { name: "I agree to the code of conduct" }).check();
  await p.page.getByRole("button", { name: "Join event" }).click();
  await expect(p.page).toHaveURL(/\/team(\?|$)/);
}

test("reviewer signs in during connector approval without email", async ({ browser }) => {
  const p = await person(browser, "reviewer", 390);
  await p.page.goto(APP + "/signin");
  await expect(p.page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  await expect(p.page.getByText("Other ways to sign in")).toHaveCount(0);
  const redirect = "https://example.com/review-callback";
  const registered = await api<{ client_id: string }>(p, "POST", "/oauth/register", {
    client_name: "Review App", redirect_uris: [redirect], token_endpoint_auth_method: "none",
  });
  expect(registered.status).toBe(201);
  const next = approvalPath(registered.body.client_id, redirect);
  await p.page.goto(APP + "/signin?hop=visitor&next=" + encodeURIComponent(next));
  await expect(p.page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  await expect(p.page.getByText("Other ways to sign in")).toHaveCount(0);
  const approval = await get(next);
  expect(approval.status).toBe(302);
  expect(approval.location).toMatch(/^\/signin\?next=/);
  await p.page.goto(APP + approval.location);
  await p.page.getByText("Other ways to sign in").click();
  await p.page.getByLabel("Reviewer email").fill(reviewerEmail);
  await p.page.getByLabel("Password").fill(reviewerPassword);
  await p.page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(p.page.getByRole("button", { name: "Connect", exact: true })).toBeVisible();
  await expect(p.page.getByText(/registration answers and emails, decide admissions/)).toBeVisible();
  await expect(p.page).toHaveURL(APP + next);
  expect((await api(p, "GET", "/v1/me")).body.email).toBe(reviewerEmail);
  expect(mails.filter((m) => m.to === reviewerEmail && /\b\d{6}\b/.test(m.text))).toHaveLength(0);
  await p.ctx.close();
});

/** Long section lists are tabs on a desktop and one picker on a phone. */
async function openSection(page: Page, width: number, picker: string, name: string) {
  if (width < 768) await page.getByRole("combobox", { name: picker }).selectOption({ label: name });
  else await page.getByRole("tab", { name, exact: true }).click();
}
async function onSection(page: Page, width: number, picker: string, name: string) {
  if (width < 768) await expect(page.getByRole("combobox", { name: picker }).locator("option:checked")).toHaveText(name);
  else await expect(page.getByRole("tab", { name, exact: true })).toHaveAttribute("aria-selected", "true");
}

for (const width of [390, 1280]) {
  test(`main email signs the reviewer into connector approval @${width}`, async ({ browser }) => {
    const p = await person(browser, "reviewer", width);
    await p.page.goto(APP + "/signin");
    const redirect = "https://example.com/review-callback";
    const client = await api<{ client_id: string }>(p, "POST", "/oauth/register", {
      client_name: "Review App", redirect_uris: [redirect], token_endpoint_auth_method: "none",
    });
    expect(client.status).toBe(201);
    await reviewerFromEmail(p.page, PORT, APP + approvalPath(client.body.client_id, redirect), join(SHOTS, `reviewer-password-${width}.png`));
    expect(mails.filter((m) => m.to === reviewerEmail && /\b\d{6}\b/.test(m.text))).toHaveLength(0);
    await p.ctx.close();
  });

  test(`a whole event, from sign-in to results @${width}`, async ({ browser }) => {
    const slug = `night-${width}`;
    const E = `/v1/hack/events/${slug}`;

    // The organiser signs in by emailed code and creates the event.
    const orga = await person(browser, "orga", width);
    await orga.page.goto(APP + "/events/new");
    await expect(orga.page).toHaveURL(/\/signin\?next=/);
    await signIn(orga);
    await expect(orga.page).toHaveURL(/\/events\/new$/);
    await expect(orga.page.getByRole("heading", { name: "Create event", level: 1 })).toBeVisible();
    await orga.page.getByLabel("Title").fill("Night " + width);
    await orga.page.getByLabel("Address").fill(slug);
    await orga.page.getByLabel("Starts").fill("2027-01-10");
    await check(orga.page, "create-event", width);
    await orga.page.getByRole("button", { name: "Create event" }).last().click();
    await expect(orga.page).toHaveURL(new RegExp(`/e/${slug}/manage`));
    await expect(orga.page.locator("main section").last()).toBeVisible();
    await skipTour(orga.page);
    await expect(orga.page.getByRole("heading", { name: "Home", level: 1 })).toBeVisible();
    expect(await orga.page.evaluate(() => Object.keys(localStorage).filter((k) => /key/i.test(k)))).toEqual([]);
    const rubric = orga.page.locator('[data-tour="next-move"]');
    await expect(rubric).toHaveAccessibleName("Set");
    await rubric.click();
    await onSection(orga.page, width, "Settings section", "Judging");
    await orga.page.goBack();
    if (width === 390) {
      const clearance = await orga.page.locator("main section").last().evaluate((section) => {
        return section.closest("main")!.getBoundingClientRect().bottom - section.getBoundingClientRect().bottom;
      });
      const bar = await orga.page.locator("html").evaluate((el) => parseFloat(getComputedStyle(el).getPropertyValue("--sh-bottom-bar")));
      expect(clearance).toBeGreaterThanOrEqual(bar + 44);
      const statusURL = APP + E + "/assistant";
      await orga.page.route(statusURL, (route) => route.fulfill({ json: { enabled: true, remaining_today: 30 } }));
      await orga.page.reload();
      await expect(orga.page.locator('[data-tour="assistant"]')).toBeVisible();
      for (const phone of [320, 335]) {
        await orga.page.setViewportSize({ width: phone, height: 640 });
        const ends = orga.page.locator('[data-checklist-id="o.end"]');
        await ends.evaluate((row) => row.scrollIntoView({ block: "end" }));
        const ask = await orga.page.locator('[data-tour="assistant"]').boundingBox();
        const start = orga.page.locator('[data-checklist-id="o.judging"]');
        const label = await start.locator("span.block").first().boundingBox();
        expect(label!.x + label!.width).toBeLessThanOrEqual(ask!.x);
        await orga.page.screenshot({ path: join(SHOTS, `organiser-checklist-${phone}.png`) });
        for (const id of ["o.judging", "o.finish", "o.publish", "o.end"]) {
          const row = await orga.page.locator(`[data-checklist-id="${id}"]`).boundingBox();
          expect.soft(row!.y, `${id} at ${phone}px`).toBeGreaterThanOrEqual(0);
          expect.soft(row!.y + row!.height, `${id} at ${phone}px`).toBeLessThanOrEqual(ask!.y);
        }
      }
      await orga.page.unroute(statusURL);
      await orga.page.setViewportSize({ width, height: 900 });
      await orga.page.reload();
    }
    await check(orga.page, "organiser-home-draft", width);

    const namePrompt = orga.page.getByRole("listitem").filter({ hasText: "Add your name so people see who is organising" });
    await namePrompt.getByRole("link").click();
    const nameForm = orga.page.locator("form").filter({ has: orga.page.getByRole("textbox", { name: "Name", exact: true }) });
    await nameForm.getByRole("textbox").fill("Dewi");
    await nameForm.getByRole("button", { name: "Save" }).click();
    await expect(orga.page.getByText("Saved", { exact: true }).first()).toBeVisible();
    await orga.page.goBack();
    await expect(namePrompt).toHaveCount(0);

    const publicAddress = `https://${slug}.${HOST}/`;
    const previewLink = orga.page.getByRole("link", { name: /^Preview: only organisers/ });
    for (const section of ["overview", "event-page&tab=website"]) {
      await orga.page.goto(APP + `/e/${slug}/manage?s=${section}`);
      await expect(previewLink).toHaveAttribute("href", `/e/${slug}`);
      await expect(orga.page.getByText(publicAddress + " goes live when you open sign-up.")).toBeVisible();
      await expect(orga.page.locator(`a[href="${publicAddress}"]`)).toHaveCount(0);
    }
    const previewOpened = orga.ctx.waitForEvent("page");
    await previewLink.click();
    const preview = await previewOpened;
    await expect(preview.getByRole("heading", { level: 1, name: "Night " + width })).toBeVisible();
    await preview.close();
    expect((await get("/", slug + "." + HOST)).status).toBe(404);

    await orga.page.goto(APP + `/e/${slug}/manage?s=settings&tab=signup`);
    await orga.page.getByRole("button", { name: "Add question" }).click();
    const prompt = orga.page.getByRole("textbox", { name: "Question 1" });
    const saveQuestions = orga.page.getByRole("button", { name: "Save questions" });
    await prompt.fill("Which workshop?");
    await openSection(orga.page, width, "Settings section", "Teams");
    await orga.page.getByRole("dialog", { name: "Leave without saving?" }).getByRole("button", { name: "Stay" }).click();
    await saveQuestions.click();
    await expect(saveQuestions).toBeDisabled();
    // The server normalises this edit back to the value already in the cache.
    await prompt.fill("  Which workshop?  ");
    await saveQuestions.click();
    await expect(prompt).toHaveValue("Which workshop?");
    await openSection(orga.page, width, "Settings section", "Teams");
    await onSection(orga.page, width, "Settings section", "Teams");
    await expect(orga.page.getByRole("dialog", { name: "Leave without saving?" })).toHaveCount(0);

    await orga.page.goto(APP + `/e/${slug}/manage?s=settings&tab=judging`);
    const assignment = orga.page.getByRole("region", { name: "How judges are assigned" });
    await assignment.getByRole("radio", { name: /^Assigned/ }).click();
    await assignment.getByLabel("Judges per team").fill("2");
    // A failed save keeps the draft available for retry.
    await orga.page.route(APP + E + "/judging/settings", (route) => route.fulfill({ status: 500, json: {} }), { times: 1 });
    await assignment.getByRole("button", { name: "Save", exact: true }).click();
    await expect(assignment.getByText("Something went wrong. Try again.")).toBeVisible();
    await expect(assignment.getByRole("radio", { name: /^Assigned/ })).toBeChecked();
    await expect(assignment.getByLabel("Judges per team")).toHaveValue("2");
    await assignment.getByRole("button", { name: "Save", exact: true }).click();
    await expect(assignment.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
    await orga.page.reload();
    await expect(assignment.getByRole("radio", { name: /^Assigned/ })).toBeChecked();
    await expect(assignment.getByLabel("Judges per team")).toHaveValue("2");

    // Sign-ups open; the join link goes to the participants.
    await moveStage(orga, slug, "open");
    await expect(orga.page.locator(`a[href="${publicAddress}"]`).first()).toBeVisible();
    const publicPage = await get("/", slug + "." + HOST);
    expect(publicPage.status).toBe(200);
    expect(publicPage.body).toContain("Organised by Dewi");
    const ev = (await api(orga, "GET", E)).body as { organiser: { join_url: string; judge_url: string } };
    const joinPath = new URL(ev.organiser.join_url).pathname;
    const judgePath = new URL(ev.organiser.judge_url).pathname;

    // Ayu joins by the link and starts a team.
    const ayu = await person(browser, "ayu", width);
    await joinEvent(ayu, joinPath, "Ayu");
    await ayu.page.goto(APP + `/e/${slug}/team?s=team`);
    await skipTour(ayu.page);
    await ayu.page.getByRole("radio", { name: "Start a new team" }).click();
    await ayu.page.getByLabel("Team name").fill("Lumbung");
    await ayu.page.getByRole("button", { name: "Start team" }).click();
    await expect(ayu.page.getByRole("heading", { name: "Lumbung", level: 1 })).toBeVisible();
    await check(ayu.page, "team", width);
    const teamLink = ((await api(ayu, "GET", E + "/teams")).body.my_team as { link_url: string }).link_url;

    // The team link takes Budi through event admission before offering to join the team.
    const budi = await person(browser, "budi", width);
    await budi.page.goto(APP + new URL(teamLink).pathname);
    await expect(budi.page.getByText(/If you haven’t joined the event yet, use the organisers’ join link/)).toBeVisible();
    await budi.page.getByRole("button", { name: /^Sign in to join / }).click();
    await signIn(budi);
    await expect(budi.page.getByText("Join the event first with the organisers' join link, then open this team link again.")).toBeVisible();
    expect((await api(orga, "PATCH", E + "/directory", { listed: true })).status).toBe(200);
    await budi.page.reload();
    await budi.page.getByRole("link", { name: "Apply to the event" }).click();
    await budi.page.getByLabel("Your name").fill("Budi");
    await budi.page.getByRole("checkbox", { name: "I agree to the code of conduct" }).check();
    await budi.page.getByRole("button", { name: "Send application" }).click();
    await expect(budi.page.getByText("Your application is waiting for the organisers.")).toBeVisible();
    const budiID = (await api<{ id: string }>(budi, "GET", "/v1/me")).body.id;
    expect((await api(orga, "POST", E + "/applications/" + budiID + "/decision", { decision: "approved" })).status).toBe(200);
    await budi.page.goto(APP + new URL(teamLink).pathname);
    await budi.page.getByRole("button", { name: "Join Lumbung" }).click();
    await expect(budi.page).toHaveURL(/\/team\?s=team/);
    await skipTour(budi.page);
    await expect(budi.page.getByText("Ayu").first()).toBeVisible();
    await expect(budi.page.getByText(ayu.email).first()).toBeVisible(); // teammates see each other's email (decision 10)

    // A second team, Kopi, so the judge's equal scores make a tie.
    const cici = await person(browser, "cici", width);
    await joinEvent(cici, joinPath, "Cici");
    expect((await api(cici, "POST", E + "/teams", { name: "Kopi" })).status).toBe(200);

    // Building: the team publishes its site and fills its entry card.
    await moveStage(orga, slug, "building");
    await ayu.page.goto(APP + `/e/${slug}/team?s=website`);
    await skipTour(ayu.page);
    await expect(ayu.page.getByRole("heading", { name: "Website", level: 1 })).toBeVisible();
    const zipDir = mkdtempSync(join(tmpdir(), "hk3-zip-"));
    writeFileSync(join(zipDir, "index.html"), `<!doctype html><title>Lumbung</title><h1>Rice Ledger</h1>
      <a href="/_sh/signin?return=/">Sign in</a><form method="post" action="/_sh/signout"><button>Sign out</button></form>`);
    execFileSync("zip", ["-q", "site.zip", "index.html"], { cwd: zipDir });
    await ayu.page.getByLabel("Your site archive").setInputFiles(join(zipDir, "site.zip"));
    await ayu.page.getByRole("button", { name: "Upload" }).click();
    await expect(ayu.page.getByText(/^Published version 1\./)).toBeVisible();
    rmSync(zipDir, { recursive: true, force: true });
    expect((await get("/", `lumbung--${slug}.${HOST}`)).body).toContain("Rice Ledger");
    await check(ayu.page, "website", width);
    await ayu.page.getByText("Notifications", { exact: true }).click();
    await ayu.page.getByLabel("Notification URL").fill("https://receiver.example/test");
    await ayu.page.getByRole("button", { name: "Add notification" }).click();
    const signingSecret = ayu.page.locator('[role="status"] .font-mono');
    await expect(signingSecret).toBeVisible();
    const original = await signingSecret.textContent();
    await ayu.page.getByRole("button", { name: "Replace signing secret" }).click();
    await ayu.page.getByRole("button", { name: "Replace secret", exact: true }).click();
    await expect(signingSecret).not.toHaveText(original!);
    const upload = await api(ayu, "POST", "/v1/sites/lumbung/upload-links?owner=" + slug, { kind: "archive" });
    expect(upload.status).toBe(200);
    await ayu.page.goto((upload.body as { url: string }).url);
    await expect(ayu.page).toHaveTitle("Publish the site · Simple Hack");
    await expect(ayu.page.getByLabel("simple-hack home")).toHaveText("simple·hack");
    await expect(ayu.page.getByRole("link", { name: "Photo decoder licences and source" })).toHaveAttribute("href", "/_sh/upload/assets/photo-codecs/v3/README.txt");
    await expect(ayu.page.getByRole("link", { name: "Support" })).toHaveAttribute("href", APP + "/get-started");

    const teamSite = `https://lumbung--${slug}.${HOST}/`;
    await ayu.page.goto(teamSite);
    await ayu.page.getByRole("link", { name: "Sign in" }).click();
    await ayu.page.getByRole("button", { name: "Continue", exact: true }).click();
    await expect(ayu.page).toHaveURL(teamSite);
    await ayu.page.getByRole("button", { name: "Sign out" }).click();
    await ayu.page.getByRole("link", { name: "Sign in" }).click();
    await expect(ayu.page.getByRole("heading", { name: "Continue as" })).toBeVisible();
    await expect(ayu.page.getByText(ayu.email, { exact: true })).toBeVisible();
    await ayu.page.getByRole("button", { name: "Use another email" }).click();
    await expect(ayu.page.getByLabel("Email", { exact: true })).toBeFocused();

    expect((await api(orga, "PUT", E + "/tracks", { tracks: [{ slug: "learning", name: "Learning" }] })).status).toBe(200);
    await ayu.page.goto(APP + `/e/${slug}/team?s=entry`);
    await skipTour(ayu.page);
    await expect(ayu.page.getByRole("heading", { name: "Entry", level: 1 })).toBeVisible();
    await ayu.page.getByLabel("Project name").fill("Rice Ledger");
    await ayu.page.locator("#en-track").selectOption("learning");
    await ayu.page.getByLabel("Problem, in one line").fill("Co-ops lose track of who owes what.");
    await ayu.page.getByRole("button", { name: /^Save/ }).first().click();
    await expect(ayu.page.getByText(/^Saved .+,/)).toBeVisible();
    await check(ayu.page, "entry", width);
    const card = { title: "Rice Ledger", tagline: "A ledger farmers keep by voice.", problem: "Co-ops lose track of who owes what.", audience: "Rice co-ops", tools: ["Claude"], maturity: "working" };
    expect((await api(ayu, "PUT", E + "/entry", card)).status).toBe(200);
    await budi.page.goto(APP + `/e/${slug}/team?s=team&tab=settings`);
    await expect(budi.page.getByText("Learning · 2 of 20 people")).toBeVisible();
    await expect(budi.page.getByLabel("Track", { exact: true })).toHaveValue("learning");
    await ayu.page.reload();
    const submit = ayu.page.getByRole("button", { name: "Submit entry", exact: true });
    await expect(submit).toBeVisible();
    await check(ayu.page, "entry-never-submitted", width);
    // A refused submit stays on the same screen. Complete the saved card and retry.
    await ayu.page.getByLabel("Solution, in one line").fill("");
    await submit.click();
    const refused = ayu.page.getByText(/^Add these first:/);
    await expect(refused).toBeVisible();
    await ayu.page.getByLabel("Solution, in one line").fill(card.tagline);
    await submit.click();
    const confirmation = ayu.page.getByText(/^Submitted .+\. You can keep editing and submit again until the deadline\.$/);
    await expect(confirmation).toBeVisible();
    await expect(refused).toBeHidden({ timeout: 1000 });
    await check(ayu.page, "entry-submitted", width);
    await ayu.page.getByLabel("Project name").fill("Rice Ledger final");
    const resubmitted = ayu.page.waitForResponse((r) => r.url().endsWith("/entry/submit") && r.status() === 200);
    await ayu.page.getByRole("button", { name: "Submit again" }).click();
    await resubmitted;
    await expect(confirmation).toBeVisible();
    expect((await api<{ entry: { title: string } }>(ayu, "GET", E + "/entry")).body.entry.title).toBe("Rice Ledger final");

    // Kopi saves without pressing Submit and is still scored in the same queue.
    const evidence = { video_url: "https://youtu.be/dQw4w9WgXcQ", code_url: "https://example.com/kopi/code" };
    expect((await api(cici, "PUT", E + "/entry", { ...card, ...evidence, title: "Kopi Map" })).status).toBe(200);

    // The deadline passes ("Close entries now"), and judging starts.
    await orga.page.goto(APP + `/e/${slug}/manage?s=overview`);
    await skipTour(orga.page);
    await orga.page.getByRole("button", { name: "Close entries now" }).click();
    await orga.page.getByRole("button", { name: "Close entries", exact: true }).click();
    await expect(orga.page.getByText("Entries are closed").first()).toBeVisible();
    expect((await api(ayu, "PUT", E + "/entry", { ...card, title: "Too late" })).status).toBeGreaterThanOrEqual(400);
    await ayu.page.reload();
    await expect(ayu.page.getByLabel("Event status")).toContainText("Entries closed");
    await expect(ayu.page.getByText(/^Submitted /)).toBeVisible();
    await expect(ayu.page.getByRole("button", { name: "Submit again" })).toHaveCount(0);
    await check(ayu.page, "entry-closed-submitted", width);
    await ayu.page.goto(APP + "/events");
    const currentEvents = ayu.page.getByRole("list", { name: "Current events" });
    await expect(currentEvents.getByText("Participant · Entries closed")).toBeVisible();
    await expect(currentEvents.getByText("Keep building")).toHaveCount(0);
    await check(ayu.page, "events-entries-closed", width);
    await moveStage(orga, slug, "judging");

    // A judge accepts the judge link and scores both teams the same.
    const jo = await person(browser, "jo", width);
    await jo.page.goto(APP + judgePath);
    await jo.page.getByRole("button", { name: "Sign in" }).click();
    await signIn(jo);
    await jo.page.getByLabel("Your name").fill("Jo");
    await jo.page.getByRole("checkbox", { name: "I agree to the code of conduct" }).check();
    await jo.page.getByRole("button", { name: "Join as judge" }).click();
    await expect(jo.page).toHaveURL(new RegExp(`/e/${slug}/judge`));
    await skipTour(jo.page);
    expect((await api(orga, "POST", E + "/assignments/generate", { apply: true })).status).toBe(200);
    const queue = (await api(jo, "GET", E + "/judge/queue")).body as { queue: { team_id: string; team: { name: string } }[] };
    expect(queue.queue.map((q) => q.team.name).sort()).toEqual(["Kopi", "Lumbung"]);
    for (const q of queue.queue) {
      await jo.page.goto(APP + `/e/${slug}/judge?s=scoring&team=${encodeURIComponent(q.team_id)}`);
      const entry = jo.page.locator("[data-tour=card]");
      for (const field of [card.problem, card.tagline, card.audience, ...card.tools, "Demo-ready"]) await expect(entry.getByText(field, { exact: true })).toBeVisible();
      if (q.team.name === "Kopi") {
        await expect(jo.page.getByRole("link", { name: /Watch demo video/ })).toHaveAttribute("href", evidence.video_url);
        await expect(jo.page.getByRole("link", { name: /Open code/ })).toHaveAttribute("href", evidence.code_url);
      } else {
        await expect(jo.page.getByRole("link", { name: /Open website/ })).toHaveAttribute("href", teamSite);
      }
      await expect(jo.page.getByRole("radiogroup").first()).toBeVisible();
      await jo.page.waitForLoadState("networkidle");
      await expect(jo.page.getByRole("dialog")).toHaveCount(0);
      for (const crit of ["Idea", "Execution", "Design", "Demo"]) await jo.page.getByRole("radiogroup", { name: crit }).getByRole("radio", { name: "4", exact: true }).click();
      await jo.page.getByLabel("Comment for the team").fill("Strong idea. Show it on a phone.");
      await expect(jo.page.getByText("Score saved").first()).toBeVisible();
      const scoringURL = jo.page.url();
      await jo.page.getByRole("button", { name: /^Save & (next|finish)$/ }).click();
      await expect(jo.page).not.toHaveURL(scoringURL);
    }
    await jo.page.goto(APP + `/e/${slug}/judge?s=queue`);
    await expect(jo.page.getByRole("heading", { name: "My teams", level: 1 })).toBeVisible();
    await check(jo.page, "judge-queue", width);

    // People's choice: the organiser turns it on; a signed-in visitor votes.
    await orga.page.goto(APP + `/e/${slug}/manage?s=settings&tab=results`);
    await orga.page.getByRole("checkbox", { name: "Let people vote for their favourite team" }).click();
    await expect.poll(async () => (await api(orga, "GET", E + "/voting")).body.enabled).toBe(true);
    const vera = await person(browser, "vera", width);
    await vera.page.goto(APP + `/e/${slug}/vote`);
    await vera.page.getByRole("link", { name: "Sign in to vote" }).first().click();
    await signIn(vera);
    await expect(vera.page).toHaveURL(/\/vote/);
    await vera.page.getByRole("listitem").filter({ hasText: "Lumbung’s site" }).getByRole("button", { name: /^Vote for this team/ }).click();
    await expect(vera.page.getByText("Your vote: Lumbung")).toBeVisible();
    await expect.poll(async () => (await api(vera, "GET", E + "/my-vote")).body.team).toBe("lumbung");
    await check(vera.page, "vote", width);

    // Results: the tie is left standing, and publishing works.
    await moveStage(orga, slug, "results");
    await orga.page.goto(APP + `/e/${slug}/manage?s=overview`);
    await orga.page.locator("[data-tour='next-move']").filter({ hasText: "Publish results" }).click();
    const publish = orga.page.getByRole("dialog");
    await expect(publish.getByRole("link", { name: /tie.break/i })).toHaveAttribute("href", /tab=judging#tie-break$/);
    await expect(publish.getByRole("columnheader", { name: /out of 100/ })).toBeVisible();
    await orga.page.getByRole("dialog").getByRole("button", { name: "Publish results" }).click();
    const tell = orga.page.getByRole("dialog", { name: "Tell participants?" });
    const email = tell.getByRole("checkbox", { name: /Email [1-9]\d* people/ });
    await email.check();
    const queued = orga.page.waitForResponse((r) => r.url().endsWith("/announcements") && r.request().method() === "POST");
    const count = (await api<{ organiser: { counts: { emailable_participants: number } } }>(orga, "GET", E)).body.organiser.counts.emailable_participants;
    await expect(email).toHaveAccessibleName(new RegExp("Email " + count + " people"));
    await tell.getByRole("button", { name: "Post", exact: true }).click();
    expect((await (await queued).json()).emails_queued).toBe(count);
    const res = (await api(orga, "GET", E + "/results")).body as { published: boolean; results: { team_name: string; rank: number; tied: boolean }[] };
    expect(res.published).toBe(true);
    expect(res.results.map((r) => [r.team_name, r.rank, r.tied]).sort()).toEqual([
      ["Kopi", 1, true],
      ["Lumbung", 1, true],
    ]);
    await orga.page.goto(APP + `/e/${slug}/manage?s=results`);
    await expect(orga.page.getByText(/^Published/).first()).toBeVisible();
    await orga.page.getByText("Preview current standings").click();
    await expect(orga.page.getByRole("columnheader", { name: /out of 100/ })).toBeVisible();
    await check(orga.page, "organiser-results", width);

    // The teams see their place and the judge's comment.
    await budi.page.goto(APP + `/e/${slug}/team?s=entry`);
    const next = budi.page.locator("section").filter({ has: budi.page.getByRole("heading", { name: "What happens next" }) });
    await expect(next.getByRole("link", { name: /results/i })).toHaveAttribute("href", /team\?s=results$/);
    await budi.page.goto(APP + `/e/${slug}/team?s=results`);
    await skipTour(budi.page);
    await expect(budi.page.getByText("Strong idea. Show it on a phone.").first()).toBeVisible();
    await check(budi.page, "team-results", width);

    // The organiser downloads the entries zip: one folder per team, with the site's files.
    const [download] = await Promise.all([orga.page.waitForEvent("download"), orga.page.getByRole("button", { name: "Entries and team sites (.zip)" }).click()]);
    const zipPath = join(dir, `entries-${width}.zip`);
    await download.saveAs(zipPath);
    const listing = execFileSync("unzip", ["-l", zipPath], { encoding: "utf8" });
    expect(listing).toMatch(/lumbung\//);
    expect(listing).toMatch(/kopi\//);
    expect(listing).toMatch(/index\.html/);

    // An announcement reaches the team; the team writes to the organisers.
    await orga.page.goto(APP + `/e/${slug}/manage?s=announcements`);
    await orga.page.getByLabel("Title").fill("Thank you");
    await orga.page.getByLabel("Message").fill("Thanks for building with us.");
    await orga.page.getByRole("button", { name: "Post", exact: true }).click();
    await expect(orga.page.getByText("Thank you", { exact: true }).first()).toBeVisible();
    await ayu.page.goto(APP + `/e/${slug}/team?s=${width === 390 ? "home" : "announcements"}`);
    await expect(ayu.page.getByText("Thanks for building with us.").first()).toBeVisible();
    await expect.poll(async () => JSON.stringify((await api(ayu, "GET", E)).body.needs_you)).not.toContain("New announcement: Thank you");
    await ayu.page.goto(APP + `/e/${slug}/team?s=announcements`);
    await expect(ayu.page.getByText("Thanks for building with us.").first()).toBeVisible();
    await check(ayu.page, "announcements", width);
    await ayu.page.goto(APP + `/e/${slug}/team?s=team`);
    await ayu.page.getByRole("button", { name: "Message the organisers" }).click();
    await ayu.page.getByRole("dialog").getByLabel("Message").fill("Can we keep the site after the event?");
    await ayu.page.getByRole("dialog").getByRole("button", { name: "Send" }).click();
    await expect(ayu.page.getByText("Sent to the organisers").first()).toBeVisible();
    await orga.page.goto(APP + `/e/${slug}/manage?s=overview`);
    const notice = orga.page.getByRole("status").filter({ hasText: "Lumbung wrote to the organisers." });
    await notice.getByRole("link", { name: "Open" }).click();
    await expect(orga.page.getByText("Can we keep the site after the event?")).toBeInViewport();

    // The only organiser cannot delete their account.
    await orga.page.goto(APP + "/account");
    await expect(orga.page.getByRole("heading", { name: "Account", level: 1 })).toBeVisible();
    await check(orga.page, "account", width);
    await orga.page.getByRole("button", { name: "Delete account" }).click();
    const sure = orga.page.getByRole("dialog", { name: "Delete your account?" });
    await sure.getByLabel(`Type ${orga.email} to confirm. This cannot be undone.`).fill(orga.email);
    await sure.getByRole("button", { name: "Delete account" }).click();
    await expect(sure.getByText("You are the only organiser of an event that has not ended")).toBeVisible();
    await check(orga.page, "account-delete-refused", width);
    expect((await api(orga, "GET", "/v1/me")).status).toBe(200);

    // The event has its own origin. Its account links still follow the
    // product session, including after signing out inside that corner.
    const publicPages = ["/", "/features", "/features.html", "/get-started", "/directory", "/companies", "/watch", "/hackathons", "/support", "/terms", "/privacy", "/report", "/missing-page", joinPath];
    const eventURL = `https://${slug}.${HOST}/`;
    for (const signedIn of [true, false]) {
      for (const url of [...publicPages.map((p) => APP + p), eventURL]) {
        await orga.page.goto(url);
        const doc = url === eventURL ? orga.page.frameLocator('iframe[title="Account"]') : orga.page;
        const corner = doc.getByRole("navigation", { name: "Account", exact: true });
        await expect(corner).toBeVisible();
        await expect(corner.getByRole("link", { name: "Sign in", exact: true })).toHaveCount(signedIn ? 0 : 1);
        for (const label of ["Your events", "Account", "Sign out"]) {
          const item = corner.getByText(label, { exact: true });
          if (signedIn) await expect(item).toBeInViewport();
          else await expect(item).toHaveCount(0);
        }
        expect(await doc.locator("body").innerText()).not.toMatch(/simple host|simple-host\.app/i);
        expect(await doc.locator('a[href*="simple-host.app"]').count()).toBe(0);
      }
      if (signedIn) {
        const frame = orga.page.frameLocator('iframe[title="Account"]');
        await frame.getByRole("button", { name: "Sign out" }).click();
        await expect(frame.getByRole("link", { name: "Sign in" })).toBeVisible();
      }
    }

    for (const p of [orga, ayu, budi, cici, jo, vera]) {
      expect(p.errors, p.name).toEqual([]);
      await p.ctx.close();
    }
  });
}

for (const width of [390, 1280]) {
  test(`in-chat actions across the event stages at ${width}`, async ({ browser }) => {
    const contexts: BrowserContext[] = [];
    const account = async (name: string) => {
      const p = await person(browser, name, width);
      contexts.push(p.ctx);
      // API sign-in needs the app origin. A static page cannot redirect while the card host opens.
      await p.page.goto(APP + "/robots.txt");
      await api(p, "POST", "/v1/auth/code", { email: p.email });
      const code = /\b(\d{6})\b/.exec(mails.filter(m => m.to === p.email).at(-1)!.text)![1];
      expect((await api(p, "POST", "/v1/auth/verify", { email: p.email, code })).status).toBe(200);
      const { body: { key } } = await api<{ key: string }>(p, "POST", "/v1/keys", { name: "In-chat test" });
      const headers = { host: HOST, "x-forwarded-proto": "https", "x-api-key": key };
      const call = async (name: string, args: Payload) => {
        const r = await p.ctx.request.post(`http://127.0.0.1:${PORT}/mcp`, {
          headers,
          data: { jsonrpc: "2.0", id: 1, method: "tools/call", params: { name, arguments: args } },
        });
        const { result } = await r.json();
        expect(result, name).toBeDefined();
        return result;
      };
      const read = async (path: string) => {
        const r = await p.ctx.request.get(`http://127.0.0.1:${PORT}${path}`, { headers });
        expect(r.status(), path).toBe(200);
        return r.json();
      };
      // The local fixture can change the account role while keeping the same event and roster.
      const setOperator = (enabled: boolean) => psql(`UPDATE people SET operator=${enabled} WHERE email='${p.email}'`, DB);
      return { page: p.page, call, read, setOperator };
    };
    try {
      await chatJourney(account, width);
    } finally {
      await Promise.all(contexts.map(context => context.close()));
    }
  });
}

for (const width of [390, 1280]) {
  test(`the operator's admin page takes an event down and restores it @${width}`, async ({ browser }) => {
    const enter = async (name: string) => {
      const p = await person(browser, name + width, width);
      await p.page.goto(APP + "/robots.txt");
      await api(p, "POST", "/v1/auth/code", { email: p.email });
      const code = /\b(\d{6})\b/.exec(mails.filter((m) => m.to === p.email).at(-1)!.text)![1];
      expect((await api(p, "POST", "/v1/auth/verify", { email: p.email, code })).status).toBe(200);
      return p;
    };
    const owner = await enter("adminorga");
    const boss = await enter("adminboss");
    const slug = "adminnight" + width;
    expect((await api(owner, "POST", "/v1/hack/events", { slug, title: "Admin night " + width, time_zone: "UTC" })).status).toBeLessThan(300);
    // Anyone else, an organiser included, sees the ordinary not-found page.
    expect((await owner.page.goto(APP + "/admin"))!.status()).toBe(404);
    psql(`UPDATE people SET operator=true WHERE email='${boss.email}'`, DB);
    expect((await boss.page.goto(APP + "/admin#events"))!.status()).toBe(200);
    await boss.page.getByRole("searchbox", { name: "Search events" }).fill(slug);
    await boss.page.getByRole("button", { name: "Actions for Admin night " + width }).filter({ visible: true }).click();
    await boss.page.getByRole("menuitem", { name: "Take down event" }).click();
    const ask = boss.page.getByRole("dialog");
    await ask.getByLabel("Reason").fill("Test hold");
    await ask.getByRole("button", { name: "Take down event" }).click();
    await expect(boss.page.getByText("Event taken down.", { exact: true })).toBeVisible();
    await check(boss.page, "admin-events", width);
    await boss.page.getByRole("button", { name: "Actions for Admin night " + width }).filter({ visible: true }).click();
    await boss.page.getByRole("menuitem", { name: "Restore event" }).click();
    await expect(boss.page.getByText("Event restored.", { exact: true })).toBeVisible();
    await owner.ctx.close();
    await boss.ctx.close();
  });
}
