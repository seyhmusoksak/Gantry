import { ArrowDown, SearchX } from "lucide-react";
import { useState } from "react";
import { Empty, Panel } from "@/components/panel";
import { SearchInput } from "@/components/search-input";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Process } from "@/lib/api";
import { bytes, share } from "@/lib/format";
import { useProcesses } from "@/lib/queries";
import { cn } from "@/lib/utils";

type Sort = "cpu" | "memory" | "threads" | "pid";
const columns: { key: Sort; label: string }[] = [{ key: "cpu", label: "CPU" }, { key: "memory", label: "Memory" }, { key: "threads", label: "Threads" }];
// There is no rate at the first sample; until then the total CPU time decides the order.
const order: Record<Sort, (a: Process, b: Process) => number> = {
  cpu: (a, b) => (b.cpu ?? 0) - (a.cpu ?? 0) || b.cpuSeconds - a.cpuSeconds,
  memory: (a, b) => b.memory - a.memory,
  threads: (a, b) => b.threads - a.threads,
  pid: (a, b) => a.pid - b.pid,
};

export function ProcessesTab({ clusterId, node }: { clusterId: string; node: string }) {
  const { data, error } = useProcesses(clusterId, node);
  const [filter, setFilter] = useState("");
  const [sort, setSort] = useState<Sort>("cpu");
  const needle = filter.trim().toLowerCase();
  const visible = (data ?? []).filter((p) => `${p.pid} ${p.command} ${p.args}`.toLowerCase().includes(needle)).sort(order[sort]);

  const Head = ({ id, label, className }: { id: Sort; label: string; className?: string }) => (
    <TableHead className={className} aria-sort={sort === id ? (id === "pid" ? "ascending" : "descending") : "none"}>
      <button type="button" className={cn("inline-flex items-center gap-1", sort === id ? "text-foreground" : "text-muted-foreground hover:text-foreground")} onClick={() => setSort(id)}>
        {label} {sort === id && <ArrowDown aria-hidden className={cn("size-3", id === "pid" && "rotate-180")} />}
      </button>
    </TableHead>
  );
  return (
    <Panel flush title="Running processes" note={data?.length} action={<SearchInput value={filter} onChange={setFilter} label="Search processes" className="max-w-60" />}>
      {error && !data && <Empty title="Processes are unavailable">{error.message}</Empty>}
      {!data && !error && <Skeleton className="h-40" />}
      {data && visible.length === 0 && <Empty icon={SearchX} title="No matching processes" />}
      {visible.length > 0 && (
        <Table className="table-fixed">
          <TableHeader><TableRow>
            <Head id="pid" label="PID" className="w-20 pl-4" /><TableHead>Command</TableHead>
            {columns.map((c) => <Head key={c.key} id={c.key} label={c.label} className="w-24 text-right last:pr-4" />)}
          </TableRow></TableHeader>
          <TableBody>
            {visible.map((p) => (
              <TableRow key={p.pid}>
                <TableCell className="text-muted-foreground selectable pl-4 font-mono text-xs">{p.pid}</TableCell>
                <TableCell className="py-1.5"><span className="block truncate font-medium">{p.command}</span><span className="text-muted-foreground selectable block truncate font-mono text-xs" title={p.args}>{p.args}</span></TableCell>
                <TableCell className="text-right tabular-nums">{share(p.cpu)}</TableCell>
                <TableCell className="text-right tabular-nums">{bytes(p.memory)}</TableCell>
                <TableCell className="pr-4 text-right tabular-nums">{p.threads}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </Panel>
  );
}
