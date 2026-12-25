import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CalendarOff, CalendarPlus, ChevronDown, History, Power, RotateCw } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { ConfirmDialog } from "@/components/confirm-dialog";
import { Notice } from "@/components/notice";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { api, type Node, type PowerAction } from "@/lib/api";
import { nodeName } from "@/lib/format";
import { refreshCluster } from "@/lib/queries";

export function PowerMenu({ clusterId, node }: { clusterId: string; node: Node }) {
  const [action, setAction] = useState<PowerAction | null>(null);
  const client = useQueryClient();
  const schedule = useMutation({
    mutationFn: () => api.setSchedulable(clusterId, node.address, node.unschedulable),
    onSuccess: () => {
      toast.success(`${nodeName(node)} ${node.unschedulable ? "uncordoned" : "cordoned"}`);
      void refreshCluster(client, clusterId);
    },
    onError: (e) => toast.error("The scheduling state could not be changed", { description: e.message }),
  });
  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild><Button size="sm" variant="secondary"><Power /> Actions <ChevronDown /></Button></DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          {node.kubeReady !== null && (
            <DropdownMenuItem onSelect={() => schedule.mutate()}>
              {node.unschedulable ? <CalendarPlus /> : <CalendarOff />} {node.unschedulable ? "Uncordon" : "Cordon"}
            </DropdownMenuItem>
          )}
          <DropdownMenuItem onSelect={() => setAction("rollback")}><History /> Roll back Talos</DropdownMenuItem>
          <DropdownMenuItem onSelect={() => setAction("reboot")}><RotateCw /> Reboot</DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem variant="destructive" onSelect={() => setAction("shutdown")}><Power /> Shut down</DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      {action && <Confirm clusterId={clusterId} node={node} action={action} onClose={() => setAction(null)} />}
    </>
  );
}

const texts: Record<PowerAction, { question: string; button: string; done: string; description: string }> = {
  reboot: { question: "Reboot", button: "Reboot", done: "is rebooting", description: "Pods on this node are unavailable until it is back online." },
  shutdown: { question: "Shut down", button: "Shut down", done: "is shutting down", description: "The node cannot be powered on remotely from this application. Use the hypervisor to start it again." },
  rollback: { question: "Roll back Talos on", button: "Roll back", done: "is rebooting into the previous version", description: "The node reboots into the installation that preceded the last upgrade. Pods on this node are unavailable during the reboot. If it does not return within several minutes, restart the machine from the hypervisor." },
};

function Confirm({ clusterId, node, action, onClose }: { clusterId: string; node: Node; action: PowerAction; onClose: () => void }) {
  const [accepted, setAccepted] = useState(false);
  const client = useQueryClient();
  const text = texts[action];
  const risk = useQuery({ queryKey: ["risk", clusterId, node.address], queryFn: () => api.powerRisk(clusterId, node.address), gcTime: 0, staleTime: 0 });
  const run = useMutation({
    mutationFn: () => api.power(clusterId, node.address, action, accepted),
    onSuccess: () => {
      toast.success(`${nodeName(node)} ${text.done}`);
      void refreshCluster(client, clusterId);
      onClose();
    },
  });
  const blocked = !risk.isSuccess || (risk.data !== "" && !accepted);

  return (
    <ConfirmDialog title={`${text.question} ${nodeName(node)}?`} description={text.description} button={text.button} destructive={action === "shutdown"}
      disabled={blocked || run.isPending} error={risk.error ?? run.error} onConfirm={() => run.mutate()} onClose={onClose}>
      {risk.isPending && <p className="text-muted-foreground text-[13px]">Assessing impact…</p>}
      {risk.data && (
        <Notice tone="warn">
          <p>{risk.data}.</p>
          <label className="flex items-center gap-2 font-medium"><Checkbox checked={accepted} onCheckedChange={(v) => setAccepted(v === true)} /> I accept the service interruption</label>
        </Notice>
      )}
    </ConfirmDialog>
  );
}
