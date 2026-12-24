import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "@/lib/api";
import { dateOf } from "@kit/lib/format";
import { Badge } from "@kit/components/ui/badge";
import { Button } from "@kit/components/ui/button";
import { AskDialog } from "@kit/components/ui/dialog";
import { Menu } from "@kit/components/ui/menu";
import { useToast } from "@kit/components/ui/toast";
import { Part } from "../bits";
import { siteLabel, sitePath, useChange, useMe, type Site } from "../data";

type Version = Site["versions"][number];
const when = (at: string) => dateOf(at) + ", " + new Date(at).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });

export function useVersions(site: Site) {
  const change = useChange(site);
  const me = useMe().data!;
  const qc = useQueryClient();
  const toast = useToast();
  const refresh = () => qc.invalidateQueries({ queryKey: ["site", site.owner, site.name] });
  const status = (n: number) => "Version " + n + (site.offline ? " selected. " + siteLabel(site, me) + " is still offline." : " is live.");
  const undo = () => select(site.live_version, false);

  async function select(n: number, reversible = true) {
    if (!(await change({ live_version: n }, status(n), reversible ? undo : undefined))) await refresh();
  }

  async function published(n: number, previous: number, removed?: string) {
    await refresh();
    void qc.invalidateQueries({ queryKey: ["sites"] });
    const message = removed ? "Removed " + removed + ". " : "";
    toast(message + status(n), previous ? { undo: { label: "Undo", run: () => select(previous, false) } } : undefined);
  }

  return { select, published, refresh };
}

export function Versions({ site, upload }: { site: Site; upload: () => void }) {
  const me = useMe().data!;
  const call = useApi();
  const toast = useToast();
  const { select, refresh } = useVersions(site);
  const [asking, setAsking] = useState<Version>();
  const [switching, setSwitching] = useState(0);
  const current = site.offline || site.taken_down;
  const label = site.offline ? "Use this version" : "Make live";
  const name = siteLabel(site, me);

  async function remove(v: Version) {
    try {
      await call("DELETE", sitePath(site, me, "/versions/" + v.n));
      toast("Deleted Version " + v.n + ".");
    } catch (e) {
      toast((e as Error).message, { bad: true });
    }
    await refresh();
  }

  return (
    <Part title="Versions" note={"Up to " + me.use.kept_versions + " versions kept."}>
      {!site.versions.length && (
        <>
          <p className="mb-3 text-ink-soft">No versions yet.</p>
          {!site.taken_down && <Button variant="primary" onClick={upload}>Upload files</Button>}
        </>
      )}
      <ul className="m-0 list-none p-0">
        {site.versions.map((v) => (
          <li key={v.n} className="flex items-center justify-between gap-2 border-b border-rule py-2.5 first:border-t">
            <div className="min-w-0 lg:flex lg:items-center lg:gap-5">
              <p>Version {v.n}</p>
              <p className="text-sm text-ink-soft">
                {when(v.at)}{v.author && " · by " + v.author}
              </p>
            </div>
            {v.n === site.live_version ? (
              <Badge tone={current ? "neutral" : "ok"}>{current ? "current" : "live"}</Badge>
            ) : !site.taken_down && (
              <div className="flex flex-none items-center gap-1.5">
                <Button className="px-2 text-sm" disabled={!!switching} aria-label={label + ", Version " + v.n}
                  onClick={async () => { setSwitching(v.n); await select(v.n); setSwitching(0); }}>
                  {switching === v.n ? "Switching…" : label}
                </Button>
                <Menu label={"Actions for Version " + v.n} disabled={!!switching}
                  items={[{ label: "Delete version", danger: true, onSelect: () => setAsking(v) }]} />
              </div>
            )}
          </li>
        ))}
      </ul>
      {site.versions.length === 1 && <p className="mt-3 text-ink-soft">No earlier versions yet.</p>}
      {asking && <AskDialog open onOpenChange={() => setAsking(undefined)}
        title={"Delete Version " + asking.n + " of " + name + "?"}
        body={when(asking.at) + ". You can’t bring this version back."}
        confirmLabel="Delete version" danger onConfirm={() => remove(asking)} />}
    </Part>
  );
}
