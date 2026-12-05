import { useState, type FormEvent } from "react";
import { Button } from "@kit/components/ui/button";
import { FieldMessage, Input, Label } from "@kit/components/ui/input";

type Props = {
  review: (email: string, password: string) => Promise<unknown>;
  busy: boolean;
  setBusy: (busy: boolean) => void;
  onSuccess: () => void;
};

export function ReviewerSignIn({ review, busy, setBusy, onSuccess }: Props) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [status, setStatus] = useState<{ text: string; bad?: boolean }>({ text: "" });

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    try {
      setStatus({ text: "Checking…" });
      await review(email.trim(), password);
      onSuccess();
    } catch (err) {
      setStatus({ text: (err as Error).message, bad: true });
    } finally {
      setBusy(false);
    }
  };

  return (
    <details className="mt-4 border-t border-rule pt-3 text-sm">
      <summary className="cursor-pointer text-ink-soft">Other ways to sign in</summary>
      <form onSubmit={submit} noValidate className="mt-3">
        <p className="mb-2 text-ink-soft">For app-directory reviewers using the demo account.</p>
        <Label htmlFor="rv-email">Reviewer email</Label>
        <Input id="rv-email" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} />
        <Label htmlFor="rv-password">Password</Label>
        <Input
          id="rv-password"
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          aria-describedby="rv-msg"
        />
        <FieldMessage id="rv-msg" tone={status.bad ? "bad" : undefined}>
          {status.text}
        </FieldMessage>
        <Button type="submit" size="lg" className="mt-3" disabled={busy}>
          Sign in
        </Button>
      </form>
    </details>
  );
}
