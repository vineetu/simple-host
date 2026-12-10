// The two products serve their own sign-in page during connector approval.
import { pbkdf2Sync, randomBytes } from "node:crypto";
import { expect, type Page } from "@playwright/test";

export const reviewerEmail = "reviewer@example.test";
export const reviewerPassword = randomBytes(24).toString("base64url");

export function reviewerConfig() {
  const salt = randomBytes(16);
  const key = pbkdf2Sync(reviewerPassword, salt, 600_000, 32, "sha256");
  return {
    SH_REVIEW_EMAIL: reviewerEmail,
    SH_REVIEW_PASSWORD_HASH: ["pbkdf2-sha256", 600_000, salt.toString("base64url"), key.toString("base64url")].join("$"),
  };
}

export function approvalPath(clientID: string, redirect: string) {
  return "/oauth/authorize?" + new URLSearchParams({
    response_type: "code", client_id: clientID, redirect_uri: redirect,
    code_challenge: randomBytes(32).toString("base64url"), code_challenge_method: "S256",
  });
}

export async function reviewerFromEmail(page: Page, port: number, approvalURL: string, screenshot: string) {
  // Chromium resolves a redirect from a fulfilled route outside the test
  // router. Follow the real service's Location on the routed test domain.
  const url = new URL(approvalURL);
  const approval = await page.request.get(`http://127.0.0.1:${port}${url.pathname}${url.search}`, {
    headers: { host: url.host, "x-forwarded-proto": "https" }, maxRedirects: 0,
  });
  expect(approval.status()).toBe(302);
  const location = approval.headers().location;
  expect(location).toMatch(/^\/signin\?next=/);
  await page.goto(url.origin + location);
  const email = page.getByLabel("Email", { exact: true });
  await email.fill(reviewerEmail);
  const next = page.getByRole("button", { name: "Continue", exact: true });
  await next.click();
  const password = page.getByLabel("Password", { exact: true });
  await expect(password).toBeVisible();
  await page.getByRole("button", { name: "Change", exact: true }).click();
  await expect(email).toBeEditable();
  await expect(email).toHaveValue(reviewerEmail);
  await next.click();
  await expect(password).toBeFocused();
  await expect(email).toHaveAttribute("autocomplete", "username");
  await expect(password).toHaveAttribute("autocomplete", "current-password");
  await page.screenshot({ path: screenshot, fullPage: true });
  const submit = page.getByRole("button", { name: "Sign in", exact: true });
  await password.fill("incorrect");
  await submit.click();
  await expect(page.getByRole("alert")).toHaveText("That email and password do not match the reviewer account.");
  await password.fill(reviewerPassword);
  await submit.click();
  await expect(page.getByRole("button", { name: "Connect", exact: true })).toBeVisible();
  await expect(page).toHaveURL(approvalURL);
}
