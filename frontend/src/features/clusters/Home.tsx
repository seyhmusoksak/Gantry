import { CircleAlert, Plug } from "lucide-react";
import { useConnections } from "@/app/connections";
import { useNavigation } from "@/app/navigation";
import { Logo } from "@/components/logo";
import { PageHeader } from "@/components/page-header";
import { Empty, Panel } from "@/components/panel";
import { Lamp, linkStatus, nodeStatus, Status, type Tone } from "@/components/status";
import { Tag } from "@/components/tag";
import { Button } from "@/components/ui/button";
import type { Cluster } from "@/lib/api";
import { nodeName, versions } from "@/lib/format";
import { useClusters, useOverviews, type ClusterLink } from "@/lib/queries";
import { AddCluster } from "./AddCluster";
import { ClusterSources } from "./ClusterSources";

export function Home() {
  const { data: clusters = [], isPending, error } = useClusters();
  const links = useOverviews(clusters);
  if (!error && !isPending && clusters.length === 0) return <Welcome />;
  return (
    <>
      <PageHeader title="All clusters" actions={<AddCluster />} />
      <div className="min-h-0 flex-1 overflow-y-auto px-6 pt-3 pb-6">
        {error && <Panel><Empty icon={CircleAlert} tone="bad" title="The cluster list could not be loaded">{error.message}</Empty></Panel>}
        <ul className="grid gap-3">{clusters.map((c, i) => <ClusterRow key={c.id} cluster={c} link={links[i]} />)}</ul>
      </div>
    </>
  );
}

function Welcome() {
  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-y-auto">
      <div className="drag h-13 shrink-0" />
      <div className="m-auto w-full max-w-md px-6 pb-20">
        <Logo className="size-20" />
        <h1 className="plate mt-6 text-2xl">Add your first cluster</h1>
        <p className="text-muted-foreground mt-2 mb-7 text-pretty">Credentials are stored on this device in a file that only your user account can read.</p>
        <ClusterSources />
      </div>
    </div>
  );
}

function ClusterRow({ cluster, link }: { cluster: Cluster; link: ClusterLink }) {
  const { go } = useNavigation();
  const { connect } = useConnections();
  const open = () => go({ page: "cluster", clusterId: cluster.id, tab: "overview" });
  const overview = link.data;
  const status = linkStatus(link);
  const [problem, ...more] = overview?.problems ?? [];
  if (!link.connected) {
    return (
      <li className="bg-card flex items-center gap-4 rounded-xl p-4">
        <span className="plate truncate text-base">{cluster.name}</span>
        <Status tone={status.tone} className="text-[13px]">{status.label}</Status>
        <span className="text-muted-foreground ml-auto truncate font-mono text-xs">{cluster.endpoints.join(", ")}</span>
        <Button size="sm" aria-label={`Connect to ${cluster.name}`} onClick={() => { connect(cluster.id); open(); }}><Plug /> Connect</Button>
      </li>
    );
  }
  return (
    <li>
      <button onClick={open} className="bg-card hover:bg-accent focus-visible:ring-ring/60 grid w-full gap-4 rounded-xl p-4 text-left transition-colors outline-none focus-visible:ring-2">
        <span className="flex flex-wrap items-center gap-x-4 gap-y-2">
          <span className="plate truncate text-base">{cluster.name}</span>
          <Status tone={status.tone} className="text-[13px]">{status.label}</Status>
          <span className="ml-auto flex flex-wrap gap-1.5">
            <Tag label="Talos">{overview && versions(overview.nodes.map((n) => n.talosVersion)).join(", ")}</Tag>
            <Tag label="Kubernetes">{overview?.kubernetes.version}</Tag>
          </span>
        </span>
        <span className="bg-well flex flex-wrap gap-1 rounded-lg p-1">
          {overview?.nodes.map((n) => <NodeChip key={n.address} tone={nodeStatus(n).tone}>{nodeName(n)}</NodeChip>) ?? cluster.nodes.map((address) => <NodeChip key={address} tone="idle">{address}</NodeChip>)}
        </span>
        {problem && <span className="text-[13px]">{problem.title}{more.length > 0 && <span className="text-muted-foreground"> and {more.length} more</span>}</span>}
      </button>
    </li>
  );
}

const NodeChip = ({ tone, children }: { tone: Tone; children: string }) => <span className="bg-card flex h-8 items-center gap-2 rounded-[5px] px-2.5 text-[13px]"><Lamp tone={tone} />{children}</span>;
