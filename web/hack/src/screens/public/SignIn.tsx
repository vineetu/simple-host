// Sign in (/signin): the platform's sign-in under Simple Hack's name. The
// emailed 6-digit code, and Google or the company sign-in when this install
// has them. Signing in sets the platform's session cookie; no key is kept
// in this browser. Afterwards the page goes to ?next, or to the person's one
// current event, or Your events; a browser already signed in goes straight on.
//   ?hop=<token>  a visitor from a team or event site: once the email is
//                 proved, the answer's next finishes on the site; a browser
//                 already signed in here is asked once per site: "Continue as <email>".
import { useEffect, useRef, useState, type ReactNode } from "react";
import { useLocation } from "react-router";
import { Button } from "@kit/components/ui/button";
import { Card, CardLead, CardTitle, Fine } from "@kit/components/ui/card";
import { FieldMessage, Input, Label } from "@kit/components/ui/input";
import type { ApiError } from "@kit/api/call";
import { paths, useHack } from "@/lib/client";
import type { Verified } from "@/lib/client/auth";
import { eventHome } from "@/routes/resolve";
import type { Role } from "@/lib/client";
import { arrival, useAuth } from "./signin-auth";
import { ReviewerSignIn } from "@kit/signin/ReviewerSignIn";
import { BAD_EMAIL, consumeNext, digits, gmailURL, isGmail, landing, message, readNext, validEmail, ways } from "./signin";

function Frame({ children }: { children: ReactNode }) {
  return <div className="mx-auto mt-8 w-full max-w-card md:mt-14">{children}</div>;
}

function Divider() {
  return (
    <div className="my-4.5 flex items-center gap-3 text-sm text-ink-faint before:flex-1 before:border-t before:border-rule after:flex-1 after:border-t after:border-rule">
      or
    </div>
  );
}

export default function SignIn() {
  const auth = useAuth();
  const api = useHack();
  const { search } = useLocation();
  const hop = new URLSearchParams(search).get("hop") || "";
  const offer = ways();

  const [step, setStep] = useState<"start" | "code" | "password" | "ask">("start");
  const [email, setEmail] = useState("");
  const [fieldErr, setFieldErr] = useState("");
  const [startMsg, setStartMsg] = useState("");
  const [code, setCode] = useState("");
  const [codeErr, setCodeErr] = useState("");
  const [signingIn, setSigningIn] = useState(false);
  const [busy, setBusy] = useState(false);
  const [resendAt, setResendAt] = useState(0);
  const [ask, setAsk] = useState({ who: "", site: "" });
  const [, tick] = useState(0);
  const lastSubmitted = useRef("");
  const emailRef = useRef<HTMLInputElement>(null);
  const codeRef = useRef<HTMLInputElement>(null);
  const started = useRef(false);

  const goOn = async () => {
    const next = consumeNext(search);
    if (next) return location.replace(next);
    let to = "/events";
    try {
      to = landing(await api.hack.events(), (role, slug) => eventHome(role as Role, slug));
    } catch {
      /* Your events, then */
    }
    location.replace(to);
  };

  const after = (v: Verified) => {
    if (v.next) return location.replace(v.next);
    if (v.confirm) {
      setAsk({ who: v.email || "", site: v.confirm });
      setStep("ask");
      return;
    }
    void goOn();
  };

  // Once: keep ?next; a browser already signed in goes straight on (a
  // visitor from a site is asked to continue, or goes back to the site).
  useEffect(() => {
    if (started.current) return;
    started.current = true;
    readNext(search);
    void (async () => {
      if (hop) {
        try {
          after(await auth.verify({ hop }));
        } catch (e) {
          const c = (e as ApiError).code;
          if (c !== "no_code" && c !== "sign_in") setStartMsg(message(e));
        }
        return;
      }
      if (await auth.who()) await goOn();
    })();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const wait = Math.max(0, Math.ceil((resendAt - Date.now()) / 1000));
  useEffect(() => {
    if (step !== "code" || wait <= 0) return;
    const t = setInterval(() => tick((n) => n + 1), 1000);
    return () => clearInterval(t);
  }, [step, wait]);

  const sendCode = async (again: boolean) => {
    const addr = email.trim().toLowerCase();
    if (!validEmail(addr)) {
      setFieldErr(BAD_EMAIL);
      emailRef.current?.focus();
      return;
    }
    setBusy(true);
    try {
      const reply = await auth.requestCode(addr);
      if (reply.method === "password") {
        setStep("password");
        return;
      }
      setEmail(addr);
      setCode("");
      setCodeErr("");
      setStartMsg("");
      setFieldErr("");
      lastSubmitted.current = "";
      setResendAt(Date.now() + 30_000);
      setStep("code");
      setTimeout(() => codeRef.current?.focus());
    } catch (e) {
      if (again && step === "code") setCodeErr(message(e));
      else {
        setStartMsg(message(e));
        setStep("start");
      }
    } finally {
      setBusy(false);
    }
  };

  const submitCode = async (value: string) => {
    const c = digits(value);
    if (c.length !== 6 || signingIn || c === lastSubmitted.current) return;
    lastSubmitted.current = c;
    setSigningIn(true);
    setCodeErr("");
    try {
      after(await auth.verify({ email: email.trim().toLowerCase(), code: c, ...(hop ? { hop } : {}) }));
    } catch (e) {
      setCodeErr(message(e));
      setSigningIn(false);
      setTimeout(() => codeRef.current?.select());
    }
  };

  const confirm = async () => {
    setBusy(true);
    try {
      after(await auth.verify({ hop, confirm: true }));
    } catch (e) {
      setStartMsg(message(e));
      setBusy(false);
    }
  };

  // The provider comes back to /signin (or the site, for a visitor), which goes on from there.
  const providerHref = (provider: string) => {
    const n = readNext(search);
    return arrival(paths.oauthStart(provider, hop ? { hop } : { next: "/signin" + (n ? "?next=" + encodeURIComponent(n) : "") }));
  };

  const problem = startMsg && (
    <p role="alert" className="mt-4 flex items-start gap-2 rounded-field border-[1.5px] border-bad px-3 py-2 text-sm text-bad">
      <span aria-hidden="true">⚠</span>
      <span>{startMsg}</span>
    </p>
  );

  if (step === "ask")
    return (
      <Frame>
        <Card aria-labelledby="signin-title">
          <CardTitle id="signin-title">Continue as</CardTitle>
          <p className="mb-2.5 text-lg">{ask.who}</p>
          <CardLead>
            to <span className="text-ink">{ask.site}</span>
          </CardLead>
          <Fine className="mt-0 mb-1">The site's owners can see the email you sign in with.</Fine>
          <Button variant="primary" size="lg" className="mt-3" onClick={() => void confirm()} disabled={busy}>
            Continue
          </Button>
          <Button
            size="lg"
            className="mt-2.5"
            disabled={busy}
            onClick={() => {
              setStep("start");
              setStartMsg("");
              setTimeout(() => emailRef.current?.focus());
            }}
          >
            Use another email
          </Button>
          <Button asChild variant="link" className="mt-2.5">
            <a href="/">Cancel</a>
          </Button>
          {problem}
        </Card>
      </Frame>
    );

  if (step === "password")
    return (
      <Frame>
        <Card aria-labelledby="signin-title">
          <CardTitle id="signin-title" className="font-normal">Sign in</CardTitle>
          <ReviewerSignIn email={email.trim()} review={auth.review} busy={busy} setBusy={setBusy}
            changeEmail={() => {
              setStep("start");
              setFieldErr("");
              setTimeout(() => emailRef.current?.focus());
            }}
            onSuccess={async () => {
              if (hop) after(await auth.verify({ hop }));
              else await goOn();
            }}
          />
        </Card>
      </Frame>
    );

  if (step === "code")
    return (
      <Frame>
        <Card aria-labelledby="signin-title">
          <CardTitle id="signin-title">Check your email</CardTitle>
          <CardLead>
            We sent a 6-digit code to <span className="text-ink">{email}</span>.{" "}
            <Button
              variant="link"
              onClick={() => {
                setStep("start");
                setCodeErr("");
                setStartMsg("");
                setSigningIn(false);
                setTimeout(() => emailRef.current?.focus());
              }}
            >
              Change
            </Button>
          </CardLead>
          <form
            noValidate
            onSubmit={(e) => {
              e.preventDefault();
              lastSubmitted.current = "";
              void submitCode(code);
            }}
          >
            <Label htmlFor="signin-code">Code</Label>
            <Input
              ref={codeRef}
              id="signin-code"
              inputMode="numeric"
              autoComplete="one-time-code"
              enterKeyHint="done"
              placeholder="······"
              value={code}
              onChange={(e) => {
                const v = digits(e.target.value);
                setCode(v);
                if (v.length === 6) void submitCode(v);
              }}
              aria-invalid={codeErr ? true : undefined}
              aria-describedby="signin-code-msg"
              className="h-15 pl-[.42em] text-center font-mono text-[30px] tracking-[.42em]"
            />
            <FieldMessage id="signin-code-msg" tone="bad">
              {codeErr}
            </FieldMessage>
            <Button type="submit" variant="primary" size="lg" className="mt-3" disabled={busy || signingIn}>
              {signingIn ? "Signing you in…" : "Sign in"}
            </Button>
          </form>
          <div className="mt-3 flex min-h-11 flex-wrap items-center justify-between gap-2 text-sm text-ink-soft">
            <span>
              {wait > 0 ? (
                <>Resend in 0:{String(wait).padStart(2, "0")}</>
              ) : (
                <Button variant="link" className="inline-flex min-h-11 items-center" onClick={() => void sendCode(true)} disabled={busy}>
                  Resend code
                </Button>
              )}
            </span>
            {isGmail(email) && (
              <a href={gmailURL()} target="_blank" rel="noopener noreferrer" className="inline-flex min-h-11 items-center">
                Open Gmail<span className="sr-only"> (opens in a new tab)</span>
              </a>
            )}
          </div>
          <Fine>Not there? Check spam, or wait a minute.</Fine>
        </Card>
      </Frame>
    );

  return (
    <Frame>
      <Card aria-labelledby="signin-title">
        <CardTitle id="signin-title">Sign in</CardTitle>
        <CardLead>{hop ? "to continue to the site. No password." : "New here? The same steps create your account."}</CardLead>
        {offer.google && (
          <Button asChild variant="google" size="lg">
            <a href={providerHref("google")}>
              <GoogleMark />
              <span>Continue with Google</span>
            </a>
          </Button>
        )}
        {offer.company && (
          <Button asChild size="lg" className={offer.google ? "mt-2.5" : undefined}>
            <a href={providerHref("company")}>Continue with {offer.company}</a>
          </Button>
        )}
        {(offer.google || offer.company) && <Divider />}
        <form
          noValidate
          onSubmit={(e) => {
            e.preventDefault();
            setStartMsg("");
            void sendCode(false);
          }}
        >
          <Label htmlFor="signin-email">Email</Label>
          <Input
            ref={emailRef}
            id="signin-email"
            type="email"
            autoComplete="username"
            placeholder="you@example.com"
            value={email}
            onChange={(e) => {
              setEmail(e.target.value);
              setFieldErr("");
            }}
            aria-invalid={fieldErr ? true : undefined}
            aria-describedby="signin-email-msg"
          />
          <FieldMessage id="signin-email-msg" tone="bad">
            {fieldErr}
          </FieldMessage>
          <Button type="submit" variant="primary" size="lg" className="mt-3" disabled={busy}>
            Continue
          </Button>
        </form>
        <Fine>
          We email you a 6-digit code. No password to remember. By continuing you agree to the <a href="/terms">Terms</a> and <a href="/privacy">Privacy</a>.
          {hop && " The site's owners can see the email you sign in with."}
        </Fine>
        {offer.reviewer && <ReviewerSignIn review={auth.review} busy={busy} setBusy={setBusy} onSuccess={goOn} />}
        {problem}
      </Card>
    </Frame>
  );
}

function GoogleMark() {
  return (
    <svg viewBox="0 0 48 48" aria-hidden="true" className="size-5 flex-none">
      <path fill="#EA4335" d="M24 9.5c3.54 0 6.71 1.22 9.21 3.6l6.85-6.85C35.9 2.38 30.47 0 24 0 14.62 0 6.51 5.38 2.56 13.22l7.98 6.19C12.43 13.72 17.74 9.5 24 9.5z" />
      <path fill="#4285F4" d="M46.98 24.55c0-1.57-.15-3.09-.38-4.55H24v9.02h12.94c-.58 2.96-2.26 5.48-4.78 7.18l7.73 6c4.51-4.18 7.09-10.36 7.09-17.65z" />
      <path fill="#FBBC05" d="M10.53 28.59c-.48-1.45-.76-2.99-.76-4.59s.27-3.14.76-4.59l-7.98-6.19C.92 16.46 0 20.12 0 24c0 3.88.92 7.54 2.56 10.78l7.97-6.19z" />
      <path fill="#34A853" d="M24 48c6.48 0 11.93-2.13 15.89-5.81l-7.73-6c-2.15 1.45-4.92 2.3-8.16 2.3-6.26 0-11.57-4.22-13.47-9.91l-7.98 6.19C6.51 42.62 14.62 48 24 48z" />
    </svg>
  );
}
