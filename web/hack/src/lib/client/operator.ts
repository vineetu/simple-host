import type { Call } from "@kit/api/call";
import { E, query, seg } from "./_e";
import type { EventRow } from "./hack";

export type AdminTeam = {
  id: string;
  slug: string;
  name: string;
  url: string;
  taken_down: boolean;
  taken_down_reason: string;
};

export type AdminEvent = EventRow & {
  id: string;
  url: string;
  organiser_ids: string[];
  participants: number;
  judges: number;
  taken_down_reason: string;
  website_mode: "builtin" | "custom";
  teams: AdminTeam[];
};

export const events = async (call: Call) => (await call<{ events: AdminEvent[] }>("GET", "/v1/hack/events?all=1")).events;
export const eventHold = (call: Call, slug: string, on: boolean, reason: string) =>
  call("PUT", E(slug, "takedown"), { on, reason });
export const siteHold = (call: Call, slug: string, taken_down: boolean, reason: string) =>
  call("PATCH", "/v1/sites/" + seg(slug) + query({ owner: slug }), { taken_down, reason });
