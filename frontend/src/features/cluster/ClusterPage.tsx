import { Monitor, MoreHorizontal, Trash2, Unplug } from "lucide-react";
import { useState } from "react";
import { useNavigation, type View } from "@/app/navigation";
import { PageHeader } from "@/components/page-header";
import { Empty, Panel } from "@/components/panel";
import { linkStatus, Status } from "@/components/status";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { Skeleton } from "@/components/ui/skeleton";
import { OpenWith } from "@/features/access/OpenWith";
import { BackupsTab } from "@/features/backups/BackupsTab";
import { RemoveCluster } from "@/features/clusters/RemoveCluster";
import { useDisconnect } from "@/features/clusters/useDisconnect";
import { EtcdTab } from "@/features/etcd/EtcdTab";
import { EventsView } from "@/features/events/EventsView";
import { LogsView } from "@/features/logs/LogsView";
import { useShell } from "@/features/shell/ShellChooser";
import { JobStrip } from "@/features/jobs/JobStrip";
import { UpgradesTab } from "@/features/upgrades/UpgradesTab";
import type { Cluster, Overview } from "@/lib/api";
import { useOverview } from "@/lib/queries";
import { cn } from "@/lib/utils";
import { NodeRack } from "./NodeRack";
import { OverviewTab } from "./OverviewTab";
import { sections } from "./sections";

type ClusterView = Extract<View, { page: "cluster" }>;

export function ClusterPage({ cluster, view }: { cluster: Cluster; view: ClusterView }) {
  const { go } = useNavigation();
  const [removing, setRemoving] = useState(false);
  const { data, error } = useOverview(cluster.id);
  const shell = useShell();
  const disconnect = useDisconnect();
  const status = linkStatus({ connected: true, data, error });
  const reachable = data?.nodes.filter((n) => n.reachable).map((n) => n.address) ?? [];

  return (
    <>
      <PageHeader
        title={view.tab === "overview" ? cluster.name : sections.find((s) => s.tab === view.tab)?.label}
        path={view.tab === "overview" ? [] : [{ label: cluster.name, onClick: () => go({ page: "cluster", clusterId: cluster.id, tab: "overview" }) }]}
        meta={view.tab === "overview" && <Status tone={status.tone}>{status.label}</Status>}
        actions={
          <>
            {reachable.length > 0 && <Button size="sm" variant="secondary" onClick={() => shell.dashboard(cluster.id, cluster.name, reachable)}><Monitor /> Dashboard</Button>}
            <OpenWith clusterId={cluster.id} />
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon-sm" aria-label="Cluster actions"><MoreHorizontal /></Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem onSelect={() => void disconnect(cluster)}><Unplug /> Disconnect</DropdownMenuItem>
                <DropdownMenuItem variant="destructive" onSelect={() => setRemoving(true)}><Trash2 /> Remove cluster</DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </>
        }
      />
      {removing && <RemoveCluster cluster={cluster} onClose={() => setRemoving(false)} />}
      <JobStrip clusterId={cluster.id} tab={view.tab} />
      {/* Logs and events scroll inside themselves, the other sections scroll with the page. */}
      <div key={view.tab} className={cn("min-h-0 flex-1 px-6 pt-3 pb-6", view.tab !== "logs" && view.tab !== "events" && "overflow-y-auto")}>
        <Section clusterId={cluster.id} view={view} data={data} error={error} />
      </div>
    </>
  );
}

function Section({ clusterId, view, data, error }: { clusterId: string; view: ClusterView; data?: Overview; error: Error | null }) {
  if (view.tab === "upgrades") return <UpgradesTab clusterId={clusterId} />;
  if (view.tab === "backups") return <BackupsTab clusterId={clusterId} />;
  if (!data && error) return <Panel><Empty icon={Unplug} tone="bad" title="The cluster could not be loaded">{error.message}</Empty></Panel>;
  if (!data) return <div className="grid gap-4"><Skeleton className="h-24" /><Skeleton className="h-64" /></div>;
  if (view.tab === "overview") return <OverviewTab clusterId={clusterId} data={data} />;
  if (view.tab === "etcd") return <EtcdTab clusterId={clusterId} etcd={data.etcd} nodes={data.nodes} />;
  if (view.tab === "nodes") return <NodeRack clusterId={clusterId} nodes={data.nodes} />;
  if (view.tab === "events") return <EventsView clusterId={clusterId} nodes={data.nodes} />;
  return <LogsView key={`${view.node}/${view.service}`} clusterId={clusterId} nodes={data.nodes} initialNode={view.node} initialService={view.service} />;
}
