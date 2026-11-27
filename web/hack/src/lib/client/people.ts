// Sign-up and people: applications and approval, people, co-organisers.
import type { Call } from "@kit/api/call";
import { E, seg, type Untyped } from "./_e";

export const registration = (call: Call, slug: string) => call<Untyped>("GET", E(slug, "registration"));
export const setRegistration = (call: Call, slug: string, body: Untyped) => call<Untyped>("PUT", E(slug, "registration"), body);
export const applyForm = (call: Call, slug: string) => call<Untyped>("GET", E(slug, "apply"));
export const apply = (call: Call, slug: string, body: Untyped) => call<Untyped>("POST", E(slug, "apply"), body);
export const applications = (call: Call, slug: string) => call<Untyped>("GET", E(slug, "applications"));
export const decide = (call: Call, slug: string, user: string, body: Untyped) => call<Untyped>("POST", E(slug, "applications", seg(user), "decision"), body);
export const list = (call: Call, slug: string) => call<Untyped>("GET", E(slug, "people"));
export const remove = (call: Call, slug: string, user: string) => call<Untyped>("DELETE", E(slug, "people", seg(user)));
/** A co-organiser is invited by email; they accept in Your events. */
export const inviteOrganiser = (call: Call, slug: string, email: string) => call<{ invited?: string; id?: string }>("POST", E(slug, "organisers"), { email });
export const acceptOrganiserInvite = (call: Call, id: string) => call<{ event?: { slug?: string } } & Untyped>("POST", "/v1/hack/invites/" + seg(id) + "/accept");
export const removeOrganiser = (call: Call, slug: string, user: string) => call<Untyped>("DELETE", E(slug, "organisers", seg(user)));
/** A co-organiser invitation waiting for the signed-in person; they come with the event list (GET /v1/hack/events). */
export type Invitation = { id: string; event?: string; title?: string; invited_by?: string };
export const invitations = async (call: Call) => {
  const r = await call<unknown[] | { invitations?: Invitation[] }>("GET", "/v1/hack/events");
  return Array.isArray(r) ? [] : r.invitations || [];
};
