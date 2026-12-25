import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

/** A machine nameplate: what it is on the left, its value on the right. */
export function Tag({ label, children, className }: { label: ReactNode; children: ReactNode; className?: string }) {
  if (!children) return null;
  return (
    <span className={cn("inline-flex h-5.5 max-w-full items-stretch overflow-hidden rounded-[4px] text-xs whitespace-nowrap", className)}>
      <span className="bg-secondary text-muted-foreground flex items-center gap-1 px-1.5 [&_svg]:size-3.5">{label}</span>
      <span className="bg-card selectable flex min-w-0 items-center truncate px-1.5 font-medium tabular-nums shadow-[inset_0_0_0_1px_var(--secondary)]">{children}</span>
    </span>
  );
}

/** A short qualifier next to a name, for example the etcd leader. */
export function Mark({ children }: { children: ReactNode }) {
  return <span className="border-foreground/25 text-muted-foreground inline-flex h-4.5 shrink-0 items-center rounded-[4px] border px-1.5 text-[11px] font-medium">{children}</span>;
}

// The same name has the same color everywhere, and never one of the status colors (green, yellow, red).
const hues = [230, 300, 200, 340, 265, 60];
function hue(name: string) {
  let h = 0;
  for (const c of name) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return hues[h % hues.length];
}

/** A small flag that identifies a namespace by its color. */
export function Flag({ name, className }: { name: string; className?: string }) {
  return <span aria-hidden className={cn("inline-block h-2.5 w-2 shrink-0 [clip-path:polygon(0_0,100%_0,100%_100%,50%_70%,0_100%)]", className)} style={{ background: `oklch(0.7 0.11 ${hue(name)})` }} />;
}
