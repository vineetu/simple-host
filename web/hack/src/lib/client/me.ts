// Me: the signed-in account on the platform's routes (me, name, keys,
// connected apps, download my data) and Hack's DELETE /v1/me.
import type { Call } from "@kit/api/call";
import { seg, type Untyped } from "./_e";

/** Key is one of the person's named keys (never the key itself). */
export type Key = { id: string; name: string; last4: string; created_at?: string; last_used_at?: string | null };
/** App is one connected AI app. */
export type App = { id: string; name: string; connected_at?: string };
/** Me is GET /v1/me as this app reads it. login and username are the old server's names, which the platform never sends;
 *  screens outside sign-in and account still fall back to them. */
export type Me = { id?: string; email?: string; handle?: string; display_name?: string; operator?: boolean; keys?: Key[]; apps?: App[]; login?: string; username?: string } & Untyped;

export const get = (call: Call) => call<Me>("GET", "/v1/me");
export const rename = (call: Call, display_name: string) => call<{ display_name?: string }>("PATCH", "/v1/owners/me", { display_name });
export const remove = (call: Call) => call<Untyped>("DELETE", "/v1/me");
export const makeKey = (call: Call, name: string) => call<Key & { key: string }>("POST", "/v1/keys", { name });
export const revokeKey = (call: Call, id: string) => call<Untyped>("DELETE", "/v1/keys/" + seg(id));
export const disconnect = (call: Call, id: string) => call<Untyped>("DELETE", "/v1/me/apps/" + seg(id));
export const download = (call: Call) => call<{ status?: string; says?: string }>("POST", "/v1/me/export");
