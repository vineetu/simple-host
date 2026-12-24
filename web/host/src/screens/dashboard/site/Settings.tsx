import { useState } from "react";
import { Button } from "@kit/components/ui/button";
import { Check } from "@kit/components/ui/choice";
import { AskDialog } from "@kit/components/ui/dialog";
import { useChange, useMe, type Site } from "../data";
import type { useSiteActions } from "../SiteActions";
import { Part } from "../bits";

export function Settings({ site, actions }: { site: Site; actions: ReturnType<typeof useSiteActions> }) {
  const me = useMe().data!;
  const change = useChange(site);
  const [asking, setAsking] = useState(false);
  const list = (listed: boolean, undo = true) =>
    change({ listed }, actions.name + (listed ? " is on your public page." : " is off your public page."), undo ? () => list(!listed, false) : undefined);

  return (
    <>
      <Part title="Public page" note="Your public page lists the sites you choose, at your own address.">
        <Check checked={site.listed} onChange={list} disabled={site.taken_down}>
          List {site.name} on my public page
        </Check>
      </Part>
      {!site.taken_down && (
        <>
          <Part title={site.offline ? "Offline" : "Take offline"} note="While the site is offline, visitors can’t open it or save anything. Everything is kept.">
            <Button onClick={actions.toggle} disabled={actions.busy}>{actions.toggleLabel}</Button>
          </Part>
          <Part danger title="Delete this site" note="Every address stops working. You can restore the site and its saved data for 7 days.">
            <Button variant="danger" className="max-w-full" disabled={actions.busy} onClick={actions.ask}>Delete {site.name}</Button>
          </Part>
        </>
      )}
      {me.operator && (
        <Part title="Operator">
          <Button variant="danger" onClick={() => (site.taken_down ? change({ taken_down: false }, "Restored " + site.name + ".") : setAsking(true))}>
            {site.taken_down ? "Restore (operator)" : "Take down (operator)"}
          </Button>
          <AskDialog open={asking} onOpenChange={setAsking} title={"Take down " + site.name + "?"}
            body='Every address shows "This site has been taken down" and changes are refused. Restore puts it back. The owner sees your reason.'
            label="Reason, in one line" confirmLabel="Take down" danger
            onConfirm={(reason) => change({ taken_down: true, reason }, "Took down " + site.name + ".")} />
        </Part>
      )}
    </>
  );
}
