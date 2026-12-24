import { useState } from "react";
import { useNavigate } from "react-router";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "@/lib/api";
import { Button } from "@kit/components/ui/button";
import { AskDialog, Dialog, DialogActions } from "@kit/components/ui/dialog";
import { Input } from "@kit/components/ui/input";
import { Menu, type MenuItem } from "@kit/components/ui/menu";
import { useToast } from "@kit/components/ui/toast";
import { External } from "./bits";
import { pagePath, siteLabel, sitePath, useChange, useMe, type SiteItem } from "./data";

type Target = Pick<SiteItem, "name" | "owner" | "url" | "offline" | "taken_down">;

export function useSiteActions(site: Target, onPage = false) {
  const me = useMe().data!;
  const call = useApi();
  const qc = useQueryClient();
  const toast = useToast();
  const navigate = useNavigate();
  const change = useChange(site);
  const [busy, setBusy] = useState(false);
  const [asking, setAsking] = useState(false);
  const [manual, setManual] = useState(false);
  const [copyLabel, setCopyLabel] = useState("Copy address");
  const name = siteLabel(site, me);

  async function copy() {
    setCopyLabel("Copying…");
    try {
      await navigator.clipboard.writeText(site.url);
      if (onPage) setCopyLabel("Copied");
      else toast("Address copied.");
    } catch {
      if (onPage) setCopyLabel("Select and copy");
      else setManual(true);
    }
    setTimeout(() => setCopyLabel("Copy address"), 2000);
  }

  async function offline(value: boolean, undo = true) {
    setBusy(true);
    await change({ offline: value }, name + (value ? " is offline." : " is back online."), undo ? () => offline(!value, false) : undefined);
    setBusy(false);
  }

  async function bin(remove: boolean, undo = true) {
    setBusy(true);
    try {
      const path = sitePath(site, me);
      if (remove) {
        await call("DELETE", path);
        qc.removeQueries({ queryKey: ["site", site.owner, site.name] });
        if (onPage) navigate("/dashboard");
      } else {
        await call("PATCH", path, { restore: true });
      }
      await qc.invalidateQueries({ queryKey: ["sites"] });
      toast(remove ? "Deleted " + name + ". Restore it in Recently deleted within 7 days." : "Restored " + name + " with its saved data.",
        undo ? { undo: { label: "Undo", run: () => bin(!remove, false) } } : undefined);
    } catch (e) {
      toast((e as Error).message, { bad: true });
    } finally {
      setBusy(false);
    }
  }

  const toggle = () => offline(!site.offline);
  const toggleLabel = busy
    ? (site.offline ? "Putting back online…" : "Taking offline…")
    : (site.offline ? "Put back online" : "Take offline");
  const ask = () => setAsking(true);
  const items: MenuItem[] = [];
  if (!site.taken_down) {
    if (!onPage || !site.offline) items.push({ label: toggleLabel, onSelect: toggle }, { separator: true });
    items.push({ label: "Delete site", onSelect: ask, danger: true });
  }
  const dialogs = (
    <>
      {asking && <AskDialog open onOpenChange={setAsking} title={"Delete " + name + "?"}
        body="Every address stops working. You can restore the site and its saved data from Recently deleted for 7 days."
        confirmLabel="Delete site" danger onConfirm={() => bin(true)} />}
      {manual && <Dialog open onOpenChange={setManual} title="Couldn’t copy the address">
        <Input aria-label="Site address" value={site.url} readOnly onFocus={(e) => e.target.select()} />
        <DialogActions><Button onClick={() => setManual(false)}>Close</Button></DialogActions>
      </Dialog>}
    </>
  );
  return { name, busy, toggle, toggleLabel, ask, restore: () => bin(false), copy, copyLabel, items, dialogs };
}

export function ListActions({ site, wide }: { site: SiteItem; wide: boolean }) {
  const actions = useSiteActions(site);
  const navigate = useNavigate();
  const open = !site.taken_down && !site.offline && site.version > 0;
  const items: MenuItem[] = [];
  if (open && !wide) items.push({ label: "Open site ↗", href: site.url, external: true });
  for (const [tab, label] of [["versions", "Versions"], ["files", "Published files"], ["data", "Saved data"]]) {
    items.push({ label, onSelect: () => navigate(pagePath(site, tab), { state: { focusSection: true } }) });
  }
  items.push({ label: "Copy address", onSelect: actions.copy });
  if (actions.items.length) items.push({ separator: true }, ...actions.items);
  return (
    <div className="flex items-center justify-end gap-2">
      {wide && open && (
        <Button asChild variant="ghost" className="gap-1.5 px-3 text-sm">
          <a href={site.url} target="_blank" rel="noopener" aria-label={"Open " + actions.name + " in a new tab"}>Open <External /></a>
        </Button>
      )}
      <Menu label={"Actions for " + actions.name} items={items} disabled={actions.busy} />
      {actions.dialogs}
    </div>
  );
}
