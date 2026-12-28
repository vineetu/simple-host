import { createContext, useContext, useState, type ReactNode } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "@kit/api/call";
import { AskDialog } from "@kit/components/ui/dialog";
import { useToast } from "@kit/components/ui/toast";
import { plural } from "@kit/lib/format";
import type { Person } from "./data";

type Question = {
  title: string;
  body?: string;
  label: string;
  confirmLabel: string;
  onConfirm: (reason: string) => Promise<unknown>;
};
type Actions = {
  ask: (question: Question) => void;
  run: (change: Promise<unknown>, done: string, undo?: () => void) => Promise<boolean>;
  handleReports: (ids: number[]) => void;
  suspend: (u: Person) => void;
  enable: (u: Person) => void;
  suspendLabel: string;
  restoreLabel: string;
};
const ActionsContext = createContext<Actions | null>(null);
export const useActions = () => useContext(ActionsContext)!;

export function ActionsProvider({ children, accountLabels }: {
  children: ReactNode;
  accountLabels?: { suspend: string; restore: string; suspended: string; restored: string };
}) {
  const call = useApi();
  const qc = useQueryClient();
  const toast = useToast();
  const [question, ask] = useState<Question | null>(null);
  const run: Actions["run"] = async (change, done, undo) => {
    try {
      const b = await change as { says?: string } | undefined;
      await qc.invalidateQueries({ queryKey: ["admin"] });
      toast(b?.says || done, undo && { undo: { label: "Undo", run: undo } });
      return true;
    } catch (e) {
      toast((e as Error).message, { bad: true });
      return false;
    }
  };
  const who = (u: Person) => accountLabels ? u.email : u.handle || u.email;
  const suspendLabel = accountLabels?.suspend ?? "Suspend";
  const restoreLabel = accountLabels?.restore ?? "Re-enable";
  const setSuspended = (u: Person, suspended: boolean, reason: string) =>
    run(call("PATCH", "/v1/admin/people/" + encodeURIComponent(u.id), suspended ? { suspended, reason } : { suspended }),
      suspended ? accountLabels?.suspended ?? "Suspended " + who(u) + "." : accountLabels?.restored ?? "Re-enabled " + who(u) + ".",
      () => void setSuspended(u, !suspended, reason));
  const setHandled = (ids: number[], handled: boolean) =>
    run(call("PATCH", "/v1/admin/reports", { ids, handled }),
      plural(ids.length, "report") + (handled ? " cleared." : " put back."),
      handled ? () => void setHandled(ids, false) : undefined);

  const actions: Actions = {
    ask, run, suspendLabel, restoreLabel,
    handleReports: (ids) => void setHandled(ids, true),
    suspend: (u) => ask({
      title: "Suspend " + who(u) + "?",
      body: accountLabels ? undefined : "Their keys, connected apps and sign-in stop working and all their sites are taken down. Re-enable reverses it. The owner sees your reason.",
      label: accountLabels ? "Reason" : "Reason, in one line",
      confirmLabel: suspendLabel,
      onConfirm: (reason) => setSuspended(u, true, reason),
    }),
    enable: (u) => void setSuspended(u, false, u.suspended_reason || "Suspended again"),
  };
  return (
    <ActionsContext.Provider value={actions}>
      {children}
      {question && <AskDialog open {...question} keepOnFailure={!!accountLabels} danger onOpenChange={(o) => !o && ask(null)} />}
    </ActionsContext.Provider>
  );
}
