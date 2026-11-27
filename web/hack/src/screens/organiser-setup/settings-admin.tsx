// Settings → Organisers (co-organisers invited by email,
// and removal) and Links (the join and judge links).
import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { AskDialog } from "@kit/components/ui/dialog";
import { Button } from "@kit/components/ui/button";
import { CopyButton } from "@kit/components/ui/copy";
import { EmptyState } from "@kit/components/ui/empty-state";
import { Field, Input } from "@kit/components/ui/input";
import { useToast } from "@kit/components/ui/toast";
import { useHack } from "@/lib/client";
import { useMe } from "@/app/data";
import { Failed } from "@/app/states";
import type { TabProps } from "./Settings";
import { errorText, Panel, useRefreshEvent } from "./common";
import { locks, TabLoading, useAnchor } from "./settings-ui";
import { LockNote } from "@/shared/locks";

type Org = {
  join_url?: string;
  judge_url?: string;
};
const org = (d: TabProps["d"]) => (d.organiser || {}) as Org;

type Person = { user_id: string; name?: string; email?: string };
type Ask = { remove: Person } | null;

export function OrganisersTab({ d }: TabProps) {
  const api = useHack();
  const qc = useQueryClient();
  const toast = useToast();
  const slug = d.event.slug;
  const lock = locks(d).settings;
  const me = useMe().data;
  const people = useQuery({ queryKey: ["people", slug], queryFn: async () => ((await api.people.list(slug)) as { organisers?: Person[] }).organisers || [] });
  const [email, setEmail] = useState("");
  const [emailErr, setEmailErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [ask, setAsk] = useState<Ask>(null);
  useAnchor(!people.isPending);
  if (people.isPending) return <TabLoading />;
  if (people.isError) return <Failed error={people.error} retry={() => people.refetch()} />;
  const organisers = people.data;
  const name = (p: Person) => p.name || p.email || "Someone";
  const label = (p: Person) => name(p) + (!!me?.id && me.id === p.user_id ? " (you)" : "");
  const invite = async () => {
    const to = email.trim();
    if (!/^[^\s@]+@[^\s@]+$/.test(to)) return setEmailErr("Enter an email address.");
    setEmailErr("");
    setBusy(true);
    try {
      await api.people.inviteOrganiser(slug, to);
      setEmail("");
      toast("Invitation sent to " + to + ". They accept it in Your events.");
    } catch (e) {
      setEmailErr(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const remove = async () => {
    if (!ask) return;
    try {
      await api.people.removeOrganiser(slug, ask.remove.user_id);
      await qc.invalidateQueries({ queryKey: ["people", slug] });
      toast(name(ask.remove) + " is no longer an organiser.");
    } catch (e) {
      toast(errorText(e), { bad: true });
    }
  };
  return (
    <>
      <LockNote reason={lock} />
      <Panel id="coorg" title="Organisers" sub="Every organiser can do everything on this event, including Delete this event. The last organiser can’t be removed.">
        <ul className="m-0 list-none rounded-field border border-rule px-3 py-1" aria-label="Organisers">
          {organisers.map((p) => (
            <li key={p.user_id} className="flex min-h-14 flex-wrap items-center gap-3 border-b border-rule py-2 last:border-b-0">
              <span className="min-w-0 flex-1">
                <span className="block text-ink">{label(p)}</span>
                {p.email && <span className="block text-sm text-ink-soft">{p.email}</span>}
              </span>
              {organisers.length > 1 && (
                <Button variant="danger" disabled={!!lock} onClick={() => setAsk({ remove: p })}>
                  Remove organiser
                </Button>
              )}
            </li>
          ))}
        </ul>
        {organisers.length <= 1 && <EmptyState title="No co-organisers yet">Invite someone you trust to run this event with you.</EmptyState>}
      </Panel>
      <Panel title="Invite a co-organiser" sub="We email them an invitation. It works only for that email address, and they accept it in Your events.">
        <form
          noValidate
          onSubmit={(e) => {
            e.preventDefault();
            void invite();
          }}
        >
          <Field id="coorg-email" label="Their email" error={emailErr}>
            <Input id="coorg-email" type="email" autoComplete="off" value={email} disabled={!!lock} aria-invalid={!!emailErr || undefined} aria-describedby="coorg-email-msg" onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <Button type="submit" disabled={!!lock || busy}>
            Send invitation
          </Button>
        </form>
      </Panel>
      <AskDialog
        open={!!ask}
        onOpenChange={(o) => !o && setAsk(null)}
        title={"Remove " + (ask ? name(ask.remove) : "") + " as organiser?"}
        body="They lose manage access to this event right away."
        confirmLabel="Remove organiser"
        danger
        onConfirm={remove}
      />
    </>
  );
}

export function LinksTab({ d }: TabProps) {
  const api = useHack();
  const toast = useToast();
  const slug = d.event.slug;
  const refresh = useRefreshEvent(slug);
  const lock = locks(d).settings;
  const o = org(d);
  const [ask, setAsk] = useState<"join" | "judge" | null>(null);
  const row = (kind: "join" | "judge", title: string, url = "") => (
    <Panel title={title}>
      <div className="flex flex-wrap gap-2">
        <Input id={kind + "-url"} aria-label={title} readOnly value={url} className="min-w-0 flex-[1_1_16rem] font-mono" />
        <CopyButton text={url} />
        <Button variant="danger" disabled={!!lock} onClick={() => setAsk(kind)}>
          New link
        </Button>
      </div>
    </Panel>
  );
  return (
    <>
      <LockNote reason={lock} />
      {row("join", "Join link", o.join_url)}
      {row("judge", "Judge link", o.judge_url)}
      <AskDialog
        open={!!ask}
        onOpenChange={(open) => !open && setAsk(null)}
        title="Make a new link?"
        body={ask === "join" ? "The old link stops working, even for people who have not used it yet. People already in the event stay." : "The old judge link stops working. Judges already in stay."}
        confirmLabel="New link"
        danger
        onConfirm={async () => {
          try {
            await api.event.newCode(slug, ask!);
            await refresh();
            toast(ask === "join" ? "New join link made. The old one no longer works." : "New judge link made. The old one no longer works.");
          } catch (e) {
            toast(errorText(e), { bad: true });
          }
        }}
      />
    </>
  );
}
