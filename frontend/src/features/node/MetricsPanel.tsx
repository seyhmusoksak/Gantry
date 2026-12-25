import { ChartNoAxesColumn } from "lucide-react";
import { Area, AreaChart, CartesianGrid, Tooltip, XAxis, YAxis } from "recharts";
import { Meter } from "@/components/meter";
import { Empty, Panel } from "@/components/panel";
import { ChartFrame, ChartTip } from "@/components/ui/chart";
import type { Metrics } from "@/lib/api";
import { bytes, duration, locale, percent } from "@/lib/format";
import { useMetrics } from "./useMetrics";

const time = (iso: string) => new Date(iso).toLocaleTimeString(locale, { minute: "2-digit", second: "2-digit" });

export function MetricsPanel({ clusterId, node }: { clusterId: string; node: string }) {
  const { latest, history, error } = useMetrics(clusterId, node);
  if (error && !latest) return <Panel><Empty icon={ChartNoAxesColumn} tone="bad" title="Metrics are unavailable">{error.message}</Empty></Panel>;

  const points = history.map((m) => ({
    at: time(m.at), cpu: m.cpuPercent, mem: percent(m.memUsed, m.memTotal), rx: m.rxPerSec, tx: m.txPerSec,
  }));
  return (
    <div className="grid grid-cols-1 gap-x-4 gap-y-7 md:grid-cols-3">
      <Panel title="CPU" action={<Now m={latest} text={(m) => (m.ratesReady ? `${m.cpuPercent.toFixed(0)}%` : "…")} />}>
        <Chart points={points} series={[{ key: "cpu", label: "CPU", color: "var(--chart-1)" }]} percent format={(v) => `${v.toFixed(1)}%`} />
        <Foot m={latest} text={(m) => `${m.cores} cores, load ${m.load1.toFixed(2)}, up ${duration(m.uptimeSeconds)}`} />
      </Panel>
      <Panel title="Memory" action={<Now m={latest} text={(m) => `${percent(m.memUsed, m.memTotal).toFixed(0)}%`} />}>
        <Chart points={points} series={[{ key: "mem", label: "Memory", color: "var(--chart-1)" }]} percent format={(v) => `${v.toFixed(1)}%`} />
        <Foot m={latest} text={(m) => `${bytes(m.memUsed)} of ${bytes(m.memTotal)}`} />
      </Panel>
      <Panel title="Network" action={<Now m={latest} text={(m) => (m.ratesReady ? `${bytes(m.rxPerSec + m.txPerSec)}/s` : "…")} />}>
        <Chart points={points} series={[{ key: "rx", label: "Received", color: "var(--chart-1)" }, { key: "tx", label: "Sent", color: "var(--chart-2)" }]} format={(v) => `${bytes(v)}/s`} />
        <div className="text-muted-foreground mt-3 flex gap-4 text-xs">
          <Legend color="bg-chart-1">Received</Legend><Legend color="bg-chart-2">Sent</Legend>
        </div>
      </Panel>
      {latest && latest.disks.length > 0 && (
        <Panel title="Storage" className="md:col-span-3">
          <ul className="grid grid-cols-[repeat(auto-fit,minmax(280px,1fr))] gap-x-8 gap-y-3">
            {latest.disks.map((d) => {
              const p = percent(d.used, d.total);
              return (
                <li key={d.mount} className="text-[13px]">
                  <div className="flex justify-between gap-4"><span className="truncate font-mono text-xs">{d.mount}</span><span className="text-muted-foreground shrink-0 text-xs tabular-nums">{bytes(d.used)} / {bytes(d.total)}</span></div>
                  <Meter className="mt-1.5" label={d.mount} value={p} count={48} />
                </li>
              );
            })}
          </ul>
        </Panel>
      )}
    </div>
  );
}

function Now({ m, text }: { m?: Metrics; text: (m: Metrics) => string }) {
  return <span className="plate text-xl tabular-nums">{m ? text(m) : "…"}</span>;
}

function Foot({ m, text }: { m?: Metrics; text: (m: Metrics) => string }) {
  return <p className="text-muted-foreground mt-3 text-xs tabular-nums">{m ? text(m) : "…"}</p>;
}

function Legend({ color, children }: { color: string; children: React.ReactNode }) {
  return <span className="flex items-center gap-1.5"><span className={`${color} h-0.5 w-3 rounded-full`} />{children}</span>;
}

interface Series { key: "cpu" | "mem" | "rx" | "tx"; label: string; color: string }

function Chart({ points, series, percent, format }: {
  points: Record<string, string | number>[]; series: Series[]; percent?: boolean; format: (v: number) => string;
}) {
  if (points.length < 2) return <div className="text-muted-foreground grid h-32 place-items-center text-xs">Collecting data…</div>;
  return (
    <ChartFrame className="h-32">
      <AreaChart data={points} margin={{ top: 4, right: 0, bottom: 0, left: 0 }}>
        <CartesianGrid vertical={false} />
        <XAxis dataKey="at" hide />
        <YAxis hide domain={percent ? [0, 100] : [0, "auto"]} />
        <Tooltip content={<ChartTip text={(key, value) => `${series.find((s) => s.key === key)?.label}: ${format(value)}`} />} />
        {series.map((s) => (
          <Area key={s.key} dataKey={s.key} type="linear" stroke={s.color} strokeWidth={1.75} fill={s.color} fillOpacity={0.1} isAnimationActive={false} />
        ))}
      </AreaChart>
    </ChartFrame>
  );
}
