import { cn } from "@/lib/utils";

const segments = 24;

/** A segmented fill bar like a panel gauge. It turns yellow above 80% and red above 90%. */
export function Meter({ value, label, className, count = segments }: { value: number | null; label: string; className?: string; count?: number }) {
  const lit = value === null ? 0 : Math.min(count, Math.max(value > 0 ? 1 : 0, Math.round((value / 100) * count)));
  return (
    <span role="meter" aria-label={label} aria-valuemin={0} aria-valuemax={100} aria-valuenow={value ?? undefined} className={cn("flex h-2.5 gap-[2px]", className)}>
      {Array.from({ length: count }, (_, i) => {
        const at = ((i + 1) / count) * 100;
        return <span key={i} className={cn("flex-1 rounded-[1px] transition-colors duration-300", i >= lit ? "bg-foreground/10" : at > 90 ? "bg-bad" : at > 80 ? "bg-warn" : "bg-chart-1")} />;
      })}
    </span>
  );
}
