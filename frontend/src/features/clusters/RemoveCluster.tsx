import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";
import { useConnections } from "@/app/connections";
import { useNavigation } from "@/app/navigation";
import { ConfirmDialog } from "@/components/confirm-dialog";
import { Checkbox } from "@/components/ui/checkbox";
import { api, type Cluster } from "@/lib/api";
import { keys } from "@/lib/queries";

export function RemoveCluster({ cluster, onClose }: { cluster: Cluster; onClose: () => void }) {
  const [deleteFile, setDeleteFile] = useState(true);
  const client = useQueryClient();
  const { go } = useNavigation();
  const { drop } = useConnections();
  const remove = useMutation({
    mutationFn: () => api.removeCluster(cluster.id, deleteFile),
    onSuccess: async () => {
      go({ page: "home" });
      drop(cluster.id);
      await client.invalidateQueries({ queryKey: keys.clusters });
      toast.success(`${cluster.name} removed`);
    },
  });
  return (
    <ConfirmDialog title={`Remove ${cluster.name}?`} description="The cluster itself is not affected. Only its entry and stored credentials in this application are deleted."
      button="Remove" destructive disabled={remove.isPending} error={remove.error} onConfirm={() => remove.mutate()} onClose={onClose}>
      <label className="flex items-center gap-2 text-[13px]"><Checkbox checked={deleteFile} onCheckedChange={(v) => setDeleteFile(v === true)} /> Also delete the kubeconfig file created for Freelens</label>
    </ConfirmDialog>
  );
}
