import { useState } from "react";
import { useActions } from "@kit/admin/actions";
import { Button } from "@kit/components/ui/button";
import { Dialog, DialogActions } from "@kit/components/ui/dialog";
import { Input, Label } from "@kit/components/ui/input";
import { Menu, type MenuItem } from "@kit/components/ui/menu";
import { useHack } from "@/lib/client";
import type { AdminEvent } from "@/lib/client/operator";
import { href } from "@/routes/resolve";
import type { SiteRow } from "./data";
import { useMe } from "@/app/data";

export function useHolds() {
  const api = useHack();
  const { run, ask } = useActions();

  function eventHold(e: AdminEvent) {
    if (e.taken_down) return void run(api.operator.eventHold(e.slug, false, ""), "Event restored.");
    ask({
      title: "Take down " + e.title + "?",
      body: "The event page, invitation links and team sites will be unavailable.",
      label: "Reason",
      confirmLabel: "Take down event",
      onConfirm: reason => run(api.operator.eventHold(e.slug, true, reason), "Event taken down."),
    });
  }

  function siteAction({ event, team, site, address, inactive }: SiteRow) {
    if (!team && !site) return { label: event.taken_down ? "Restore event" : "Take down event", onSelect: () => eventHold(event) };
    if ((event.stage === "archived" && !team) || (team && !site && !team.taken_down)) return;
    const held = team ? team.taken_down : site!.taken_down;
    const label = (held ? "Restore " : "Take down ") + (team ? "team site" : "site");
    const change = (reason: string) => team
      ? held ? api.teams.restore(event.slug, team.slug) : api.teams.takeDown(event.slug, team.slug, { reason })
      : api.operator.siteHold(event.slug, !held, reason);
    const onSelect = () => {
      if (held) return void run(change(""), "Site hold removed.");
      ask({
        title: inactive ? "Take down the unused custom site for " + event.title + "?" : "Take down " + address + "?",
        label: "Reason",
        confirmLabel: label,
        onConfirm: reason => run(change(reason), "Site taken down."),
      });
    };
    return { label, onSelect };
  }
  return { eventHold, siteAction };
}

export function RowActions({ event, site, remove, visible }: {
  event: AdminEvent;
  site?: SiteRow;
  remove?: () => void;
  visible?: boolean;
}) {
  const { eventHold, siteAction } = useHolds();
  const id = useMe().data?.id;
  const items: MenuItem[] = [];
  if (site) {
    if (site.status === "Live") items.push({ label: "Open site", href: site.address, external: true });
    const action = siteAction(site);
    if (action) items.push(action);
  } else {
    if (visible) items.push({ label: "View event", href: event.url, external: true });
    items.push({ label: event.taken_down ? "Restore event" : "Take down event", onSelect: () => eventHold(event) });
    if (remove) items.push({ separator: true }, { label: "Delete event", danger: true, onSelect: remove });
  }
  return (
    <div className="flex flex-wrap items-center justify-between gap-2 lg:flex-nowrap">
      <Button asChild className="max-w-full px-2 text-sm lg:whitespace-nowrap">
        <a href={href("organiser", event.slug)}>{id && event.organiser_ids.includes(id) ? "Open as organiser" : "Open as admin"}</a>
      </Button>
      {!!items.length && <Menu label={"Actions for " + (site?.team?.name || event.title)} items={items} />}
    </div>
  );
}

export function DeleteEvent({ event, close }: { event: AdminEvent; close: () => void }) {
  const api = useHack();
  const { run } = useActions();
  const [typed, setTyped] = useState("");
  const [busy, setBusy] = useState(false);
  const matches = typed === event.slug;
  return (
    <Dialog open onOpenChange={open => !open && close()} title={"Delete " + event.title + "?"}
      description="This permanently deletes the event, teams, entries and sites. The event address cannot be reused.">
      <form onSubmit={async e => {
        e.preventDefault();
        if (!matches || busy) return;
        setBusy(true);
        if (await run(api.event.remove(event.slug), "Event deleted.")) close();
        setBusy(false);
      }}>
        <Label htmlFor="delete-event">Type {event.slug} to confirm</Label>
        <Input id="delete-event" autoComplete="off" autoFocus value={typed} onChange={e => setTyped(e.target.value)} />
        <DialogActions>
          <Button onClick={close}>Cancel</Button>
          <Button type="submit" variant="danger" disabled={!matches || busy}>Delete event</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
