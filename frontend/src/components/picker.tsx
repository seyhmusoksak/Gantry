import { Check, ChevronsUpDown } from "lucide-react";
import { useState } from "react";
import type { Icon } from "@/components/panel";
import { Button } from "@/components/ui/button";
import { Command, CommandEmpty, CommandInput, CommandItem, CommandList } from "@/components/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { cn } from "@/lib/utils";
import { Flag } from "./tag";

export interface PickerOption { value: string; label: string; hint?: string; flag?: boolean }

/** A select box; long lists can be searched by typing. */
export function Picker({ icon: Icon, label, value, options, onChange, disabled }: { icon: Icon; label: string; value: string; options: PickerOption[]; onChange: (v: string) => void; disabled?: boolean }) {
  const [open, setOpen] = useState(false);
  const current = options.find((o) => o.value === value);
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button size="sm" variant="secondary" disabled={disabled} aria-label={`${label}: ${current?.label ?? value}`}>
          {current?.flag ? <Flag name={current.label} /> : <Icon className="text-muted-foreground" />}
          <span className="max-w-44 truncate">{current?.label ?? (value || label)}</span><ChevronsUpDown className="text-muted-foreground size-3.5!" />
        </Button>
      </PopoverTrigger>
      <PopoverContent align="start" className="w-auto max-w-96 min-w-56 p-0">
        <Command className="bg-transparent" defaultValue={current?.label}>
          {options.length > 7 && <CommandInput placeholder={`Search ${label.toLowerCase()}`} />}
          <CommandList className="max-h-80 p-1">
            <CommandEmpty>No matches</CommandEmpty>
            {options.map((o) => (
              <CommandItem key={o.value} value={o.label} keywords={[o.value]} onSelect={() => { onChange(o.value); setOpen(false); }}>
                <Check className={cn("text-brand!", o.value !== value && "invisible")} />{o.flag && <Flag name={o.label} />}{o.label}
                {o.hint && <span className="text-muted-foreground ml-auto pl-6 text-xs tabular-nums">{o.hint}</span>}
              </CommandItem>
            ))}
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  );
}
