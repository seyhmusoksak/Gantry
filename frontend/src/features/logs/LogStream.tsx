import { ArrowDown, RotateCw, ScrollText, SearchX } from "lucide-react";
import { memo, useDeferredValue, useLayoutEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { Empty } from "@/components/panel";
import { SearchInput } from "@/components/search-input";
import { Button } from "@/components/ui/button";
import { plural } from "@/lib/format";
import { cn } from "@/lib/utils";
import { useLogStream } from "./useLogStream";

/** The live log of a single source. source: a service name, "kernel", or a container ID that starts with "cri/". */
export function LogStream({ clusterId, node, source, docked, children }: { clusterId: string; node: string; source: string; docked?: boolean; children?: ReactNode }) {
  const [filter, setFilter] = useState("");
  const [attempt, setAttempt] = useState(0);
  const [follow, setFollow] = useState(true);
  const box = useRef<HTMLDivElement>(null);

  const { lines, ended } = useLogStream(clusterId, node, source, attempt);
  const needle = useDeferredValue(filter.trim().toLowerCase());
  const visible = useMemo(() => (needle ? lines.filter((l) => l.text.toLowerCase().includes(needle)) : lines), [lines, needle]);

  useLayoutEffect(() => {
    if (follow && box.current) box.current.scrollTop = box.current.scrollHeight;
  }, [visible, follow]);

  return (
    <div className={cn("flex h-full min-h-0 flex-col", !docked && "gap-3")}>
      <div className={cn("flex items-center gap-2", docked && "px-3 pt-2.5 pb-2")}>
        {children}
        <SearchInput value={filter} onChange={setFilter} label="Search lines" />
        <span className="text-muted-foreground ml-auto shrink-0 text-xs tabular-nums">{needle ? `${visible.length} of ${plural(lines.length, "line")}` : plural(lines.length, "line")}</span>
      </div>
      <div className={cn("relative min-h-0 flex-1 overflow-hidden", !docked && "bg-well rounded-lg shadow-[inset_0_0_0_1px_var(--border)]")}>
        <div
          ref={box}
          onScroll={(e) => { const b = e.currentTarget; setFollow(b.scrollHeight - b.scrollTop - b.clientHeight < 24); }}
          className="selectable h-full overflow-auto px-4 py-3 font-mono text-xs leading-5"
        >
          {visible.map((l) => <Line key={l.id} text={l.text} />)}
          {visible.length === 0 && !ended && <Empty icon={needle ? SearchX : ScrollText} title={needle ? "No matching lines" : "Waiting for log output…"} />}
          {ended && (
            <div className="text-muted-foreground mt-2 flex items-center gap-3 border-t pt-2 font-sans">
              {ended} <Button size="sm" variant="secondary" onClick={() => setAttempt((a) => a + 1)}><RotateCw /> Reconnect</Button>
            </div>
          )}
        </div>
        {!follow && (
          <Button size="sm" variant="secondary" className="absolute right-4 bottom-4 shadow-lg" onClick={() => setFollow(true)}><ArrowDown /> Jump to latest</Button>
        )}
      </div>
    </div>
  );
}

// Memoized so that only new lines are drawn while the stream is running.
const Line = memo(({ text }: { text: string }) => <div className={cn("break-all whitespace-pre-wrap", severity(text))}>{text}</div>);

function severity(line: string) {
  if (/"level":"(error|fatal|panic)"|level=(error|fatal)|\blvl=err|(^|  )E\d{4} |\b(ERROR|FATAL|PANIC)\b/.test(line)) return "text-bad";
  if (/"level":"warn|level=warn|(^|  )W\d{4} |\bWARN(ING)?\b/.test(line)) return "text-warn";
  return "";
}
