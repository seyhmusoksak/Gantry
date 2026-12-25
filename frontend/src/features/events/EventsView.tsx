import { Rss, SearchX } from "lucide-react";
import { memo, useDeferredValue, useMemo, useState } from "react";
import { Notice } from "@/components/notice";
import { Empty } from "@/components/panel";
import { SearchInput } from "@/components/search-input";
import { Segmented } from "@/components/segmented";
import { Lamp, type Tone } from "@/components/status";
import { Switch } from "@/components/ui/switch";
import type { Node, NodeEvent } from "@/lib/api";
import { locale, nodeName } from "@/lib/format";
import { cn } from "@/lib/utils";
import { useNodeEvents } from "./useNodeEvents";

const tones: Record<NodeEvent["level"], Tone> = { info: "idle", good: "ok", warn: "warn", error: "bad" };
type Kind = "all" | "machine" | "service" | "problem";
const kinds: { value: Kind; label: string }[] = [
  { value: "all", label: "All" }, { value: "machine", label: "Machine" }, { value: "service", label: "Services" }, { value: "problem", label: "Issues" },
];
const day = new Intl.DateTimeFormat(locale, { day: "numeric", month: "long", weekday: "long" });
const clock = new Intl.DateTimeFormat(locale, { hour: "2-digit", minute: "2-digit", second: "2-digit" });

/** What happened on the nodes, newest first. With several nodes, all of them appear in one stream. */
export function EventsView({ clusterId, nodes }: { clusterId: string; nodes: Node[] }) {
  const { events, lost, error } = useNodeEvents(clusterId, nodes.map((n) => n.address));
  const [kind, setKind] = useState<Kind>("all");
  const [tasks, setTasks] = useState(false);
  const [filter, setFilter] = useState("");
  const needle = useDeferredValue(filter.trim().toLowerCase());
  const names = useMemo(() => new Map(nodes.map((n) => [n.address, nodeName(n)])), [nodes]);

  const visible = events.filter((e) =>
    (tasks || e.kind !== "task")
    && (kind === "all" || (kind === "problem" ? e.level === "warn" || e.level === "error" : kind === "service" ? e.kind === "service" : e.kind !== "service"))
    && `${e.title} ${e.detail} ${names.get(e.node)}`.toLowerCase().includes(needle));
  const days = [...Map.groupBy(visible, (e) => day.format(new Date(e.at)))];

  return (
    <div className="flex h-full flex-col gap-3">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
        <Segmented value={kind} onChange={setKind} options={kinds} label="Event type" />
        <SearchInput value={filter} onChange={setFilter} label="Search events" className="max-w-56" />
        <label className="text-muted-foreground ml-auto flex items-center gap-2 text-[13px]">Show boot tasks <Switch checked={tasks} onCheckedChange={setTasks} /></label>
      </div>
      {error && <Notice tone="bad">{error}</Notice>}
      {Object.entries(lost).map(([node, reason]) => <Notice key={node} tone="warn"><p>Connection to <span className="font-medium">{names.get(node) ?? node}</span> was lost. Reconnecting. {reason !== "Connection to the node was lost" && <span className="text-muted-foreground">{reason}</span>}</p></Notice>)}
      <div className="bg-card min-h-0 flex-1 overflow-y-auto rounded-lg">
        {visible.length === 0 && <Empty icon={events.length ? SearchX : Rss} title={events.length ? "No matching events" : "Waiting for events…"}>{events.length === 0 && "Events since the last boot and all new events appear here."}</Empty>}
        {days.map(([title, list]) => (
          <section key={title}>
            <h3 className="bg-card text-muted-foreground sticky top-0 z-10 px-4 pt-3.5 pb-1.5 text-[13px]">{title}</h3>
            <ol className="pb-2">{list.map((e) => <Row key={e.node + e.id} event={e} node={nodes.length > 1 ? names.get(e.node) : undefined} />)}</ol>
          </section>
        ))}
      </div>
    </div>
  );
}

const Row = memo(({ event: e, node }: { event: NodeEvent; node?: string }) => (
  <li className={cn("hover:bg-accent/45 grid items-start gap-x-3.5 px-4 py-1.5 text-[13px] [contain-intrinsic-size:auto_32px] [content-visibility:auto]", node ? "grid-cols-[4rem_7px_8.5rem_minmax(0,1fr)]" : "grid-cols-[4rem_7px_minmax(0,1fr)]")}>
    <time dateTime={e.at} className="text-muted-foreground font-mono text-xs leading-5">{clock.format(new Date(e.at))}</time>
    <Lamp tone={tones[e.level]} className="mt-[3px]" />
    {node && <span className="text-muted-foreground truncate">{node}</span>}
    <span className="selectable min-w-0 break-words"><span className={cn(e.level !== "info" && "font-medium", e.level === "error" && "text-bad", e.level === "warn" && "text-warn")}>{e.title}</span>{e.detail && <span className="text-muted-foreground ml-2 whitespace-pre-line">{e.detail}</span>}</span>
  </li>
));
