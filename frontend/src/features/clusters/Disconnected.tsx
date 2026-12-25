import { Plug, Trash2, Unplug } from "lucide-react";
import { useState } from "react";
import { useConnections } from "@/app/connections";
import { PageHeader } from "@/components/page-header";
import { Empty } from "@/components/panel";
import { Status } from "@/components/status";
import { Button } from "@/components/ui/button";
import type { Cluster } from "@/lib/api";
import { RemoveCluster } from "./RemoveCluster";

/** Page of a cluster that is not connected; nothing is sent to the cluster until the button is pressed. */
export function Disconnected({ cluster }: { cluster: Cluster }) {
  const { connect } = useConnections();
  const [removing, setRemoving] = useState(false);
  return (
    <>
      <PageHeader title={cluster.name} meta={<Status tone="idle">Not connected</Status>}
        actions={<Button variant="ghost" size="icon-sm" aria-label="Remove cluster" onClick={() => setRemoving(true)}><Trash2 /></Button>} />
      {removing && <RemoveCluster cluster={cluster} onClose={() => setRemoving(false)} />}
      <div className="flex min-h-0 flex-1 overflow-y-auto pb-13">
        <Empty icon={Unplug} title={`Not connected to ${cluster.name}`}>
          <p className="font-mono text-xs">{cluster.endpoints.join(", ")}</p>
          <Button className="mt-5" autoFocus onClick={() => connect(cluster.id)}><Plug /> Connect</Button>
        </Empty>
      </div>
    </>
  );
}
