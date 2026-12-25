import type { ReactElement } from "react";
import { ResponsiveContainer } from "recharts";
import { cn } from "@/lib/utils";

/** Fits the chart into its box and gives its lines the colors of the theme. */
export function ChartFrame({ className, children }: { className?: string; children: ReactElement }) {
  return (
    <div className={cn("text-xs [&_.recharts-cartesian-grid_line[stroke='#ccc']]:stroke-border/50 [&_.recharts-curve.recharts-tooltip-cursor]:stroke-border [&_.recharts-dot[stroke='#fff']]:stroke-transparent [&_.recharts-layer]:outline-hidden [&_.recharts-surface]:outline-hidden", className)}>
      <ResponsiveContainer initialDimension={{ width: 320, height: 200 }}>{children}</ResponsiveContainer>
    </div>
  );
}

/** The values at the point under the cursor; `text` writes the row of each line. recharts provides active and payload. */
export function ChartTip({ active, payload, text }: { active?: boolean; payload?: readonly { dataKey?: unknown; value?: unknown }[]; text: (key: string, value: number) => string }) {
  if (!active || !payload?.length) return null;
  return (
    <div className="bg-background border-border/50 grid min-w-32 gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs shadow-xl">
      {payload.map((p) => <span key={String(p.dataKey)}>{text(String(p.dataKey), Number(p.value))}</span>)}
    </div>
  );
}
