import { HardDrive } from "lucide-react";
import { Empty, Panel } from "@/components/panel";
import { Tag } from "@/components/tag";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { BlockDevice } from "@/lib/api";
import { bytes } from "@/lib/format";
import { useDisks } from "@/lib/queries";

export function DisksTab({ clusterId, node }: { clusterId: string; node: string }) {
  const { data, error } = useDisks(clusterId, node);
  if (error && !data) return <Panel><Empty title="Disks are unavailable">{error.message}</Empty></Panel>;
  if (!data) return <Skeleton className="h-64" />;
  if (data.length === 0) return <Panel><Empty icon={HardDrive} title="No disks found" /></Panel>;
  return <div className="grid grid-cols-1 gap-7">{data.map((d) => <Disk key={d.path} disk={d} />)}</div>;
}

// Partitions alternate between two tones; the color has no meaning.
const shades = ["bg-chart-1/75", "bg-chart-1/40"];

function Disk({ disk: d }: { disk: BlockDevice }) {
  const rows = d.partitions.length ? d.partitions : d.filesystem ? [{ path: d.path, size: d.size, label: "", filesystem: d.filesystem, mounts: d.mounts }] : [];
  const free = d.size - rows.reduce((n, p) => n + p.size, 0);
  return (
    <Panel title={<span className="selectable">{d.path}</span>} note={bytes(d.size)} flush
      action={<span className="flex flex-wrap justify-end gap-1.5"><Tag label="Role">{d.system && "System disk"}</Tag><Tag label="Model">{d.model}</Tag><Tag label="Transport">{d.transport.toUpperCase()}</Tag><Tag label="Type">{d.rotational ? "HDD" : ""}</Tag><Tag label="Serial">{d.serial}</Tag><Tag label="Access">{d.readOnly && "Read-only"}</Tag></span>}>
      <div className="px-4 pt-4 pb-1">
        <div aria-hidden className="bg-well flex h-7 gap-[2px] overflow-hidden rounded-[5px] shadow-[inset_0_0_0_1px_var(--border)]">
          {rows.map((p, i) => <span key={p.path} title={`${p.label || p.path}, ${bytes(p.size)}`} className={`${shades[i % 2]} min-w-1`} style={{ flexGrow: p.size, flexBasis: 0 }} />)}
          {free > 0 && <span title={`Unallocated, ${bytes(free)}`} style={{ flexGrow: free, flexBasis: 0 }} />}
        </div>
      </div>
      {rows.length === 0 ? <p className="text-muted-foreground px-4 pt-2 pb-4 text-[13px]">This disk has no partitions or file systems.</p> : (
        <Table>
          <TableHeader><TableRow><TableHead className="pl-4">Partition</TableHead><TableHead className="text-right">Size</TableHead><TableHead className="pl-6">File system</TableHead><TableHead className="pr-4">Mount point</TableHead></TableRow></TableHeader>
          <TableBody>
            {rows.map((p, i) => (
              <TableRow key={p.path}>
                <TableCell className="pl-4"><span className="flex items-center gap-2.5"><span aria-hidden className={`${shades[i % 2]} h-3.5 w-1.5 rounded-[2px]`} /><span className="font-medium">{p.label || "Unlabeled"}</span><span className="text-muted-foreground selectable font-mono text-xs">{p.path}</span></span></TableCell>
                <TableCell className="text-right tabular-nums">{bytes(p.size)}</TableCell>
                <TableCell className="pl-6">{p.filesystem || <span className="text-muted-foreground">None</span>}</TableCell>
                <TableCell className="selectable pr-4 font-mono text-xs">{p.mounts.map((m) => <span key={m} className="block">{m}</span>)}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </Panel>
  );
}
