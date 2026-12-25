import { ChevronRight } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { JobStage } from "@/lib/api";
import { elapsed } from "@/lib/format";
import { cn } from "@/lib/utils";
import { StateIcon } from "./StateIcon";

/** The stages of a step. The log of the running or failed stage is open by default. */
export function StageList({ stages, now }: { stages: JobStage[]; now: number }) {
  const [toggled, setToggled] = useState<Record<string, boolean>>({});
  return (
    <ol className="bg-well grid gap-px overflow-hidden rounded-lg">
      {stages.map((s) => {
        const hasLog = s.log.length > 0;
        const open = hasLog && (toggled[s.title] ?? (s.state === "running" || s.state === "failed"));
        return (
          <li key={s.title}>
            <button
              disabled={!hasLog}
              aria-expanded={hasLog ? open : undefined}
              onClick={() => setToggled((t) => ({ ...t, [s.title]: !open }))}
              className={cn("bg-background/60 flex h-9 w-full items-center gap-2.5 px-3 text-left text-[13px] transition-colors", hasLog && "hover:bg-accent/60", s.state === "pending" && "text-muted-foreground")}
            >
              <StateIcon state={s.state} />
              <span className={cn("truncate", s.state === "running" && "font-medium")}>{s.title}</span>
              {s.startedAt && <span className="text-muted-foreground ml-auto text-xs whitespace-nowrap tabular-nums">{elapsed(s.startedAt, s.finishedAt, now)}</span>}
              {hasLog && <ChevronRight aria-hidden className={cn("text-muted-foreground size-4 shrink-0 transition-transform", open && "rotate-90")} />}
            </button>
            {open && <StageLog lines={s.log} />}
          </li>
        );
      })}
    </ol>
  );
}

function StageLog({ lines }: { lines: string[] }) {
  const box = useRef<HTMLPreElement>(null);
  const atEnd = useRef(true);
  useEffect(() => {
    if (box.current && atEnd.current) box.current.scrollTop = box.current.scrollHeight;
  }, [lines]);
  return (
    <pre
      ref={box}
      onScroll={({ currentTarget: e }) => { atEnd.current = e.scrollHeight - e.scrollTop - e.clientHeight < 24; }}
      className="selectable text-muted-foreground max-h-64 overflow-auto px-3 py-2.5 font-mono text-xs leading-relaxed break-words whitespace-pre-wrap"
    >
      {lines.join("\n")}
    </pre>
  );
}
