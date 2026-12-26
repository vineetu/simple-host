import { Badge } from "@kit/components/ui/badge";
import { Button } from "@kit/components/ui/button";
import { ModerationTab as Moderation } from "@kit/admin/Moderation";
import { ownerName, type AdminData } from "@kit/admin/data";
import { dashLink } from "./data";
import { useActions } from "./actions";

export function ModerationTab({ d }: { d: AdminData }) {
  const act = useActions();
  return (
    <Moderation
      d={d}
      owner
      note="Pages visitors reported. Taking the site down closes its reports."
      title="Taken down"
      restrictionNote="Sites taken down and suspended accounts. Nothing is deleted; Restore and Re-enable put them back."
      report={(r) => {
        const s = d.byHandle[r.owner]?.siteList.find((x) => x.name === r.site);
        if (!s) return {};
        return {
          description: <div className="text-xs text-ink-soft">{s.name} of {s.owner}</div>,
          actions: (
            <div className="flex flex-wrap items-center gap-2">
              {s.taken_down ? <Badge tone="down">taken down</Badge> :
                <Button variant="danger" onClick={() => act.takeDown(s)}>Take down</Button>}
              <Button asChild><a href={dashLink(s)}>Open</a></Button>
            </div>
          ),
        };
      }}
      restrictions={d.sites.filter((s) => s.taken_down && !s.owner_suspended).map(s => ({
        id: "s" + s.id,
        what: <><strong>{s.name}</strong> <Badge tone="down">taken down</Badge></>,
        owner: ownerName(s),
        reason: s.taken_down_reason,
        action: <Button onClick={() => act.restore(s)}>Restore</Button>,
      }))}
    />
  );
}
