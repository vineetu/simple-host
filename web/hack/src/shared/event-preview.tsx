// Draft event pages need the organiser's session on the app's own host.
import type { EventDetail } from "@/lib/client";

export function draftEventPreview(ev: EventDetail["event"]) {
  if (ev.stage !== "draft") return null;
  return (
    <span className="block">
      <a href={"/e/" + encodeURIComponent(ev.slug)} target="_blank" rel="noopener noreferrer" className="inline-flex min-h-11 items-center">
        Preview: only organisers can see this until sign-up opens
      </a>
      <span className="block text-sm text-ink-soft [overflow-wrap:anywhere]">{String(ev.url || "")} goes live when you open sign-up.</span>
    </span>
  );
}
