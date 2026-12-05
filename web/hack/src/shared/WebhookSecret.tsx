import { useState } from "react";
import { Button } from "@kit/components/ui/button";
import { AskDialog } from "@kit/components/ui/dialog";
import { useToast } from "@kit/components/ui/toast";
import { useHack } from "@/lib/client";
import type { Hooks } from "@/lib/client/webhooks";

export function WebhookSecret({ hooks, id, disabled, onSecret }: {
  hooks: Hooks; id: string; disabled: boolean; onSecret: (secret: string) => void;
}) {
  const api = useHack();
  const toast = useToast();
  const [open, setOpen] = useState(false);
  return <>
    <Button disabled={disabled} onClick={() => setOpen(true)}>Replace signing secret</Button>
    <AskDialog open={open} onOpenChange={setOpen} title="Replace this signing secret?"
      body="Deliveries will use the new secret immediately. Update the receiving server after you copy it."
      confirmLabel="Replace secret" onConfirm={async () => {
        try {
          const { secret } = await api.webhooks.replaceSecret(hooks, id);
          onSecret(secret);
          setOpen(false);
        } catch (err) {
          toast(err instanceof Error ? err.message : "Could not replace the secret.", { bad: true });
        }
      }} />
  </>;
}
