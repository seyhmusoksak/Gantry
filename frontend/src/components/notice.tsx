import type { ReactNode } from "react";
import { cn } from "@/lib/utils";
import { Lamp } from "./status";

const tones = { warn: "bg-warn/12", bad: "bg-bad/12", info: "bg-muted" };

export function Notice({ tone, children, className }: { tone: keyof typeof tones; children: ReactNode; className?: string }) {
  return (
    <div role={tone === "bad" ? "alert" : undefined} className={cn("selectable flex gap-3 rounded-lg p-3 text-[13px] text-pretty", tones[tone], className)}>
      <Lamp tone={tone} className="mt-0.5" /><div className="grid min-w-0 gap-1.5 break-words">{children}</div>
    </div>
  );
}
