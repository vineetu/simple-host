// The real service, clicked through at 390 and 1280 px: the Go binary on a
// throwaway database (in the test Postgres the Go tests use, 127.0.0.1:54329),
// a fake mail service that keeps the sign-in codes, and the browser's https
// requests for *.sh.test and *.sh.site answered by the binary.
// Pictures land in test-results/real/ to be looked at; they are not baselines.
// Redirects answered by the router make Chromium log a failed lookup for the
// next address before it is routed too, so after one the test waits for what
// the page shows, not for its address.
import { execFileSync, spawn, type ChildProcess } from "node:child_process";
import { copyFileSync, mkdirSync, mkdtempSync, openSync, readFileSync, rmSync } from "node:fs";
import http from "node:http";
import net from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, test, type BrowserContext, type Page } from "@playwright/test";
import { approvalPath, reviewerConfig, reviewerEmail, reviewerFromEmail } from "../../kit/tests/reviewer";
import { axe, layout } from "../../kit/tests/checks";

test.describe.configure({ mode: "serial" });

const NEXT = join(import.meta.dirname, "../../../next");
const SHOTS = join(import.meta.dirname, "../test-results/real");
const PG = "sh-next-test";
const DB = "fe_" + Date.now().toString(36);
let PORT = 0; // the service; the fake mail service is on a second free port
let MAILPORT = 0;
const APP = "https://sh.test";
const site = (name: string, owner: string) => `https://${name}--${owner}.sh.site`;

let server: ChildProcess;
let mail: http.Server;
let dir: string;
const codes: Record<string, string> = {};
let anaCookie = "";
let opsCookie = "";

function psql(sql: string, db = "postgres") {
  return execFileSync("docker", ["exec", PG, "psql", "-U", "postgres", "-d", db, "-tAc", sql], { encoding: "utf8" });
}

/** call is one request straight to the binary, as a script would make it. */
function call(method: string, host: string, path: string, body?: unknown, cookie = ""): Promise<{ status: number; body: unknown; cookie: string }> {
  return new Promise((resolve, reject) => {
    const data = body === undefined ? undefined : JSON.stringify(body);
    const req = http.request(
      {
        host: "127.0.0.1",
        port: PORT,
        method,
        path,
        headers: { host, "x-forwarded-proto": "https", "x-sh-csrf": "1", "content-type": "application/json", cookie },
      },
      (res) => {
        let b = "";
        res.on("data", (c) => (b += c));
        res.on("end", () => {
          const set = (res.headers["set-cookie"] || []).map((c) => c.split(";")[0]).join("; ");
          resolve({ status: res.statusCode!, body: b && b.startsWith("{") ? JSON.parse(b) : b, cookie: set || cookie });
        });
      },
    );
    req.on("error", reject);
    req.end(data);
  });
}

async function code(email: string) {
  for (let i = 0; i < 50 && !codes[email]; i++) await new Promise((r) => setTimeout(r, 100));
  const c = codes[email];
  delete codes[email];
  return c;
}

/** signInByScript signs a person in without a browser and claims their handle. */
async function signInByScript(email: string, handle: string) {
  await call("POST", "sh.test", "/v1/auth/code", { email });
  const r = await call("POST", "sh.test", "/v1/auth/verify", { email, code: await code(email), handle });
  expect(r.status).toBe(200);
  return r.cookie;
}

async function route(ctx: BrowserContext) {
  await ctx.route(/^https:\/\/[^/]*\.?sh\.(test|site)(\/|$)/, async (r) => {
    const req = r.request();
    const u = new URL(req.url());
    if (process.env.SH_DEBUG) console.log("route", req.method(), u.href);
    const headers = { ...(await req.allHeaders()), host: u.host, "x-forwarded-proto": "https" };
    delete (headers as Record<string, string>)["accept-encoding"];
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
      p.on("error", (e) => (console.log("route error", u.href, String(e)), reject(e)));
      p.end(req.postDataBuffer() ?? undefined);
    });
    await r.fulfill(res).catch((e) => console.log("route fulfill", u.href, String(e)));
  });
}

function freePort(): Promise<number> {
  return new Promise((resolve) => {
    const s = net.createServer().listen(0, "127.0.0.1", () => {
      const p = (s.address() as net.AddressInfo).port;
      s.close(() => resolve(p));
    });
  });
}

test.beforeAll(async () => {
  test.setTimeout(180_000);
  PORT = await freePort();
  MAILPORT = await freePort();
  dir = mkdtempSync(join(tmpdir(), "sh-fe-"));
  execFileSync("go", ["build", "-o", join(dir, "simple-host-next"), "./cmd/simple-host-next"], { cwd: NEXT, stdio: "inherit" });
  psql(`CREATE DATABASE ${DB}`);
  mail = http
    .createServer((req, res) => {
      let b = "";
      req.on("data", (c) => (b += c));
      req.on("end", () => {
        const m = JSON.parse(b);
        const c = /code is (\d{6})/.exec(m.text)?.[1];
        if (c) codes[m.to[0]] = c;
        res.setHeader("content-type", "application/json");
        res.end('{"id":"fake"}');
      });
    })
    .listen(MAILPORT, "127.0.0.1");
  server = spawn(join(dir, "simple-host-next"), [], {
    env: {
      ...process.env,
      ...reviewerConfig(),
      DATABASE_URL: `postgres://postgres:test@127.0.0.1:54329/${DB}?sslmode=disable`,
      SH_ADDR: `127.0.0.1:${PORT}`,
      SH_DATA_DIR: join(dir, "data"),
      SH_APP_DOMAIN: "sh.test",
      SH_SITE_DOMAIN: "sh.site",
      PASSCODE_ENC_KEY: Buffer.alloc(32, 7).toString("base64"),
      RESEND_API_KEY: "re_fake",
      SH_MAIL_URL: `http://127.0.0.1:${MAILPORT}/emails`,
      GOOGLE_CLIENT_ID: "fake.apps.googleusercontent.com",
      GOOGLE_CLIENT_SECRET: "fake",
    },
    stdio: ["ignore", openSync(join(dir, "server.log"), "w"), openSync(join(dir, "server.log"), "a")],
  });
  for (let i = 0; i < 100; i++) {
    try {
      if ((await call("GET", "sh.test", "/signin")).status === 200) break;
    } catch {
      /* not up yet */
    }
    await new Promise((r) => setTimeout(r, 100));
  }
  if (server.exitCode !== null) throw new Error("the service stopped: " + readFileSync(join(dir, "server.log"), "utf8"));
  // People and sites: ops is the operator; ana has an open, a passcode, a
  // named-people, an offline and a taken-down site.
  opsCookie = await signInByScript("ops@example.com", "ops");
  psql(`UPDATE people SET operator = true WHERE email = 'ops@example.com'`, DB);
  const ana = (anaCookie = await signInByScript("ana@example.com", "ana"));
  for (const name of ["recipes", "bakery", "club", "zine", "gone"])
    expect((await call("PUT", "sh.test", `/v1/sites/${name}`, { files: { "index.html": `<h1>${name}</h1>` } }, ana)).status).toBe(200);
  await call("PATCH", "sh.test", "/v1/sites/bakery", { access: "passcode", passcode: "crumb42x" }, ana);
  await call("PATCH", "sh.test", "/v1/sites/club", { access: "viewers", viewers: ["ben@example.com"] }, ana);
  await call("PATCH", "sh.test", "/v1/sites/zine", { offline: true }, ana);
  await signInByScript("sam@example.com", "sam");
});

test.afterAll(async () => {
  server?.kill();
  if (dir) {
    mkdirSync(SHOTS, { recursive: true });
    copyFileSync(join(dir, "server.log"), join(SHOTS, "server.log"));
  }
  mail?.close();
  try {
    psql(`DROP DATABASE IF EXISTS ${DB} WITH (FORCE)`);
  } catch {
    /* already gone */
  }
  if (dir) rmSync(dir, { recursive: true, force: true });
});

async function check(page: Page, name: string, width: number) {
  const problems = [...(await layout(page)), ...(await axe(page))];
  await page.screenshot({ path: `${SHOTS}/${name}-${width}.png`, fullPage: true });
  expect(problems, name).toEqual([]);
}

test("the installable app's files are served", async () => {
  for (const [path, type] of [
    ["/manifest.webmanifest", "application/manifest+json"],
    ["/sw.js", "javascript"],
    ["/pages.css", "text/css"],
    ["/app/icon-192.png", "image/png"],
  ]) {
    const r = await new Promise<http.IncomingMessage>((ok) => http.get({ host: "127.0.0.1", port: PORT, path, headers: { host: "sh.test" } }, ok));
    r.resume();
    expect(r.statusCode, path).toBe(200);
    expect(r.headers["content-type"], path).toContain(type);
  }
});

test("Get started keeps the ad through sign-in and takes a signed-in visitor to install", async ({ page, context }) => {
  await route(context);
  // Keep the landing page's account check pending while the browser opens the link.
  await page.route("**/v1/me", () => {});
  await page.goto(APP + "/for-business?utm_source=Search&utm_campaign=Winter");
  const start = page.getByRole("link", { name: "Get started free", exact: true }).first();
  await expect(start).toHaveAttribute("href", "/signin?next=%2Finstall&utm_source=Search&utm_campaign=Winter");
  const openStartTab = async () => {
    await start.evaluate((link) => link.setAttribute("target", "_blank"));
    const tab = page.waitForEvent("popup");
    await start.click();
    return tab;
  };
  const signup = await openStartTab();
  await expect(signup).toHaveURL((u) => u.pathname === "/signin" && u.searchParams.get("next") === "/install"
    && u.searchParams.get("utm_source") === "Search" && u.searchParams.get("utm_campaign") === "Winter");

  const google = new URL(await signup.getByRole("link", { name: "Continue with Google" }).getAttribute("href") || "", APP);
  expect(google.searchParams.get("utm_source")).toBe("Search");
  expect(google.searchParams.get("utm_campaign")).toBe("Winter");
  const email = "ad-visitor@example.com";
  await signup.getByLabel("Email", { exact: true }).fill(email);
  await signup.getByRole("button", { name: "Continue", exact: true }).click();
  await signup.getByLabel("Code", { exact: true }).fill(await code(email));
  await signup.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(signup).toHaveURL(APP + "/install");

  await signup.waitForLoadState("networkidle");

  await page.goto(APP + "/for-sellers");
  await expect(start).toHaveAttribute("href", "/signin?next=/install");
  await context.route(APP + "/v1/me", async (request) => {
    const signin = request.request().frame().page();
    await expect(signin).toHaveURL(APP + "/signin?next=/install");
    await expect(signin.getByRole("status").filter({ hasText: "Checking your account" })).toBeVisible();
    await expect(signin.locator("form")).toHaveCount(0);
    await request.fallback();
  }, { times: 1 });
  const returning = await openStartTab();
  await expect(returning).toHaveURL(APP + "/install");

  const [name, value] = opsCookie.split("=");
  await context.addCookies([{ name, value, url: APP }]);
  await signup.goto(APP + "/admin#users");
  await signup.getByRole("searchbox").fill(email);
  await expect(signup.getByText("Source: search", { exact: true }).filter({ visible: true })).toBeVisible();
  await expect(signup.getByText("Campaign: winter", { exact: true }).filter({ visible: true })).toBeVisible();
  await signup.waitForLoadState("networkidle");
});

for (const width of [390, 1280]) {
  test(`main email signs the reviewer into connector approval @${width}`, async ({ page, context }) => {
    await route(context);
    await page.setViewportSize({ width, height: 900 });
    const redirect = "https://example.com/review-callback";
    const client = await call("POST", "sh.test", "/oauth/register", {
      client_name: "Review App", redirect_uris: [redirect], token_endpoint_auth_method: "none",
    });
    expect(client.status).toBe(201);
    const next = approvalPath((client.body as { client_id: string }).client_id, redirect);
    await reviewerFromEmail(page, PORT, APP + next, join(SHOTS, `reviewer-password-${width}.png`));
    expect(codes[reviewerEmail]).toBeUndefined();
  });

  test(`sign in and run the admin page @${width}`, async ({ browser }) => {
    test.setTimeout(90_000);
    const ctx = await browser.newContext({ viewport: { width, height: 860 }, serviceWorkers: "block" });
    await route(ctx);
    const page = await ctx.newPage();
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));

    // Signed out, /admin sends to sign-in and back.
    await page.goto(APP + "/admin");
    await page.waitForURL(/\/signin\?next=%2Fadmin|\/signin\?next=\/admin/);
    await expect(page.getByRole("link", { name: "Continue with Google", exact: true })).toBeVisible();
    await check(page, "signin-email", width);
    await page.getByLabel("Email").fill("ops@example");
    await page.getByRole("button", { name: "Continue", exact: true }).click();
    await expect(page.getByRole("alert")).toHaveText("That email address does not look right.");
    await page.getByLabel("Email").fill("ops@example.com");
    await page.getByRole("button", { name: "Continue", exact: true }).click();
    await expect(page.getByRole("heading", { name: "Check your email" })).toBeVisible();
    await page.getByLabel("Code").fill("000000");
    await page.getByRole("button", { name: "Sign in", exact: true }).click();
    await expect(page.getByRole("alert")).toContainText("wrong or has run out");
    await check(page, "signin-badcode", width);
    await page.getByLabel("Code").fill(await code("ops@example.com"));
    await page.getByRole("button", { name: "Sign in", exact: true }).click();

    // Admin: overview, users, sites, API, moderation.
    await page.waitForURL(APP + "/admin");
    await expect(page.getByText("Live sites of 5", { exact: true })).toBeVisible();
    await check(page, "admin-overview", width);
    await page.getByRole("tab", { name: "Users", exact: true }).click();
    await expect(page).toHaveURL(/#users$/);
    await page.getByRole("searchbox").fill("ana");
    await expect(page.getByText(/^\(1 of \d\)$/)).toBeVisible();
    await page.getByRole("searchbox").fill("");
    await page.getByRole("combobox", { name: "Sort" }).selectOption({ label: "Handle: A to Z" });
    await check(page, "admin-users", width);
    await page.getByRole("searchbox").fill("sam");
    await page.getByRole("button", { name: "Show details", exact: true }).filter({ visible: true }).first().click();
    await page.getByRole("button", { name: "Suspend", exact: true }).click();
    await page.getByLabel("Reason, in one line").fill("Testing the suspend button");
    await check(page, "admin-suspend-dialog", width);
    await page.getByRole("dialog").getByRole("button", { name: "Suspend", exact: true }).click();
    await expect(page.getByText("Suspended sam.", { exact: true })).toBeVisible();
    await page.getByRole("searchbox").fill("");

    await page.getByRole("tab", { name: "Sites", exact: true }).click();
    await page.getByRole("button", { name: "Taken down", exact: true }).click();
    await page.getByRole("button", { name: "All", exact: true }).click();
    await page.getByRole("button", { name: "Actions for gone", exact: true }).filter({ visible: true }).click();
    await page.getByRole("menuitem", { name: "Take down", exact: true }).click();
    await page.getByLabel("Reason, in one line").fill("Breaks the rules");
    await page.getByRole("dialog").getByRole("button", { name: "Take down", exact: true }).click();
    await expect(page.getByText("Took down gone.", { exact: true })).toBeVisible();
    await check(page, "admin-sites", width);

    await page.getByRole("tab", { name: "API", exact: true }).click();
    await expect(page.getByRole("heading", { name: "Where API calls come from" })).toBeVisible();
    await page.getByRole("button", { name: "7 days", exact: true }).click();
    await expect(page.locator("[aria-busy=true]")).toHaveCount(0);
    await check(page, "admin-api", width);

    await page.getByRole("tab", { name: "Moderation", exact: true }).click();
    await expect(page.getByText("Breaks the rules", { exact: true }).filter({ visible: true }).first()).toBeVisible();
    await check(page, "admin-moderation", width);
    // Put things back for the other width.
    const back = page.getByRole("button", { name: /^(Restore|Re-enable)$/ }).filter({ visible: true });
    for (let n = await back.count(); n > 0; n--) {
      await back.first().click();
      await expect(back).toHaveCount(n - 1);
    }
    expect(errors).toEqual([]);
    await ctx.close();
  });

  test(`signing in and out, from the public pages and the app @${width}`, async ({ browser }) => {
    test.setTimeout(90_000);
    const email = `inout${width}@example.com`;
    await signInByScript(email, "inout" + width); // the account exists; the browser starts signed out
    const ctx = await browser.newContext({ viewport: { width, height: 860 }, serviceWorkers: "block" });
    await route(ctx);
    const page = await ctx.newPage();
    const bar = page.getByRole("banner");
    const signedOut = async () => {
      await expect(bar.getByRole("link", { name: "Sign in", exact: true })).toBeVisible();
      for (const name of ["Your sites", "Account", "Sign out"]) await expect(bar.getByRole("link", { name, exact: true })).toBeHidden();
    };
    const signedIn = async () => {
      for (const name of ["Your sites", "Account", "Sign out"]) await expect(bar.getByRole("link", { name, exact: true })).toBeVisible();
      await expect(bar.getByRole("link", { name: "Sign in", exact: true })).toBeHidden();
    };
    const signIn = async () => {
      await page.getByLabel("Email").fill(email);
      await page.getByRole("button", { name: "Continue", exact: true }).click();
      await page.getByLabel("Code").fill(await code(email));
      await page.getByRole("button", { name: "Sign in", exact: true }).click();
      await expect(page.getByRole("heading", { name: "Your sites" })).toBeVisible();
    };

    // Signed out: every public page offers Sign in, and nothing of an account.
    for (const path of ["/", "/docs", "/install", "/support", "/features", "/for-business", "/for-agencies", "/for-sellers", "/client-site-with-claude", "/terms", "/privacy"]) {
      await page.goto(APP + path);
      await signedOut();
    }
    await page.goto(APP + "/");
    await signedOut();
    await page.screenshot({ path: `${SHOTS}/home-signed-out-${width}.png` });
    await bar.getByRole("link", { name: "Sign in", exact: true }).click();
    await signIn();

    // Signed in: the same pages show Your sites, Account and Sign out.
    for (const path of ["/docs", "/install", "/support", "/features", "/for-business", "/for-agencies", "/for-sellers", "/client-site-with-claude", "/terms", "/privacy", "/"]) {
      await page.goto(APP + path);
      await signedIn();
    }
    await page.screenshot({ path: `${SHOTS}/home-signed-in-${width}.png` });
    await page.goto(APP + "/docs");
    await signedIn();
    await check(page, "docs-signed-in", width);
    await page.goto(APP + "/");
    await bar.getByRole("link", { name: "Account", exact: true }).click();
    await expect(page.getByRole("heading", { name: "Account", exact: true })).toBeVisible();

    // Sign out from a public page; the dashboard then asks to sign in.
    await page.goto(APP + "/docs");
    await bar.getByRole("link", { name: "Sign out", exact: true }).click();
    await signedOut();
    expect(new URL(page.url()).pathname).toBe("/");
    await page.goto(APP + "/dashboard");
    await expect(page.getByLabel("Email")).toBeVisible();

    // Sign in again and sign out from inside the app.
    await signIn();
    await page.getByRole("button", { name: "Sign out", exact: true }).click();
    await signedOut();
    await page.goto(APP + "/dashboard");
    await expect(page.getByLabel("Email")).toBeVisible();
    await ctx.close();
  });

  test(`gate pages and the visitor's sign-in @${width}`, async ({ browser }) => {
    test.setTimeout(60_000);
    const ctx = await browser.newContext({ viewport: { width, height: 860 }, serviceWorkers: "block" });
    await route(ctx);
    const page = await ctx.newPage();
    if (process.env.SH_DEBUG) page.on("requestfailed", (r) => console.log("failed", r.url(), r.failure()?.errorText));
    const noScript = async () => expect(await page.locator("script").count()).toBe(0);

    await page.goto(site("bakery", "ana"));
    await expect(page.getByRole("heading", { name: "Enter the passcode" })).toBeVisible();
    await noScript();
    await check(page, "gate-passcode", width);
    await page.getByLabel("Passcode").fill("wrong");
    await page.getByRole("button", { name: "Open site", exact: true }).click();
    await expect(page.getByRole("alert")).toContainText("not right");
    await check(page, "gate-passcode-wrong", width);

    for (const [name, title] of [
      ["zine", "This site is offline"],
      ["nothing-here", "That site isn’t here"],
    ]) {
      await page.goto(site(name, "ana"));
      await expect(page.getByRole("heading", { name: title })).toBeVisible();
      await noScript();
      await check(page, "gate-" + name, width);
    }

    // The text pages, on the shared stylesheet.
    for (const [path, title] of [
      ["/privacy", "Privacy"],
      ["/terms", "Terms"],
      ["/support", "Support"],
      ["/docs", "API reference"],
      ["/features", "How Simple Host fits together"],
      ["/for-business", "A free website for your business. Ready in minutes."],
      ["/for-agencies", "Build client sites in Claude. Send a preview your client opens with a passcode."],
      ["/client-site-with-claude", "Build a client website with Claude"],
      ["/for-sellers", "A landing page for your ads. Live in minutes."],
    ]) {
      await page.goto(APP + path);
      await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
      await check(page, "text" + path.replace("/", "-"), width);
    }

    await page.goto(site("club", "ana"));
    await expect(page.getByRole("heading", { name: "This site is private" })).toBeVisible();
    await noScript();
    await check(page, "gate-private", width);

    // Sign in from the site: the hop to the platform, then Ask for access.
    await page.getByRole("link", { name: "Sign in", exact: true }).click();
    await expect(page.getByText("to continue to the site. No password.", { exact: true })).toBeVisible();
    await check(page, "signin-hop", width);
    await page.getByLabel("Email").fill(`cy${width}@example.com`);
    await page.getByRole("button", { name: "Continue", exact: true }).click();
    await page.getByLabel("Code").fill(await code(`cy${width}@example.com`));
    await page.getByRole("button", { name: "Sign in", exact: true }).click();
    await expect(page.getByRole("heading", { name: "You do not have access" })).toBeVisible();
    await noScript();
    await check(page, "gate-ask", width);
    await page.getByRole("button", { name: "Ask for access", exact: true }).click();
    await expect(page.getByRole("status")).toContainText("We told the owner");
    await check(page, "gate-asked", width);
    // Signing out of the site (a plain form) goes back to the private page.
    await page.getByRole("button", { name: "Sign out", exact: true }).click();
    await expect(page.getByRole("heading", { name: "This site is private" })).toBeVisible();
    // Signing in there again asks who (it does not walk straight back in), and offers another email.
    await page.getByRole("link", { name: "Sign in", exact: true }).click();
    await expect(page.getByRole("heading", { name: "Continue as" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Use another email", exact: true })).toBeVisible();

    // Signed in on the platform already: a second site only asks to continue.
    // (a redirect answered by the test's router: wait for the first answer only)
    await page.goto(site("recipes", "ana") + "/_sh/signin?return=/", { waitUntil: "commit" }).catch(() => {});
    await expect(page.getByRole("heading", { name: "Continue as" })).toBeVisible();
    await check(page, "signin-continue", width);
    await page.getByRole("button", { name: "Continue", exact: true }).click();
    await expect(page.getByRole("heading", { name: "recipes" })).toBeVisible();
    await ctx.close();
  });
}

// A tiny real PNG (1 x 1), so the photo tools shrink it as they would a photo.
const PNG = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64");

for (const width of [390, 1280]) {
  test(`an upload link: add a photo @${width}`, async ({ browser }) => {
    test.setTimeout(60_000);
    const made = await call("POST", "sh.test", "/v1/sites/recipes/upload-links", { kind: "files", namespace: "photos" }, anaCookie);
    expect(made.status).toBe(200);
    const url = (made.body as { url: string }).url;
    expect(url).toMatch(/^https:\/\/sh\.test\/upload\/up_/);
    const ctx = await browser.newContext({ viewport: { width, height: 860 }, serviceWorkers: "block" });
    await route(ctx);
    const page = await ctx.newPage();
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.goto(url);
    await expect(page.getByRole("heading", { name: "Add photos and files" })).toBeVisible();
    await check(page, "upload-files", width);
    await page.locator("input[type=file]").setInputFiles({ name: "Kitchen Table.png", mimeType: "image/png", buffer: PNG });
    await expect(page.getByLabel("Name")).toHaveValue("kitchen-table");
    await expect(page.getByText("1 file ready", { exact: false })).toBeVisible();
    await page.getByLabel("Name").fill("kitchen");
    await check(page, "upload-chosen", width);
    await page.getByRole("button", { name: "Save to site", exact: true }).click();
    await expect(page.getByRole("heading", { name: "Saved to the site" })).toBeVisible();
    await expect(page.getByText(/^I added kitchen\.(webp|jpg) to the site's photos files\.$/)).toBeVisible();
    await check(page, "upload-done", width);
    // The link works once.
    await page.reload();
    await expect(page.getByRole("heading", { name: "This link does not work" })).toBeVisible();
    await expect(page.getByText("This upload link was used or has run out. Ask for a new one.")).toBeVisible();
    expect(errors).toEqual([]);
    await ctx.close();
  });
}

for (const width of [390, 1280]) {
  test(`the dashboard: list, a site's parts, the account @${width}`, async ({ browser }) => {
    test.setTimeout(90_000);
    const ctx = await browser.newContext({ viewport: { width, height: 860 }, serviceWorkers: "block" });
    await route(ctx);
    await ctx.addCookies(
      anaCookie.split("; ").map((c) => {
        const i = c.indexOf("=");
        return { name: c.slice(0, i), value: c.slice(i + 1), url: APP + "/" };
      }),
    );
    const page = await ctx.newPage();
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    const toast = (text: string | RegExp) => expect(page.getByRole("status").filter({ hasText: text }).first()).toBeVisible();

    // The list: search, filter, then a site's page.
    await page.goto(APP + "/dashboard");
    await expect(page.getByRole("heading", { name: "Your sites" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Manage bakery" }).filter({ visible: true })).toBeVisible();
    await check(page, "dash-list", width);
    await page.getByRole("searchbox").fill("bak");
    await expect(page.getByRole("link", { name: "Manage recipes" }).filter({ visible: true })).toHaveCount(0);
    await page.getByRole("searchbox").fill("");
    await page.getByRole("button", { name: "Offline", exact: true }).click();
    await expect(page.getByRole("link", { name: "Manage zine" }).filter({ visible: true })).toBeVisible();
    await page.getByRole("button", { name: "All", exact: true }).click();
    await page.getByRole("link", { name: "Manage recipes" }).filter({ visible: true }).click();
    await expect(page.getByRole("heading", { name: "recipes", exact: true })).toBeVisible();
    await expect(page.getByText("Page views", { exact: true })).toBeVisible();
    await check(page, "site-visitors", width);

    // Who can open: a passcode, then open again (asked first).
    await page.getByRole("tab", { name: "Who can open" }).click();
    await page.getByRole("radio", { name: "People with the passcode" }).click();
    await page.getByLabel("Passcode", { exact: true }).fill("rye-" + width + "-bread");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await toast("Passcode can open recipes");
    await page.getByRole("button", { name: "Show", exact: true }).click();
    await expect(page.getByText("rye-" + width + "-bread", { exact: true })).toBeVisible();
    await check(page, "site-access-passcode", width);
    await page.getByRole("radio", { name: "Anyone with the link" }).click();
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Open to anyone" }).click();
    await toast("open to anyone");

    // Versions, newest first (both widths share the site, so the numbers go on).
    await page.getByRole("tab", { name: "Versions" }).click();
    await expect(page.getByText("Version 1", { exact: true })).toBeVisible();
    const newest = Number((await page.getByText(/^Version \d+$/).first().innerText()).slice(8));
    await check(page, "site-versions", width);
    // Published files, saved data, address, alerts.
    await page.getByRole("tab", { name: "Files", exact: true }).click();
    await expect(page.getByText("index.html", { exact: true })).toBeVisible();
    await check(page, "site-files", width);
    // Add a file, remove it, put it back with Undo, then delete the version left over.
    await page.getByRole("button", { name: "Upload files", exact: true }).click();
    await page.locator("input[type=file]").first().setInputFiles({ name: "extra.html", mimeType: "text/html", buffer: Buffer.from("extra") });
    await page.getByRole("dialog").getByRole("button", { name: "Publish", exact: true }).click();
    await toast("Version " + (newest + 1) + " is live.");
    await page.getByRole("button", { name: "Actions for extra.html" }).click();
    await page.getByRole("menuitem", { name: "Remove file" }).click();
    await toast("Removed extra.html. Version " + (newest + 2) + " is live.");
    await expect(page.getByText("extra.html", { exact: true })).toHaveCount(0);
    await page.getByRole("button", { name: "Undo", exact: true }).click();
    await toast("Version " + (newest + 1) + " is live.");
    await expect(page.getByText("extra.html", { exact: true })).toBeVisible();
    await page.getByRole("tab", { name: "Versions" }).click();
    await page.getByRole("button", { name: "Actions for Version " + (newest + 2) }).click();
    await page.getByRole("menuitem", { name: "Delete version" }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Delete version" }).click();
    await toast("Deleted Version " + (newest + 2) + ".");
    await page.getByRole("button", { name: "Make live, Version 1" }).click();
    await toast("Version 1 is live.");
    await page.getByRole("tab", { name: "Saved data" }).click();
    await check(page, "site-data", width);
    await page.getByRole("tab", { name: "Address" }).click();
    await page.getByLabel("Short name").fill("anas-recipes-" + width);
    await page.getByRole("button", { name: "Get it", exact: true }).click();
    await toast("now also answers at anas-recipes-" + width);
    await check(page, "site-address", width);
    await page.getByRole("button", { name: "Let it go", exact: true }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Let it go" }).click();
    await toast("short address is gone");
    await page.getByRole("tab", { name: "Alerts" }).click();
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await toast("Saved");

    // Settings: offline with Undo.
    await page.getByRole("tab", { name: "Settings" }).click();
    await page.getByRole("button", { name: "Take offline", exact: true }).click();
    await toast("recipes is offline.");
    await expect(page.getByRole("alert").filter({ hasText: "This site is offline" })).toBeVisible();
    await check(page, "site-settings-offline", width);
    await page.getByRole("button", { name: "Undo", exact: true }).click();
    await toast("recipes is back online.");

    // The account: a key, shown once, then revoked.
    await page.goto(APP + "/dashboard/account#keys");
    await expect(page.getByRole("heading", { name: "Account" })).toBeVisible();
    await page.getByLabel("New key, for").fill("test " + width);
    await page.getByRole("button", { name: "Make key", exact: true }).click();
    await expect(page.getByText("Your new key. It is shown only this once.")).toBeVisible();
    await check(page, "account-keys", width);
    await page.getByRole("button", { name: "Revoke" }).last().click();
    await page.getByRole("dialog").getByRole("button", { name: "Revoke" }).click();
    await toast("Revoked test " + width);
    await page.getByRole("tab", { name: "Profile" }).click();
    await check(page, "account-profile", width);
    expect(errors).toEqual([]);
    await ctx.close();
  });
}
