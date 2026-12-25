import { toast } from "sonner";
import { useConnections } from "@/app/connections";
import { useNavigation } from "@/app/navigation";
import { useDock } from "@/features/dock/useDock";
import { api, type Cluster } from "@/lib/api";

/** The connection is kept while a job is running; open shells and logs close together with it. */
export function useDisconnect() {
  const { drop } = useConnections();
  const { closeCluster } = useDock();
  const { go } = useNavigation();
  return async (cluster: Cluster) => {
    try {
      await api.disconnect(cluster.id);
    } catch (e) {
      toast.error(`${cluster.name} could not be disconnected`, { description: (e as Error).message });
      return;
    }
    closeCluster(cluster.id);
    drop(cluster.id);
    go({ page: "home" });
  };
}
