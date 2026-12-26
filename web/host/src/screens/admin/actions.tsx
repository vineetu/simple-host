import { useApi } from "@kit/api/call";
import { useActions as useAdminActions } from "@kit/admin/actions";
import type { Site } from "@kit/admin/data";

export function useActions() {
  const call = useApi();
  const { ask, run } = useAdminActions();
  const hold = (s: Site, on: boolean, reason: string) =>
    run(call("PATCH", "/v1/sites/" + encodeURIComponent(s.name) + "?owner=" + encodeURIComponent(s.owner),
      on ? { taken_down: true, reason } : { taken_down: false }),
      (on ? "Took down " : "Restored ") + s.name + ".", () => void hold(s, !on, reason));
  return {
    takeDown: (s: Site) => ask({
      title: "Take down " + s.name + "?",
      body: 'Every address shows "This site has been taken down" and changes are refused. Restore puts it back. The owner sees your reason.',
      label: "Reason, in one line",
      confirmLabel: "Take down",
      onConfirm: (reason) => hold(s, true, reason),
    }),
    restore: (s: Site) => void hold(s, false, s.taken_down_reason || "Taken down again"),
    makeAccount: (email: string) => run(call("POST", "/v1/admin/people", { email }), "Account made. They sign in with that email."),
  };
}
