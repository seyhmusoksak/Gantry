import { ToggleGroup } from "radix-ui";

export function Segmented<T extends string>({ value, onChange, options, label }: { value: T; onChange: (v: T) => void; options: { value: T; label: string; hint?: string }[]; label?: string }) {
  return (
    <ToggleGroup.Root type="single" value={value} onValueChange={(v) => v && onChange(v as T)} aria-label={label} className="bg-well flex h-7.5 shrink-0 rounded-[6px] p-0.5 shadow-[inset_0_0_0_1px_var(--border)]">
      {options.map((o) => (
        <ToggleGroup.Item key={o.value} value={o.value} className="text-muted-foreground hover:text-foreground data-[state=on]:bg-secondary data-[state=on]:text-foreground focus-visible:ring-ring rounded-[4px] px-2.5 text-[13px] whitespace-nowrap outline-none focus-visible:ring-2">
          {o.label}{o.hint && <span className="text-muted-foreground ml-1.5 text-xs tabular-nums">{o.hint}</span>}
        </ToggleGroup.Item>
      ))}
    </ToggleGroup.Root>
  );
}
