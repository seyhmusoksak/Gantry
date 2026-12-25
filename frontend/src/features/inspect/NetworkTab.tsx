import { SearchX } from "lucide-react";
import { useState } from "react";
import { Empty, Panel } from "@/components/panel";
import { SearchInput } from "@/components/search-input";
import { Segmented } from "@/components/segmented";
import { Lamp } from "@/components/status";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useNetwork } from "@/lib/queries";
import { ProxyPanel } from "./ProxyPanel";

export function NetworkTab({ clusterId, node }: { clusterId: string; node: string }) {
  const { data, error } = useNetwork(clusterId, node);
  const [allLinks, setAllLinks] = useState(false);
  const [mode, setMode] = useState<"listen" | "open">("listen");
  const [filter, setFilter] = useState("");
  if (error && !data) return <Panel><Empty title="Network information is unavailable">{error.message}</Empty></Panel>;
  if (!data) return <Skeleton className="h-64" />;

  // The veth of each pod and interfaces without an address would fill the list; they are shown on request.
  const main = data.links.filter((l) => l.physical || (l.addresses.length > 0 && l.kind !== "veth"));
  const links = allLinks ? data.links : main;
  const hidden = data.links.length - main.length;
  const needle = filter.trim().toLowerCase();
  const connections = data.connections
    .filter((c) => c.listen === (mode === "listen") && `${c.protocol} ${c.local} ${c.remote} ${c.process} ${c.state}`.toLowerCase().includes(needle))
    .sort((a, b) => (mode === "listen" ? port(a.local) - port(b.local) : a.process.localeCompare(b.process)) || a.local.localeCompare(b.local));

  return (
    <div className="grid grid-cols-1 gap-7">
      <Panel title="Interfaces" flush action={hidden > 0 && <Button size="sm" variant="ghost" onClick={() => setAllLinks((v) => !v)}>{allLinks ? "Primary interfaces only" : `Show ${hidden} more`}</Button>}>
        <Table>
          <TableHeader><TableRow><TableHead className="pl-4">Name</TableHead><TableHead>Addresses</TableHead><TableHead>MAC</TableHead><TableHead className="pr-4 text-right">MTU</TableHead></TableRow></TableHeader>
          <TableBody>
            {links.map((l) => (
              <TableRow key={l.name}>
                <TableCell className="pl-4"><span className="flex items-center gap-2"><Lamp tone={l.up ? "ok" : "idle"} /><span className="font-medium">{l.name}</span> <span className="text-muted-foreground text-xs">{l.up ? "" : "down, "}{l.physical ? "physical" : l.kind}</span></span></TableCell>
                <TableCell className="selectable font-mono text-xs">{l.addresses.map((a) => <span key={a} className="block">{a}</span>)}</TableCell>
                <TableCell className="text-muted-foreground selectable font-mono text-xs">{l.mac}</TableCell>
                <TableCell className="pr-4 text-right tabular-nums">{l.mtu}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </Panel>
      <ProxyPanel clusterId={clusterId} node={node} />
      <Panel title="Routes" flush>
        <Table>
          <TableHeader><TableRow><TableHead className="pl-4">Destination</TableHead><TableHead>Gateway</TableHead><TableHead>Interface</TableHead><TableHead className="pr-4 text-right">Metric</TableHead></TableRow></TableHeader>
          <TableBody>
            {data.routes.map((r, i) => (
              <TableRow key={i}>
                <TableCell className="selectable pl-4 font-mono text-xs">{r.destination === "default" ? "Default" : r.destination}</TableCell>
                <TableCell className="selectable font-mono text-xs">{r.gateway || <span className="text-muted-foreground font-sans">Directly connected</span>}</TableCell>
                <TableCell>{r.link}</TableCell>
                <TableCell className="pr-4 text-right tabular-nums">{r.priority}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </Panel>
      <Panel title="Connections" flush action={
        <><SearchInput value={filter} onChange={setFilter} label="Search port, address, process" className="w-56" /><Segmented value={mode} onChange={setMode} options={[{ value: "listen", label: "Listening" }, { value: "open", label: "Established" }]} /></>
      }>
        {connections.length === 0 ? <Empty icon={SearchX} title="No matching connections" /> : (
          <Table>
            <TableHeader><TableRow><TableHead className="pl-4">Process</TableHead><TableHead>Protocol</TableHead><TableHead>Local address</TableHead>{mode === "open" && <><TableHead>Remote address</TableHead><TableHead className="pr-4">State</TableHead></>}</TableRow></TableHeader>
            <TableBody>
              {connections.map((c, i) => (
                <TableRow key={i}>
                  <TableCell className="pl-4 font-medium">{c.process || <span className="text-muted-foreground font-normal">Kernel</span>}</TableCell>
                  <TableCell className="uppercase">{c.protocol}</TableCell>
                  <TableCell className="selectable font-mono text-xs">{c.local}</TableCell>
                  {mode === "open" && <><TableCell className="selectable font-mono text-xs">{c.remote}</TableCell><TableCell className="text-muted-foreground pr-4 text-xs">{c.state}</TableCell></>}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </Panel>
    </div>
  );
}

const port = (address: string) => Number(address.slice(address.lastIndexOf(":") + 1));
