// Settings → Notifications: webhooks for the event's own website (a visitor
// saves something or uploads a file). Only once the event runs its own
// website; otherwise the tab says where that is set up.
import { useState, type ReactNode } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { AskDialog, Dialog, DialogActions } from "@kit/components/ui/dialog";
import { WebhookSecret } from "@/shared/WebhookSecret";
import { Button } from "@kit/components/ui/button";
import { Check } from "@kit/components/ui/choice";
import { CopyButton } from "@kit/components/ui/copy";
import { EmptyState } from "@kit/components/ui/empty-state";
import { Field, FieldMessage, Input } from "@kit/components/ui/input";
import { Notice } from "@kit/components/ui/notice";
import { useToast } from "@kit/components/ui/toast";
import { useHack } from "@/lib/client";
import { siteHooks } from "@/lib/client/webhooks";
import { href } from "@/routes/resolve";
import { AppLink } from "@/app/nav";
import { Failed } from "@/app/states";
import type { TabProps } from "./Settings";
import { errorText, Panel } from "./common";
import { eventName, NOTIFY_EVENTS, receiverName, type Hook } from "./settings";
import { locks, TabLoading } from "./settings-ui";
import { LockNote } from "@/shared/locks";

type List = { notifications?: Hook[]; limits?: { can_create?: boolean; can_manage?: boolean } };
type Secret = { secret: string; forId: string };

const codes = {
  invalid_events: "Choose at least one notification event.",
  too_many_notifications: "This site already has as many notifications as it can hold.",
  notification_access_ended: "Notifications for this site are no longer available.",
  notifications_not_enabled: "Notifications are unavailable on this server.",
  invalid_url: "Enter a full link starting with https://",
};

function AddHook({ open, onOpenChange, slug, onAdded }: { open: boolean; onOpenChange: (o: boolean) => void; slug: string; onAdded: (s: Secret | null) => void }) {
  const api = useHack();
  const blank = { url: "", events: [NOTIFY_EVENTS[0][0]], label: "", storage: "" };
  const [f, setF] = useState(blank);
  const [errs, setErrs] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const close = (o: boolean) => {
    if (!o) {
      setF(blank);
      setErrs({});
    }
    onOpenChange(o);
  };
  const save = async () => {
    const e: Record<string, string> = {};
    if (!/^https:\/\/\S+$/i.test(f.url.trim())) e.url = "Enter a full link starting with https://";
    if (!f.events.length) e.events = "Choose at least one event.";
    setErrs(e);
    if (Object.keys(e).length) return;
    const body: Record<string, unknown> = { url: f.url.trim(), events: f.events, storage: f.storage.trim(), label: f.label.trim() };
    setBusy(true);
    try {
      const r = (await api.webhooks.create(siteHooks(slug, slug), body)) as { notification?: { id: string }; secret?: string };
      onAdded(r.secret && r.notification ? { secret: r.secret, forId: r.notification.id } : null);
      close(false);
    } catch (err) {
      setErrs({ form: errorText(err, codes) });
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open={open} onOpenChange={close} title="Add notification" description="Simple Hack sends a signed message to this address each time it happens.">
      <form
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          void save();
        }}
      >
        <Field id="notify-url" label="URL" error={errs.url}>
          <Input id="notify-url" type="url" placeholder="https://hooks.slack.com/services/..." value={f.url} onChange={(e) => setF({ ...f, url: e.target.value })} aria-invalid={!!errs.url} />
        </Field>
        <fieldset className="m-0 mb-3 border-0 p-0">
          <legend className="mb-1 text-sm text-ink-soft">Send a message when</legend>
          {NOTIFY_EVENTS.map(([v, l]) => (
            <Check key={v} checked={f.events.includes(v)} onChange={(on) => setF({ ...f, events: on ? [...f.events, v] : f.events.filter((x) => x !== v) })}>
              {l}
            </Check>
          ))}
          {errs.events && <FieldMessage tone="bad">{errs.events}</FieldMessage>}
        </fieldset>
        <Field id="notify-label" label="Label (optional)">
          <Input id="notify-label" maxLength={100} value={f.label} onChange={(e) => setF({ ...f, label: e.target.value })} />
        </Field>
        <Field id="notify-storage" label="Storage (optional)" hint="Leave empty for all saved data.">
          <Input id="notify-storage" maxLength={100} placeholder="all" value={f.storage} onChange={(e) => setF({ ...f, storage: e.target.value })} />
        </Field>
        {errs.form && <FieldMessage tone="bad">{errs.form}</FieldMessage>}
        <DialogActions>
          <Button onClick={() => close(false)}>Cancel</Button>
          <Button type="submit" variant="primary" disabled={busy}>
            Add notification
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}

export function NotificationsTab({ d }: TabProps) {
  const api = useHack();
  const qc = useQueryClient();
  const toast = useToast();
  const slug = d.event.slug;
  const lock = locks(d).admin;
  const custom = (d.event as { website_mode?: string }).website_mode === "custom";
  const q = useQuery({ queryKey: ["event-hooks", slug], queryFn: () => api.webhooks.list(siteHooks(slug, slug)) as Promise<List>, enabled: custom });
  const [adding, setAdding] = useState(false);
  const [secret, setSecret] = useState<Secret | null>(null);
  const [ask, setAsk] = useState<string | null>(null);
  const reload = () => qc.invalidateQueries({ queryKey: ["event-hooks", slug] });
  const help = (
    <p className="text-sm text-ink-soft">
      Available once you put up your own website on <AppLink to={href("organiser", slug, "event-page") + "&tab=website"}>Event page → Website</AppLink>.
    </p>
  );
  const panel = (body: ReactNode, action?: ReactNode) => (
    <>
      <LockNote reason={lock} />
      <Panel title="Notifications" sub="Get a message when a visitor saves something or uploads a file on your own event website." action={action}>
        {body}
      </Panel>
    </>
  );
  if (!custom) return panel(help);
  if (q.isPending) return <TabLoading />;
  if (q.isError) return panel(<Failed error={q.error} retry={() => q.refetch()} />);
  const list = q.data.notifications || [];
  const lim = q.data.limits || {};
  const canManage = lim.can_manage !== false && !lock;
  const confirm = async () => {
    if (!ask) return;
    try {
      await api.webhooks.remove(siteHooks(slug, slug), ask);
      if (secret?.forId === ask) setSecret(null);
      await reload();
      toast("Notification removed.");
    } catch (e) {
      toast(errorText(e, codes), { bad: true });
    }
  };
  const add = lim.can_create && !lock ? <Button onClick={() => setAdding(true)}>Add notification</Button> : undefined;
  return (
    <>
      {panel(
        <>
          {!list.length && (lim.can_create ? <EmptyState title="No notifications set up">Add one to hear when visitors save something or upload a file.</EmptyState> : help)}
          <ul className="m-0 list-none p-0" aria-label="Notifications">
            {list.map((n) => (
              <li key={n.id} className="border-b border-rule py-3 last:border-b-0">
                <div className="flex flex-wrap items-baseline gap-2">
                  <span className="text-ink">{receiverName(n)}</span>
                </div>
                <p className="text-sm text-ink-soft">
                  {(n.events || []).map(eventName).join(", ")} · {n.storage || "all saved data"}
                </p>
                <div className="mt-2 flex flex-wrap gap-2">
                  <WebhookSecret id={n.id} disabled={!canManage} hooks={siteHooks(slug, slug)} onSecret={(secret) => setSecret({ secret, forId: n.id })} />
                  <Button variant="danger" disabled={!canManage} onClick={() => setAsk(n.id)}>
                    Remove
                  </Button>
                </div>
                {secret?.forId === n.id && (
                  <Notice title="Signing secret. Copy it now. It will not be shown again.">
                    <div className="mt-2 flex flex-wrap gap-2">
                      <Input readOnly aria-label="Signing secret" value={secret.secret} className="min-w-0 flex-[1_1_14rem] font-mono" />
                      <CopyButton text={secret.secret} />
                      <Button onClick={() => setSecret(null)}>Dismiss</Button>
                    </div>
                  </Notice>
                )}
              </li>
            ))}
          </ul>
          {list.length > 0 && !lim.can_create && !lock && <div className="mt-2">{help}</div>}
        </>,
        add,
      )}
      <AddHook
        open={adding}
        onOpenChange={setAdding}
        slug={slug}
        onAdded={(s) => {
          setSecret(s);
          void reload();
          toast(s ? "Notification added. Copy the signing secret below before it disappears." : "Notification added.");
        }}
      />
      <AskDialog open={!!ask} onOpenChange={(o) => !o && setAsk(null)} title="Remove this notification?" body="It stops firing right away." confirmLabel="Remove" danger onConfirm={confirm} />
    </>
  );
}
