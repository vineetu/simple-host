// Auth / session: the platform's sign-in (routes 1 to 5): an emailed code,
// Google or the company sign-in, signing out here or everywhere.
import type { Call } from "@kit/api/call";

/** Verified is POST /v1/auth/verify's answer: with a hop, next finishes on the site, or confirm asks once. */
export type Verified = { id?: string; email?: string; handle?: string; next?: string; confirm?: string };

export const requestCode = (call: Call, email: string) => call<{ sent: boolean; method?: "password" }>("POST", "/v1/auth/code", { email });
export const verify = (call: Call, body: { email?: string; code?: string; hop?: string; confirm?: boolean }) => call<Verified>("POST", "/v1/auth/verify", body);
export const review = (call: Call, email: string, password: string) => call("POST", "/v1/auth/reviewer", { email, password });
/** The provider sign-in is a page load, not a call: /v1/auth/oauth/{google|company}?next=… (or ?hop=… for a site's visitor). */
export const oauthStart = (provider: string, q: { next?: string; hop?: string }) =>
  "/v1/auth/oauth/" + encodeURIComponent(provider) + "?" + new URLSearchParams(q.hop ? { hop: q.hop } : { next: q.next || "/signin" });
export const signOut = (call: Call, everywhere = false) => call<{ signed_out?: boolean }>("POST", "/v1/auth/signout", everywhere ? { everywhere: true } : {});
