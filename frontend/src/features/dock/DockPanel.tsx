import { ChevronDown, ChevronUp, Container as ContainerIcon, Maximize2, Minimize2, Monitor, ScrollText, SquareTerminal, X } from "lucide-react";
import { useEffect, useRef, useState, type PointerEvent } from "react";
import { Picker } from "@/components/picker";
import { Button } from "@/components/ui/button";
import { LogStream } from "@/features/logs/LogStream";
import { cn } from "@/lib/utils";
import { useDock, type DockTab } from "./useDock";
import { Terminal } from "./Terminal";

const minHeight = 160;
const barHeight = 38;

export function Dock() {
  const { tabs, active, collapsed, full, select, close, setCollapsed, setFull } = useDock();
  const [height, setHeight] = useState(320);
  const strip = useRef<HTMLDivElement>(null);
  useEffect(() => { strip.current?.querySelector('[aria-selected="true"]')?.scrollIntoView({ inline: "nearest", block: "nearest" }); }, [active]);
  if (tabs.length === 0) return null;

  const drag = (e: PointerEvent<HTMLDivElement>) => {
    e.currentTarget.setPointerCapture(e.pointerId);
    const from = e.clientY;
    const start = height;
    const target = e.currentTarget;
    const move = (m: globalThis.PointerEvent) => setHeight(Math.min(window.innerHeight - 120, Math.max(minHeight, start + from - m.clientY)));
    const end = () => { target.removeEventListener("pointermove", move); target.removeEventListener("pointerup", end); };
    target.addEventListener("pointermove", move);
    target.addEventListener("pointerup", end);
  };

  return (
    <section aria-label="Terminals and logs" className={cn("bg-frame relative flex shrink-0 flex-col", full && !collapsed && "absolute inset-0 z-30")} style={full && !collapsed ? undefined : { height: collapsed ? barHeight : height }}>
      {!collapsed && !full && <div role="separator" aria-orientation="horizontal" aria-label="Resize panel" onPointerDown={drag} className="hover:bg-brand/60 absolute inset-x-0 -top-1 z-10 h-2 cursor-row-resize transition-colors" />}
      <div className={cn("flex shrink-0 items-center gap-1 pr-2", full && !collapsed ? "drag h-13 pl-[max(0.75rem,var(--lead))]" : "h-9.5 pl-3")}>
        <div ref={strip} role="tablist" aria-label="Open terminals and logs" className="flex min-w-0 flex-1 items-center gap-1 overflow-x-auto [scrollbar-width:none]">
          {tabs.map((t) => {
            const on = t.id === active && !collapsed;
            const Icon = t.kind === "logs" ? ScrollText : t.request.dashboard ? Monitor : SquareTerminal;
            return (
              <div key={t.id} className={cn("group flex h-7 max-w-64 shrink-0 items-center rounded-[6px]", on ? "bg-card" : "text-muted-foreground hover:bg-accent/60")}>
                <button role="tab" aria-selected={on} title={`${t.title}, ${t.detail}`} onClick={() => select(t.id)} className="flex h-full min-w-0 items-center gap-2 pl-2.5 text-[13px]">
                  <Icon className={cn("size-3.5 shrink-0", on && "text-brand")} /><span className="truncate">{t.title}</span>
                </button>
                <button aria-label={`Close ${t.title}`} onClick={() => close(t.id)} className="text-muted-foreground hover:text-foreground grid size-7 shrink-0 place-items-center"><X className="size-3.5" /></button>
              </div>
            );
          })}
        </div>
        {!collapsed && <Button variant="ghost" size="icon-xs" aria-label={full ? "Restore panel" : "Maximize panel"} onClick={() => setFull(!full)}>{full ? <Minimize2 /> : <Maximize2 />}</Button>}
        <Button variant="ghost" size="icon-xs" aria-label={collapsed ? "Show panel" : "Hide panel"} onClick={() => setCollapsed(!collapsed)}>{collapsed ? <ChevronUp /> : <ChevronDown />}</Button>
      </div>
      {/* Hidden tabs stay mounted; the shell and the log continue in the background. */}
      <div className="bg-well relative min-h-0 flex-1">
        {tabs.map((t) => (
          <div key={t.id} role="tabpanel" className={cn("absolute inset-0", (t.id !== active || collapsed) && "invisible")}>
            {t.kind === "terminal" ? <Terminal request={t.request} visible={t.id === active && !collapsed} onClose={() => close(t.id)} /> : <DockLog tab={t} />}
          </div>
        ))}
      </div>
    </section>
  );
}

function DockLog({ tab }: { tab: Extract<DockTab, { kind: "logs" }> }) {
  const [source, setSource] = useState(tab.source);
  return (
    <LogStream clusterId={tab.clusterId} node={tab.node} source={source} docked>
      {tab.options && <Picker icon={ContainerIcon} label="Container" value={source} options={tab.options} onChange={setSource} />}
    </LogStream>
  );
}
