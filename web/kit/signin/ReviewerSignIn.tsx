import { useState, type FormEvent } from "react";
import { Button } from "@kit/components/ui/button";
import { CardLead } from "@kit/components/ui/card";
import { FieldMessage, Input, Label } from "@kit/components/ui/input";

type Props = {
  email?: string;
  changeEmail?: () => void;
  review: (email: string, password: string) => Promise<unknown>;
  busy: boolean;
  setBusy: (busy: boolean) => void;
  onSuccess: () => void | Promise<void>;
};

export function ReviewerSignIn({ email, changeEmail, review, busy, setBusy, onSuccess }: Props) {
  const [reviewerEmail, setReviewerEmail] = useState("");
  const [password, setPassword] = useState("");
  const [status, setStatus] = useState<{ text: string; bad?: boolean }>({ text: "" });

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    try {
      setStatus({ text: "Checking…" });
      await review((email ?? reviewerEmail).trim(), password);
      await onSuccess();
    } catch (err) {
      setStatus({ text: (err as Error).message, bad: true });
    } finally {
      setBusy(false);
    }
  };

  const form = (
    <form onSubmit={submit} noValidate className="mt-3">
      {changeEmail ? (
        <CardLead>This is the demo account for app reviewers. Enter the password you were given.</CardLead>
      ) : (
        <p className="mb-2 text-ink-soft">For app-directory reviewers using the demo account.</p>
      )}
      <div className="flex items-baseline justify-between">
        <Label htmlFor="rv-email" className={changeEmail && "font-normal"}>{changeEmail ? "Email" : "Reviewer email"}</Label>
        {changeEmail && <Button variant="link" className="min-h-11" disabled={busy} onClick={changeEmail}>Change</Button>}
      </div>
      <Input id="rv-email" name="username" type="email" autoComplete="username" readOnly={!!changeEmail}
        value={email ?? reviewerEmail} onChange={(e) => setReviewerEmail(e.target.value)} />
      <Label htmlFor="rv-password" className={changeEmail && "mt-3 font-normal"}>Password</Label>
      <Input id="rv-password" name="password" type="password" autoComplete="current-password" autoFocus={!!changeEmail}
        value={password} onChange={(e) => setPassword(e.target.value)} aria-describedby="rv-msg" aria-invalid={status.bad || undefined} />
      <FieldMessage id="rv-msg" tone={status.bad ? "bad" : undefined}>{status.text}</FieldMessage>
      <Button type="submit" variant={changeEmail ? "primary" : "secondary"} size="lg" className={changeEmail ? "mt-3 font-normal" : "mt-3"} disabled={busy}>
        Sign in
      </Button>
    </form>
  );
  if (changeEmail) return form;
  return (
    <details className="mt-4 border-t border-rule pt-3 text-sm">
      <summary className="cursor-pointer text-ink-soft">Other ways to sign in</summary>
      {form}
    </details>
  );
}
