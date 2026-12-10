// The event Ask panel uses GET for status and POST for the streamed answer.
import type { Call } from "@kit/api/call";
import { E, type Untyped } from "./_e";
export const status = (call: Call, slug: string) => call<{ enabled?: boolean; remaining_today?: number } & Untyped>("GET", E(slug, "assistant"));
export const askPath = (slug: string) => E(slug, "assistant");
