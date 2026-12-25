import { useId } from "react";
import { Input } from "@/components/ui/input";

/** Asks for the name to be typed for actions that cannot be undone, so they are not confirmed by accident. */
export function TypedConfirm({ phrase, value, onChange }: { phrase: string; value: string; onChange: (v: string) => void }) {
  const id = useId();
  return (
    <div className="grid gap-1.5">
      <label htmlFor={id} className="text-[13px]">Type <span className="selectable font-mono text-xs font-semibold">{phrase}</span> to confirm</label>
      <Input id={id} value={value} onChange={(e) => onChange(e.target.value)} autoComplete="off" autoCorrect="off" autoCapitalize="off" spellCheck={false} className="font-mono" />
    </div>
  );
}
