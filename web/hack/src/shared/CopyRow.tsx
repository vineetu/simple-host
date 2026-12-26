// Selectable addresses, commands and keys with a Copy button beside them.
import { useRef } from "react";
import { usePhone } from "@kit/app-shell/AppShell";
import { CopyButton } from "@kit/components/ui/copy";
import { Input, Textarea } from "@kit/components/ui/input";
import { cn } from "@kit/lib/utils";

export function CopyRow({ id, value, label, button = "Copy" }: { id?: string; value: string; label: string; button?: string }) {
  const phone = usePhone();
  const address = useRef<HTMLTextAreaElement>(null);
  const field = { id, value, readOnly: true, "aria-label": label, onFocus: (e: React.FocusEvent<HTMLInputElement | HTMLTextAreaElement>) => e.currentTarget.select() };
  return (
    <div className={cn("flex gap-2", !id && "mt-2 md:flex-wrap md:items-center")}>
      {phone ? (
        <Textarea ref={address} {...field} rows={2} className="min-h-12 flex-1 resize-none font-mono break-all [field-sizing:content]" />
      ) : (
        <Input {...field} className={cn("font-mono text-sm", !id && "flex-[1_1_14rem]")} />
      )}
      <CopyButton
        text={value}
        label={button}
        aria-label={button + " " + label.toLowerCase()}
        className="max-md:self-center"
        onClickCapture={() => address.current?.select()}
      />
    </div>
  );
}
