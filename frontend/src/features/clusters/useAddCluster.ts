import { useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { useNavigation } from "@/app/navigation";
import type { Cluster } from "@/lib/api";
import { keys } from "@/lib/queries";

export function useAddCluster(onAdded?: () => void) {
  const client = useQueryClient();
  const { go } = useNavigation();
  return useMutation({
    mutationFn: (load: () => Promise<Cluster[]>) => load(),
    onSuccess: async (added) => {
      if (added.length === 0) return; // The user cancelled the file selection.
      await client.invalidateQueries({ queryKey: keys.clusters });
      onAdded?.();
      toast.success(added.length === 1 ? `${added[0].name} added` : `${added.length} clusters added`);
      if (added.length === 1) go({ page: "cluster", clusterId: added[0].id, tab: "overview" });
    },
  });
}
