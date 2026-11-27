// A participant's own team: joining, leaving and the requests. Changing the
// team itself uses the team routes in teams.ts, where rights decide.
import type { Call } from "@kit/api/call";
import { E, seg, type Untyped } from "./_e";

export const join = (call: Call, slug: string, body: Untyped) => call<Untyped>("POST", E(slug, "teams", "join"), body);
export const leave = (call: Call, slug: string) => call<Untyped>("POST", E(slug, "teams", "leave"));
export const askToJoin = (call: Call, slug: string, team: string, body: Untyped = {}) => call<Untyped>("POST", E(slug, "teams", seg(team), "requests"), body);
export const withdrawRequest = (call: Call, slug: string, id: string) => call<Untyped>("DELETE", E(slug, "requests", seg(id)));
export const answerRequest = (call: Call, slug: string, id: string, answer: "accept" | "decline") => call<Untyped>("POST", E(slug, "requests", seg(id), answer));
export const setLooking = (call: Call, slug: string, body: Untyped) => call<Untyped>("PUT", E(slug, "me", "looking"), body);
export const site = (call: Call, slug: string) => call<Untyped>("GET", E(slug, "site"));
