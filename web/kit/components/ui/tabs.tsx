import type { ComponentProps } from "react";
import { Tabs as T } from "radix-ui";
import { NativeSelect } from "./input";
import { cn } from "@kit/lib/utils";

// Tabs, in one row that scrolls sideways on a narrow screen: labels on a dashed rule; the open one is underlined in teal.
export const Tabs = T.Root;

/** Long lists use the same choices and controlled value at both widths.
 * Keep the wide triggers as the panels' labels, out of the phone tab order. */
export function SectionTabs({ label, phoneLabel, options, value, onValueChange, children, ...props }: ComponentProps<typeof Tabs> & {
  label: string;
  phoneLabel: string;
  options: { id: string; label: string; count?: number }[];
  value: string;
  onValueChange: (value: string) => void;
}) {
  return (
    <Tabs {...props} value={value} onValueChange={onValueChange}>
      <NativeSelect data-section-picker aria-label={phoneLabel} className="w-full md:hidden" value={value} onChange={(e) => onValueChange(e.target.value)}>
        {options.map((o) => <option key={o.id} value={o.id}>{o.label}{o.count ? ` (${o.count})` : ""}</option>)}
      </NativeSelect>
      <TabsList aria-label={label} className="max-md:hidden">
        {options.map((o) => (
          <TabsTrigger key={o.id} value={o.id}>
            {o.label}
            {o.count ? <span className="ml-1.5 rounded-tag bg-paper-lo px-1.5 text-sm text-ink-soft">{o.count}</span> : null}
          </TabsTrigger>
        ))}
      </TabsList>
      {children}
    </Tabs>
  );
}

export function TabsList({ className, ...props }: ComponentProps<typeof T.List>) {
  return <T.List
      data-scroll-x
      className={cn(
        "-mx-4 flex gap-x-1.5 overflow-x-auto border-b-[1.5px] border-dashed border-ink-soft px-4 py-1 [scrollbar-width:none] md:mx-0 md:px-0 [&::-webkit-scrollbar]:hidden",
        className,
      )}
      {...props}
    />;
}

export function TabsTrigger({ className, ...props }: ComponentProps<typeof T.Trigger>) {
  return (
    <T.Trigger
      className={cn(
        "relative min-h-11 min-w-11 flex-none cursor-pointer rounded-tab px-2.5 text-base whitespace-nowrap text-ink-soft hover:text-ink md:px-3",
        "data-[state=active]:text-ink data-[state=active]:after:absolute data-[state=active]:after:inset-x-2.5 data-[state=active]:after:bottom-1.5 data-[state=active]:after:h-[3px] data-[state=active]:after:rounded-tag data-[state=active]:after:bg-accent",
        className,
      )}
      {...props}
    />
  );
}

export function TabsContent({ className, ...props }: ComponentProps<typeof T.Content>) {
  return <T.Content className={cn("pt-5 pb-14 focus-visible:outline-none", className)} {...props} />;
}
