// What the link pages share: their header, the code of conduct, the name
// line, the signed-out step, and how they load (a refused session on a link
// page loads it again, signed out).
import type { ReactNode } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@kit/components/ui/button";
import { Field, Input } from "@kit/components/ui/input";
import { Notice } from "@kit/components/ui/notice";
import { Skeleton } from "@kit/components/ui/skeleton";
import type { ApiError } from "@kit/api/call";
import { useHack, type EventRow, type Me } from "@/lib/client";
import { goSignIn } from "@/lib/session";

export const eventPage = (slug?: string) => "/e/" + encodeURIComponent(slug || "");

/** useLink loads a link page's answer; after a refused session it asks again, signed out. */
export function useLink<T>(key: unknown[], load: () => Promise<T>) {
  return useQuery({
    queryKey: ["link", ...key],
    retry: false,
    queryFn: async () => {
      try {
        return await load();
      } catch (e) {
        if ((e as ApiError).status === 401) return await load();
        throw e;
      }
    },
  });
}

/** useAccount is the signed-in person and their events (GET /v1/me answers whether anyone is signed in). */
export function useAccount() {
  const api = useHack();
  const me = useQuery<Me>({ queryKey: ["me"], queryFn: () => api.me.get(), staleTime: 60_000 });
  const on = me.isSuccess;
  const events = useQuery<EventRow[]>({ queryKey: ["events"], queryFn: () => api.hack.events(), enabled: on });
  return { signedIn: on, me: me.data, events: events.data, ready: !me.isPending && (!on || !events.isPending) };
}

export function LinkLoading({ label }: { label: string }) {
  return (
    <div className="mx-auto mt-8 max-w-prose" role="status" aria-busy="true" aria-label={label}>
      <Skeleton className="h-9 w-72 max-w-full" />
      <Skeleton className="mt-3 h-5 w-56" />
      <Skeleton className="mt-8 h-56 w-full" />
    </div>
  );
}

/** Page is a link page's column: its heading, the lines under it, then the rest. */
export function Page({ title, lines, children }: { title: string; lines?: ReactNode[]; children?: ReactNode }) {
  return (
    <div className="mx-auto max-w-[var(--public-measure)]">
      <div className="mt-6 mb-6 md:mt-10">
        <h1 className="type-page">{title}</h1>
        {lines?.filter(Boolean).map((l, i) => (
          <p key={i} className="mt-1 text-ink-soft">
            {l}
          </p>
        ))}
      </div>
      {children}
    </div>
  );
}

/** Problem is a load that did not work: the line, in the bad tone. */
export function Problem({ title = "This link did not open", text }: { title?: string; text: string }) {
  return (
    <Page title={title}>
      <Notice tone="bad" title={text} />
    </Page>
  );
}

/** Actions is a row of buttons under a line. */
export function Actions({ children }: { children: ReactNode }) {
  return <div className="mt-4 flex flex-wrap gap-2.5">{children}</div>;
}

export function LinkButton({ href, children, primary }: { href: string; children: ReactNode; primary?: boolean }) {
  return (
    <Button variant={primary ? "primary" : "secondary"} asChild>
      <a href={href}>{children}</a>
    </Button>
  );
}

/** Coc is the platform's code of conduct and the organisers' own words. */
export function Coc({ text, extra, heading = "Code of conduct" }: { text?: string; extra?: string; heading?: string }) {
  return (
    <div className="mt-6">
      <h2 className="type-section">{heading}</h2>
      {text && <p className="mt-1.5 whitespace-pre-line text-ink-soft">{text}</p>}
      {extra?.trim() && (
        <>
          <h3 className="mt-4 text-base">From the organisers</h3>
          <p className="mt-1 whitespace-pre-line text-ink-soft">{extra.trim()}</p>
        </>
      )}
    </div>
  );
}

/** NameLine is who the person will appear as, or the field asking for a name when the account has none. */
export function NameLine({ name, id, value, onChange, error }: { name: string; id: string; value: string; onChange: (v: string) => void; error?: string }) {
  if (name)
    return (
      <p className="mb-4 text-ink-soft">
        You'll appear as <span className="text-ink">{name}</span>. Change it on <a href="/account">Account</a>.
      </p>
    );
  return (
    <Field id={id} label="Your name" hint="Saved to your account and shown in every event you join." error={error}>
      <Input
        id={id}
        maxLength={100}
        autoComplete="name"
        value={value}
        aria-invalid={!!error}
        aria-describedby={id + "-msg"}
        onChange={(e) => onChange(e.target.value)}
      />
    </Field>
  );
}

/** Sign-in returns to the invitation. Consent stays on the signed-in form. */
export function SignInStep({ label, href, children }: { label: string; href: string; children?: ReactNode }) {
  return (
    <>
      <div className="mb-6 flex flex-wrap gap-2">
        <Button variant="primary" size="lg" className="md:w-auto" onClick={goSignIn}>{label}</Button>
        <LinkButton href={href}>See the event page</LinkButton>
      </div>
      {children}
    </>
  );
}
