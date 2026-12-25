import { ChevronRight, ScrollText } from "lucide-react";
import { useNavigation } from "@/app/navigation";
import { ActionContext, type Action } from "@/components/actions";
import { Meter } from "@/components/meter";
import { Lamp, nodeStatus, roleLabel } from "@/components/status";
import { Tag } from "@/components/tag";
import { nodeSections } from "@/features/node/tabs";
import type { Node } from "@/lib/api";
import { duration, nodeName, percent } from "@/lib/format";
import { useLiveMetrics } from "@/lib/queries";
import { cn } from "@/lib/utils";

/** Nodes look like servers in a rack: strips set into a recessed case, with their own lamps and gauges. */
export function NodeRack({ clusterId, nodes }: { clusterId: string; nodes: Node[] }) {
  return (
    <ul className="bg-well grid gap-1.5 rounded-xl p-1.5 shadow-[inset_0_0_0_1px_var(--border),inset_0_2px_6px_rgb(0_0_0/0.12)]">
      {nodes.map((n) => <Unit key={n.address} clusterId={clusterId} node={n} />)}
    </ul>
  );
}

const quick = nodeSections.filter((s) => ["containers", "images", "network", "files", "resources"].includes(s.id));

function Unit({ clusterId, node: n }: { clusterId: string; node: Node }) {
  const { go } = useNavigation();
  const { data: m } = useLiveMetrics(clusterId, n.address, n.reachable);
  const status = nodeStatus(n);
  const disk = m?.disks.reduce((max, d) => Math.max(max, percent(d.used, d.total)), 0);
  const actions: Action[] = [
    ...quick.map((s) => ({ icon: s.icon, label: s.label, onSelect: () => go({ page: "node", clusterId, node: n.address, tab: s.id }) })),
    { icon: ScrollText, label: "View logs", onSelect: () => go({ page: "cluster", clusterId, tab: "logs", node: n.address }) },
  ];
  return (
    <ActionContext label={nodeName(n)} actions={actions}>
      <li className="bg-card hover:bg-accent has-focus-visible:ring-ring/60 relative flex min-h-16 items-center rounded-[7px] shadow-[inset_0_1px_0_rgb(255_255_255/0.05)] transition-colors has-focus-visible:ring-2">
        <Ear />
        <button onClick={() => go({ page: "node", clusterId, node: n.address })} className="grid min-w-0 flex-1 grid-cols-[minmax(10rem,1.1fr)_minmax(0,2fr)] items-center gap-6 py-3 text-left outline-none after:absolute after:inset-0 xl:grid-cols-[minmax(9rem,1fr)_15.5rem_minmax(0,1.9fr)]">
          <span className="flex min-w-0 items-center gap-3.5">
            <Lamp tone={status.tone} className="h-7 w-3.5" />
            <span className="min-w-0">
              <span className="plate block truncate text-[14px]">{nodeName(n)}</span>
              <span className="text-muted-foreground block truncate text-xs"><span className="font-mono">{n.address}</span>{status.tone !== "ok" && <span className={cn("ml-2 font-medium", status.tone === "bad" ? "text-bad" : "text-warn")}>{status.label}</span>}</span>
            </span>
          </span>
          <span className="hidden gap-1.5 xl:flex"><Tag label="Role">{roleLabel(n.role)}</Tag><Tag label="Talos">{n.talosVersion}</Tag></span>
          {n.reachable ? (
            <span className="grid grid-cols-3 gap-5">
              <Gauge label="CPU" value={m?.ratesReady ? m.cpuPercent : null} />
              <Gauge label="Memory" value={m ? percent(m.memUsed, m.memTotal) : null} />
              <Gauge label="Disk" value={disk ?? null} />
            </span>
          ) : <span className="text-muted-foreground truncate text-[13px]" title={n.error}>{n.error}</span>}
        </button>
        <span className="text-muted-foreground w-24 shrink-0 pr-1 text-right text-xs tabular-nums">{m && duration(m.uptimeSeconds)}</span>
        <ChevronRight aria-hidden className="text-muted-foreground size-4 shrink-0" />
        <Ear />
      </li>
    </ActionContext>
  );
}

function Gauge({ label, value }: { label: string; value: number | null }) {
  return (
    <span className="min-w-0">
      <span className="mb-1.5 flex justify-between text-xs"><span className="text-muted-foreground">{label}</span><span className="tabular-nums">{value === null ? "–" : `${value.toFixed(0)}%`}</span></span>
      <Meter label={label} value={value} count={16} />
    </span>
  );
}

/** The ear that screws the strip to the rack. */
function Ear() {
  return <span aria-hidden className="flex w-6 shrink-0 flex-col items-center gap-6 self-stretch justify-center">{[0, 1].map((i) => <span key={i} className="bg-well h-1.5 w-2 rounded-full shadow-[inset_0_1px_1px_rgb(0_0_0/0.4)]" />)}</span>;
}
