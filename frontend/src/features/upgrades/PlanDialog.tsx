import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2, Rocket } from "lucide-react";
import { useState } from "react";
import { Checks } from "@/components/checks";
import { Notice } from "@/components/notice";
import { RoleIcon, roleLabel } from "@/components/status";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { api, type UpgradeKind, type UpgradePlan } from "@/lib/api";
import { nodeName } from "@/lib/format";
import { addJob } from "@/lib/queries";

const names: Record<UpgradeKind, string> = { talos: "Talos", kubernetes: "Kubernetes" };

export function PlanDialog({ clusterId, kind, onClose }: { clusterId: string; kind: UpgradeKind; onClose: () => void }) {
  const [accepted, setAccepted] = useState(false);
  const client = useQueryClient();
  const plan = useQuery({
    queryKey: ["upgrade-plan", clusterId, kind], queryFn: () => api.upgradePlan(clusterId, kind),
    gcTime: 0, staleTime: Infinity, refetchOnWindowFocus: false, retry: false,
  });
  const start = useMutation({
    mutationFn: (version: string) => api.startUpgrade(clusterId, kind, version, accepted),
    onSuccess: (job) => {
      addJob(client, job);
      onClose();
    },
  });
  const blocked = plan.data?.checks.some((c) => c.level === "blocker");
  const confirm = plan.data?.checks.some((c) => c.level === "confirm");
  const error = plan.error ?? start.error;

  return (
    <Dialog open onOpenChange={(o) => !o && !start.isPending && onClose()}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{names[kind]} upgrade{plan.data ? ` to ${plan.data.target}` : ""}</DialogTitle>
          <DialogDescription>
            {plan.data ? `Current version: ${plan.data.from}. No changes are made until you start the upgrade.` : "Verifying that the cluster is ready for the upgrade."}
          </DialogDescription>
        </DialogHeader>
        {plan.isPending && <p className="text-muted-foreground flex items-center gap-2 py-6 text-[13px]"><Loader2 className="size-4 animate-spin" /> Running preflight checks…</p>}
        {plan.data && <Checks checks={plan.data.checks} />}
        {plan.data && <Order plan={plan.data} kind={kind} />}
        {confirm && !blocked && (
          <label className="bg-warn/12 flex items-center gap-2.5 rounded-lg p-3 text-[13px] font-medium">
            <Checkbox checked={accepted} onCheckedChange={(v) => setAccepted(v === true)} /> I accept the service interruption
          </label>
        )}
        {error && <Notice tone="bad">{error.message}</Notice>}
        <DialogFooter>
          <Button variant="secondary" disabled={start.isPending} onClick={onClose}>Cancel</Button>
          {(blocked || plan.error) && <Button variant="secondary" disabled={plan.isFetching} onClick={() => void plan.refetch()}>Run checks again</Button>}
          <Button disabled={!plan.data || blocked || (confirm && !accepted) || start.isPending} onClick={() => plan.data && start.mutate(plan.data.target)}>
            {start.isPending ? <Loader2 className="animate-spin" /> : <Rocket />} Start upgrade
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function Order({ plan, kind }: { plan: UpgradePlan; kind: UpgradeKind }) {
  return (
    <div className="grid gap-2">
      <p className="text-muted-foreground text-[13px]">{kind === "talos" ? "Upgrade order" : "Nodes to upgrade"}</p>
      <ol className="bg-well grid gap-1 rounded-lg p-1">
        {plan.nodes.map((n, i) => (
          <li key={n.address} className="bg-card flex items-center gap-3 rounded-[5px] px-3 py-2 text-[13px]">
            {kind === "talos" && <span className="text-muted-foreground w-4 tabular-nums">{i + 1}</span>}
            <RoleIcon role={n.role} className="text-muted-foreground" />
            <span className="font-medium">{nodeName(n)}</span>
            <span className="text-muted-foreground">{roleLabel(n.role)}</span>
            <span className="text-muted-foreground ml-auto tabular-nums">{n.from}</span>
          </li>
        ))}
      </ol>
    </div>
  );
}
