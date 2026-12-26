// Account (/account): the person's one name and sign-in email, a download
// of their data, their named keys, connected AI apps, email updates, and the
// actions that cannot be undone (sign out everywhere, delete the account),
// each in a red-edged part at the bottom of its tab. The same for every
// role. The open tab is the address's #hash. All of it is the platform's
// account (GET /v1/me) except email updates and delete, which are Hack's.
import { useState, type ReactNode } from "react";
import { useLocation, useNavigate } from "react-router";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@kit/components/ui/button";
import { Check } from "@kit/components/ui/choice";
import { CopyButton } from "@kit/components/ui/copy";
import { Dialog, DialogActions } from "@kit/components/ui/dialog";
import { Field, Input } from "@kit/components/ui/input";
import { PageTitle, Section } from "@kit/components/ui/page-shell";
import { Skeleton } from "@kit/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@kit/components/ui/tabs";
import { useToast } from "@kit/components/ui/toast";
import { useUnsaved } from "@kit/guard/unsaved";
import { useHack } from "@/lib/client";
import type { Me } from "@/lib/client/me";
import { forget } from "@/lib/session";
import { useMe } from "@/app/data";
import { Failed } from "@/app/states";
import { useAsk, type Ask } from "./Ask";
import { ConnectApps } from "./ConnectApps";
import { accountErr, keyLine } from "./data";

const TABS = [
  ["profile", "Profile"],
  ["sign-in", "Sign-in"],
  ["apps", "AI apps"],
  ["emails", "Emails"],
] as const;

/** Danger is a red-edged part at the bottom of a tab: rows of one action each. */
function Danger({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Section title={title} className="mt-10 rounded-field border-[1.5px] border-bad px-4 py-3">
      <div className="divide-y divide-rule">{children}</div>
    </Section>
  );
}

function DangerRow({ title, text, children }: { title: string; text: string; children: ReactNode }) {
  return (
    <div className="flex flex-wrap items-center gap-3 py-3">
      <div className="min-w-0 flex-[1_1_16rem]">
        <p>{title}</p>
        <p className="text-sm text-ink-soft">{text}</p>
      </div>
      {children}
    </div>
  );
}

function useSetMe() {
  const qc = useQueryClient();
  return (patch: Partial<Me>) => qc.setQueryData<Me>(["me"], (m) => ({ ...(m || {}), ...patch }));
}

// ---- Profile ----

function NamePart({ me }: { me: Me }) {
  const api = useHack();
  const toast = useToast();
  const setMe = useSetMe();
  const [name, setName] = useState(me.display_name || "");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useUnsaved(name.trim() !== (me.display_name || "").trim());
  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    setBusy(true);
    const sent = name.trim();
    try {
      const r = await api.me.rename(sent);
      const saved = typeof r?.display_name === "string" ? r.display_name : sent;
      setMe({ display_name: saved });
      setName((now) => (now.trim() === sent ? saved : now));
      toast("Saved");
    } catch (e) {
      if ((e as { status?: number }).status !== 401) setErr(accountErr(e, "Could not save"));
    } finally {
      setBusy(false);
    }
  };
  return (
    <Section title="Your name">
      <form onSubmit={save} noValidate className="max-w-prose">
        <Field
          id="acct-name"
          label={<span className="sr-only">Name</span>}
          error={err}
          hint="The one name teams, organisers and judges see in every event you join. A change here updates it everywhere at once."
        >
          <div className="flex gap-2">
            <Input id="acct-name" maxLength={100} value={name} onChange={(e) => setName(e.target.value)} aria-describedby="acct-name-msg" aria-invalid={!!err} />
            <Button type="submit" variant="primary" disabled={busy}>
              Save
            </Button>
          </div>
        </Field>
      </form>
    </Section>
  );
}

function EmailPart({ me }: { me: Me }) {
  return (
    <Section title="Email">
      <p>
        You sign in with <span className="text-ink">{me.email}</span>.
      </p>
    </Section>
  );
}

function DataPart() {
  const api = useHack();
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  return (
    <Section title="Your data">
      <p className="max-w-prose text-ink-soft">A zip of your account, your teams' sites and their saved data. We email you a link when it is ready.</p>
      <Button
        className="mt-3"
        disabled={busy}
        onClick={async () => {
          setBusy(true);
          try {
            const r = await api.me.download();
            toast(r?.says || "We are making it. You will get an email with a link when it is ready.");
          } catch (e) {
            if ((e as { status?: number }).status !== 401) toast(accountErr(e, "Could not start the download"), { bad: true });
          } finally {
            setBusy(false);
          }
        }}
      >
        Download my data
      </Button>
    </Section>
  );
}

function DeleteAccount({ me }: { me: Me }) {
  const api = useHack();
  const [open, setOpen] = useState(false);
  const [typed, setTyped] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [gone, setGone] = useState(false);
  const want = (me.email || "").toLowerCase();
  const matches = !!want && typed.trim().toLowerCase() === want;
  const leave = () => {
    forget();
    location.replace("/");
  };
  return (
    <>
      <DangerRow title="Delete your account" text="Delete your account and all its data at once and for good. Blocked while you’re the only organiser of an event that hasn’t ended.">
        <Button
          variant="danger"
          onClick={() => {
            setTyped("");
            setErr("");
            setOpen(true);
          }}
        >
          Delete account
        </Button>
      </DangerRow>
      <Dialog open={open} onOpenChange={(o) => !busy && setOpen(o)} title="Delete your account?" description="Your account and all its data go at once and for good.">
        <form
          noValidate
          onSubmit={async (e) => {
            e.preventDefault();
            if (!matches) return;
            setBusy(true);
            setErr("");
            try {
              await api.me.remove();
              setOpen(false);
              setGone(true);
            } catch (e) {
              if ((e as { status?: number }).status !== 401) setErr(accountErr(e, "Could not delete your account"));
            } finally {
              setBusy(false);
            }
          }}
        >
          <Field id="acct-delete-input" label={`Type ${me.email || "your email"} to confirm. This cannot be undone.`} error={err}>
            <Input id="acct-delete-input" type="email" autoComplete="off" autoFocus value={typed} onChange={(e) => setTyped(e.target.value)} aria-describedby="acct-delete-input-msg" />
          </Field>
          <DialogActions>
            <Button onClick={() => setOpen(false)}>Cancel</Button>
            <Button type="submit" variant="danger" disabled={busy || !matches}>
              Delete account
            </Button>
          </DialogActions>
        </form>
      </Dialog>
      <Dialog open={gone} onOpenChange={(o) => !o && leave()} title="Your account and all its data were deleted.">
        <DialogActions>
          <Button variant="primary" onClick={leave}>
            Done
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
}

// ---- Sign-in: keys and signing out everywhere ----

function KeyDialog({ apiKey, onClose }: { apiKey: string; onClose: () => void }) {
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title="Your new key" description="Copy it now for your agent or script. It is not shown again.">
      <div className="flex gap-2">
        <Input readOnly value={apiKey} aria-label="Your new key" className="h-11 font-mono text-sm" autoFocus onFocus={(e) => e.target.select()} />
        <CopyButton text={apiKey} />
      </div>
      <DialogActions>
        <Button variant="primary" onClick={onClose}>
          Done
        </Button>
      </DialogActions>
    </Dialog>
  );
}

function KeysPart({ me, ask }: { me: Me; ask: Ask }) {
  const api = useHack();
  const qc = useQueryClient();
  const [name, setName] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [shown, setShown] = useState("");
  const keys = me.keys || [];
  const make = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    if (!name.trim()) return setErr("Give the key a name, like “deploy script”.");
    setBusy(true);
    try {
      const r = await api.me.makeKey(name.trim());
      setName("");
      setShown(r.key);
      await qc.invalidateQueries({ queryKey: ["me"] });
    } catch (e) {
      if ((e as { status?: number }).status !== 401) setErr(accountErr(e, "Could not make the key"));
    } finally {
      setBusy(false);
    }
  };
  return (
    <Section title="Keys">
      <p className="mb-3 max-w-prose text-ink-soft">A key lets an agent or script act as you, without an AI app's connection. Each key has its own name, so you can stop one without the others.</p>
      {keys.length ? (
        <ul aria-label="Your keys" className="m-0 mb-4 list-none rounded-wobble border border-rule bg-card px-3 py-1">
          {keys.map((k) => (
            <li key={k.id} className="flex min-h-14 flex-wrap items-center gap-3 border-b border-rule px-1 py-2 last:border-b-0">
              <span className="min-w-0 flex-[1_1_14rem]">
                <span className="block">{k.name}</span>
                <span className="block text-sm text-ink-soft">{keyLine(k)}</span>
              </span>
              <Button
                variant="danger"
                onClick={() =>
                  ask({
                    title: "Revoke " + k.name + "?",
                    body: "It stops working at once, wherever it is used.",
                    confirmLabel: "Revoke",
                    danger: true,
                    run: async () => {
                      await api.me.revokeKey(k.id);
                      await qc.invalidateQueries({ queryKey: ["me"] });
                    },
                    failed: "Could not revoke the key",
                    done: "Revoked",
                  })
                }
              >
                Revoke
              </Button>
            </li>
          ))}
        </ul>
      ) : (
        <p className="mb-4 text-ink-soft">No keys yet.</p>
      )}
      <form onSubmit={make} noValidate className="max-w-prose">
        <Field id="acct-key-name" label="New key's name" error={err}>
          <div className="flex gap-2">
            <Input id="acct-key-name" maxLength={60} placeholder="deploy script" value={name} onChange={(e) => setName(e.target.value)} aria-describedby="acct-key-name-msg" aria-invalid={!!err} />
            <Button type="submit" disabled={busy}>
              Make key
            </Button>
          </div>
        </Field>
      </form>
      {shown && <KeyDialog apiKey={shown} onClose={() => setShown("")} />}
    </Section>
  );
}

function SignOutEverywhere({ ask }: { ask: Ask }) {
  const api = useHack();
  return (
    <DangerRow title="Sign out everywhere" text="Every browser, every sign-in on team and event sites, and every connected AI app is signed out, this one too. Keys keep working.">
      <Button
        variant="danger"
        onClick={() =>
          ask({
            title: "Sign out everywhere?",
            body: "Every browser, every sign-in on team and event sites, and every connected AI app (ChatGPT, Claude, Grok) is signed out, this one too. Your AI apps will need to connect again. Keys keep working.",
            confirmLabel: "Sign out everywhere",
            danger: true,
            run: async () => {
              await api.auth.signOut(true);
              forget();
              location.replace("/");
            },
            failed: "Could not sign out everywhere",
          })
        }
      >
        Sign out everywhere
      </Button>
    </DangerRow>
  );
}

// ---- Emails ----

function EmailsPart() {
  const api = useHack();
  const toast = useToast();
  const qc = useQueryClient();
  const prefs = useQuery({ queryKey: ["preferences"], queryFn: () => api.hack.emailPreferences() });
  const [busy, setBusy] = useState(false);
  const setWait = async (want: boolean, undo = true) => {
    setBusy(true);
    try {
      const r = await api.hack.setEmailUpdates(want);
      qc.setQueryData(["preferences"], r);
      toast("Saved", undo ? { undo: { label: "Undo", run: () => void setWait(!want, false) } } : undefined);
    } catch (e) {
      if ((e as { status?: number }).status !== 401) toast(accountErr(e, "Could not save"), { bad: true });
    } finally {
      setBusy(false);
    }
  };
  const p = prefs.data;
  return (
    <Section title="Preferences">
      <div className="max-w-prose divide-y divide-rule">
        <Check
          checked={!!(p?.email_updates && p.email_possible)}
          disabled={!p?.email_possible || busy}
          onChange={(on) => void setWait(on)}
          hint={
            p && !p.email_possible
              ? "Your account has no email address, so there's nothing to email."
              : "Team requests and invites, application answers, and changes to your team or its site. Organisers also hear about new applications. At most one email of each kind every 15 minutes."
          }
        >
          Email me when something waits on me
        </Check>
      </div>
    </Section>
  );
}

// ---- The screen ----

function Body({ me }: { me: Me }) {
  const { hash } = useLocation();
  const navigate = useNavigate();
  const [ask, askDialog] = useAsk();
  const tab = TABS.some(([id]) => "#" + id === hash) ? hash.slice(1) : "profile";
  return (
    <>
      <Tabs value={tab} onValueChange={(v) => navigate({ hash: v === "profile" ? "" : v }, { replace: true })} className="mt-5">
        <TabsList aria-label="Account">
          {TABS.map(([id, label]) => (
            <TabsTrigger key={id} value={id}>
              {label}
            </TabsTrigger>
          ))}
        </TabsList>
        <TabsContent value="profile" forceMount className="data-[state=inactive]:hidden">
          <NamePart me={me} />
          <EmailPart me={me} />
          <DataPart />
          <Danger title="Danger zone">
            <DeleteAccount me={me} />
          </Danger>
        </TabsContent>
        <TabsContent value="sign-in" forceMount className="data-[state=inactive]:hidden">
          <KeysPart me={me} ask={ask} />
          <Danger title="Danger zone">
            <SignOutEverywhere ask={ask} />
          </Danger>
        </TabsContent>
        <TabsContent value="apps" forceMount className="data-[state=inactive]:hidden">
          <ConnectApps me={me} ask={ask} />
        </TabsContent>
        <TabsContent value="emails" forceMount className="data-[state=inactive]:hidden">
          <EmailsPart />
        </TabsContent>
      </Tabs>
      {askDialog}
    </>
  );
}

export default function Account() {
  const q = useMe();
  const title = q.data?.operator ? (
    <div className="flex items-end justify-between gap-3">
      <PageTitle>Account</PageTitle>
      <Button asChild><a href="/admin">Admin</a></Button>
    </div>
  ) : <PageTitle>Account</PageTitle>;
  if (q.isPending)
    return (
      <>
        {title}
        <div className="mt-6" role="status" aria-busy="true" aria-label="Loading your account">
          <Skeleton className="h-11 w-80 max-w-full" />
          <Skeleton className="mt-6 h-24 w-full" />
          <Skeleton className="mt-3 h-24 w-full" />
        </div>
      </>
    );
  if (q.isError)
    return (
      <>
        {title}
        <Failed error={q.error} retry={() => q.refetch()} />
      </>
    );
  return (
    <>
      {title}
      <Body me={q.data as Me} />
    </>
  );
}
