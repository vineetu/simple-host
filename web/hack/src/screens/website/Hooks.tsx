// Team-site webhooks. The signing secret is shown when the hook is added.
import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { WebhookSecret } from "@/shared/WebhookSecret";
import { Button } from "@kit/components/ui/button";
import { CopyButton } from "@kit/components/ui/copy";
import { AskDialog } from "@kit/components/ui/dialog";
import { Field, Input } from "@kit/components/ui/input";
import { useToast } from "@kit/components/ui/toast";
import { siteHooks } from "@/lib/client/webhooks";
import { useHack } from "@/lib/client";
import { say, signedOut } from "../team/words";
import { NOTIFY_EVENTS, hookLine, receiver, type Hook, type HookList } from "./data";


export function Hooks({ slug, team }: { slug: string; team: string }) {
  const api = useHack();
  const qc = useQueryClient();
  const toast = useToast();
  const h = siteHooks(team, slug);
  const key = ["team-hooks", slug, team];
  const q = useQuery({ queryKey: key, queryFn: () => api.webhooks.list(h) as Promise<HookList> });
  const [secret, setSecret] = useState<string | null>(null);
  const [ask, setAsk] = useState<Hook | null>(null);
  const [busy, setBusy] = useState("");
  // The add form.
  const [url, setUrl] = useState("");
  const [urlErr, setUrlErr] = useState("");
  const [storage, setStorage] = useState("");
  const [label, setLabel] = useState("");

  // Left out when it does not load, or when the server has none and cannot make any.
  if (!q.data) return null;
  const limits = q.data.limits || {};
  const items = q.data.notifications || [];
  if (limits.enabled === false && !items.length) return null;
  const canManage = limits.can_manage !== false;
  const reload = () => qc.invalidateQueries({ queryKey: key });
  const run = async (id: string, fn: () => Promise<unknown>) => {
    setBusy(id);
    try {
      await fn();
      return true;
    } catch (err) {
      if (!signedOut(err)) toast(say(err), { bad: true });
      return false;
    } finally {
      setBusy("");
    }
  };

  return (
    <details className="mt-5 rounded-wobble border border-rule bg-card px-4 py-1 md:px-5">
      <summary className="flex min-h-11 cursor-pointer items-center type-section">Notifications</summary>
      <div className="pb-4">
        <p>Get a signed message when a visitor saves something or uploads a file on your team’s site.</p>
        {items.length > 0 && (
          <ul className="m-0 mt-3 list-none rounded-wobble border border-rule px-3 py-1" aria-label="Notifications">
            {items.map((n) => (
              <li key={n.id} className="border-b border-rule py-2 last:border-b-0">
                <p className="font-medium break-words">{receiver(n)}</p>
                <p className="text-sm break-words text-ink-soft">{hookLine(n)}</p>
                <div className="mt-2 flex flex-wrap gap-2">
                  <WebhookSecret id={n.id} disabled={!canManage} hooks={h} onSecret={setSecret} />
                  <Button variant="danger" disabled={!canManage} onClick={() => setAsk(n)}>
                    Remove
                  </Button>
                </div>
              </li>
            ))}
          </ul>
        )}
        {secret && (
          <div className="mt-3 rounded-field border-[1.5px] border-good bg-card px-4 py-3" role="status">
            <p>
              Signing secret (shown once): <span className="font-mono break-all">{secret}</span>
            </p>
            <div className="mt-2">
              <CopyButton text={secret} />
            </div>
          </div>
        )}
        {limits.enabled === false ? (
          <p className="mt-3 text-sm text-ink-soft">Notifications are unavailable on this server.</p>
        ) : limits.can_create === false ? (
          <p className="mt-3 text-sm text-ink-soft">New subscriptions are closed. Existing subscriptions continue after the submission deadline.</p>
        ) : (
          <form
            className="mt-4"
            onSubmit={async (e) => {
              e.preventDefault();
              const u = url.trim();
              if (!/^https:\/\//i.test(u)) return setUrlErr("Use an https URL.");
              setUrlErr("");
              const body: Record<string, unknown> = { url: u, events: NOTIFY_EVENTS, storage: storage.trim(), label: label.trim() };
              setBusy("add");
              try {
                const r = (await api.webhooks.create(h, body)) as { secret?: string };
                setSecret(r.secret || null);
                setUrl("");
                setStorage("");
                setLabel("");
                await reload();
              } catch (err) {
                if (!signedOut(err)) toast(say(err), { bad: true });
              } finally {
                setBusy("");
              }
            }}
          >
            <Field id="notif-url" label="Notification URL" error={urlErr}>
              <Input id="notif-url" type="url" placeholder="https://example.com/notify" value={url} aria-invalid={!!urlErr || undefined} aria-describedby="notif-url-msg" onChange={(e) => setUrl(e.target.value)} />
            </Field>
            <Field id="notif-storage" label="Storage (optional)">
              <Input id="notif-storage" placeholder="all" value={storage} onChange={(e) => setStorage(e.target.value)} />
            </Field>
            <Field id="notif-label" label="Label (optional)">
              <Input id="notif-label" value={label} onChange={(e) => setLabel(e.target.value)} />
            </Field>
            <Button type="submit" disabled={busy === "add"}>
              Add notification
            </Button>
          </form>
        )}
      </div>
      <AskDialog
        open={!!ask}
        onOpenChange={(o) => !o && setAsk(null)}
        title="Turn off this notification?"
        body={"Stop sending notifications to " + (ask ? receiver(ask) : "") + "."}
        confirmLabel="Turn off"
        danger
        onConfirm={async () => {
          if (ask && (await run("o", () => api.webhooks.remove(h, ask.id)))) {
            setSecret(null);
            await reload();
          }
        }}
      />
    </details>
  );
}
