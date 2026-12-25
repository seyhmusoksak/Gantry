import { CircleHelp, Monitor, ScrollText, SquareTerminal, Unplug } from "lucide-react";
import { lazy, Suspense, useState, type ReactNode } from "react";
import { useNavigation, type NodeTab } from "@/app/navigation";
import { Notice } from "@/components/notice";
import { PageHeader } from "@/components/page-header";
import { Empty, Panel } from "@/components/panel";
import { nodeStatus, Status } from "@/components/status";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { EventsView } from "@/features/events/EventsView";
import { DisksTab } from "@/features/inspect/DisksTab";
import { FilesTab } from "@/features/inspect/FilesTab";
import { NetworkTab } from "@/features/inspect/NetworkTab";
import { ProcessesTab } from "@/features/inspect/ProcessesTab";
import { PacketsTab, type CapturePreset } from "@/features/packets/PacketsTab";
import { ResourcesTab } from "@/features/resources/ResourcesTab";
import { ContainersTab } from "@/features/runtime/ContainersTab";
import { ImagesTab } from "@/features/runtime/ImagesTab";
import { useShell } from "@/features/shell/ShellChooser";
import type { Cluster } from "@/lib/api";
import { nodeName } from "@/lib/format";
import { useOverview } from "@/lib/queries";
import { cn } from "@/lib/utils";
import { MetricsPanel } from "./MetricsPanel";
import { PowerMenu } from "./PowerMenu";
import { ServicesTable } from "./ServicesTable";
import { nodeSections } from "./tabs";

// The editor is large, so it is loaded only when opened.
const ConfigEditor = lazy(() => import("@/features/config/ConfigEditor"));
// These scroll inside themselves instead of with the page.
const fixed: NodeTab[] = ["packets", "resources", "events", "config"];
// What they collected is most useful when the node is gone, so they are not removed from the screen at that
// point.
const keeps: NodeTab[] = ["packets", "events"];

export function NodePage({ cluster, address, tab, resource }: { cluster: Cluster; address: string; tab: NodeTab; resource?: string }) {
  const { go } = useNavigation();
  const { data } = useOverview(cluster.id);
  const shell = useShell();
  const [preset, setPreset] = useState<CapturePreset | null>(null);
  const node = data?.nodes.find((n) => n.address === address);
  const status = node && nodeStatus(node);
  const at = { clusterId: cluster.id, node: address };
  const name = node ? nodeName(node) : address;

  const pages: Record<Exclude<NodeTab, "packets">, () => ReactNode> = {
    status: () => <div className="grid grid-cols-1 gap-7"><MetricsPanel {...at} /><ServicesTable {...at} /></div>,
    containers: () => <ContainersTab {...at} onCapture={(p) => { setPreset(p); go({ page: "node", ...at, tab: "packets" }); }} />,
    images: () => <ImagesTab {...at} />,
    processes: () => <ProcessesTab {...at} />,
    network: () => <NetworkTab {...at} />,
    disks: () => <DisksTab {...at} />,
    files: () => <FilesTab {...at} />,
    resources: () => <ResourcesTab {...at} kind={resource} />,
    events: () => <EventsView clusterId={cluster.id} nodes={node ? [node] : []} />,
    config: () => <Suspense fallback={<Skeleton className="h-96" />}><ConfigEditor {...at} controlPlane={node?.role === "controlplane"} /></Suspense>,
  };

  return (
    <>
      <PageHeader
        title={nodeSections.find((s) => s.id === tab)?.label}
        path={[
          { label: cluster.name, onClick: () => go({ page: "cluster", clusterId: cluster.id, tab: "nodes" }) },
          { label: name, onClick: () => go({ page: "node", clusterId: cluster.id, node: address, tab: "status" }) },
        ]}
        meta={status && status.tone !== "ok" && <Status tone={status.tone}>{status.label}</Status>}
        actions={node?.reachable && (
          <>
            <Button size="sm" variant="secondary" onClick={() => shell.dashboard(cluster.id, name, [address])}><Monitor /> Dashboard</Button>
            <Button size="sm" variant="secondary" onClick={() => shell.askNode(cluster.id, address, name)}><SquareTerminal /> Shell</Button>
            <Button size="sm" variant="secondary" onClick={() => go({ page: "cluster", clusterId: cluster.id, tab: "logs", node: address })}><ScrollText /> Logs</Button>
            <PowerMenu clusterId={cluster.id} node={node} />
          </>
        )}
      />
      {!data && <div className="p-6 pt-3"><Skeleton className="h-64" /></div>}
      {data && !node && <Empty icon={CircleHelp} title="Node not found">The node may have been removed from the cluster, or its address may have changed.</Empty>}
      {node && (
        <>
          {!node.reachable && !keeps.includes(tab) && <div className="p-6 pt-3"><Panel><Empty icon={Unplug} tone="bad" title="The node is not responding">{node.error}</Empty></Panel></div>}
          {!node.reachable && tab === "packets" && <Notice tone="warn" className="mx-6 mt-3">The node is not responding. {node.error}</Notice>}
          {node.unmet.length > 0 && tab === "status" && <Notice tone="warn" className="mx-6 mt-3">{node.unmet.map((u) => <p key={u}>{u}</p>)}</Notice>}
          {tab !== "packets" && (node.reachable || tab === "events") && <div key={tab} className={cn("min-h-0 flex-1 px-6 pt-3 pb-6", !fixed.includes(tab) && "overflow-y-auto")}>{pages[tab]()}</div>}
          {/* Always mounted so that a capture continues while another section is open. */}
          <div className={cn("min-h-0 flex-1 px-6 pt-3 pb-6", tab !== "packets" && "hidden")}><PacketsTab {...at} nodeName={name} active={tab === "packets"} preset={preset} /></div>
        </>
      )}
    </>
  );
}
