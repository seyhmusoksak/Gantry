import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowDown, DatabaseBackup, History, Loader2 } from "lucide-react";
import { useState } from "react";
import { Checks } from "@/components/checks";
import { Notice } from "@/components/notice";
import { TypedConfirm } from "@/components/typed-confirm";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { api, type Backup, type RestorePlan } from "@/lib/api";
import { dateTime, nodeName } from "@/lib/format";
import { addJob } from "@/lib/queries";
import { cn } from "@/lib/utils";

export function RestoreDialog({ clusterId, backup, onClose }: { clusterId: string; backup: Backup; onClose: () => void }) {
  const client = useQueryClient();
  const [typed, setTyped] = useState("");
  const plan = useQuery({
    queryKey: ["restore-plan", clusterId, backup.id], queryFn: () => api.restorePlan(clusterId, backup.id),
    gcTime: 0, staleTime: Infinity, refetchOnWindowFocus: false, retry: false,
  });
  const start = useMutation({ mutationFn: () => api.restore(clusterId, backup.id, typed), onSuccess: (job) => { addJob(client, job); onClose(); } });
  const blocked = plan.data?.checks.some((c) => c.level === "blocker");
  const error = plan.error ?? start.error;
  return (
    <Dialog open onOpenChange={(o) => !o && !start.isPending && onClose()}>
      <DialogContent className="max-h-[92vh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>Restore from backup, {dateTime(backup.createdAt)}</DialogTitle>
          <DialogDescription>Returns all Kubernetes objects to their state at the time of this backup. No changes are made until you confirm.</DialogDescription>
        </DialogHeader>
        {plan.isPending && <p className="text-muted-foreground flex items-center gap-2 py-6 text-[13px]"><Loader2 className="size-4 animate-spin" /> Validating the backup and the cluster…</p>}
        {plan.data && <Checks checks={plan.data.checks} />}
        {plan.data && !blocked && <Route plan={plan.data} />}
        {plan.data && !blocked && <TypedConfirm phrase={plan.data.phrase} value={typed} onChange={setTyped} />}
        {error && <Notice tone="bad">{error.message}</Notice>}
        <DialogFooter>
          <Button variant="secondary" disabled={start.isPending} onClick={onClose}>Cancel</Button>
          {(blocked || plan.error) && <Button variant="secondary" disabled={plan.isFetching} onClick={() => void plan.refetch()}>Run checks again</Button>}
          <Button variant="destructive" disabled={!plan.data || blocked || typed !== plan.data.phrase || start.isPending} onClick={() => start.mutate()}>{start.isPending ? <Loader2 className="animate-spin" /> : <History />} Restore cluster</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

/** The path the data takes: the backup goes to the first node and the others receive it from there. */
function Route({ plan }: { plan: RestorePlan }) {
  const [first, ...rest] = plan.nodes.filter((n) => n.reachable);
  const away = plan.nodes.filter((n) => !n.reachable);
  if (!first) return null;
  return (
    <div className="bg-well grid justify-items-center gap-1.5 rounded-lg p-3 text-[13px]">
      <span className="flex items-center gap-2 font-medium"><DatabaseBackup className="text-brand size-4" /> Backup</span>
      <ArrowDown aria-hidden className="text-muted-foreground size-4" />
      <Stop name={nodeName(first)} note={first.waiting ? "Already empty. Receives the snapshot" : "Wiped, then receives the snapshot"} strong />
      {rest.length > 0 && <ArrowDown aria-hidden className="text-muted-foreground size-4" />}
      {rest.length > 0 && <div className="flex flex-wrap justify-center gap-1.5">{rest.map((n) => <Stop key={n.address} name={nodeName(n)} note={n.waiting ? "Already empty. Joins etcd" : "Wiped, then joins etcd"} />)}</div>}
      {away.length > 0 && <p className="text-muted-foreground mt-1 text-center">Not included: {away.map(nodeName).join(", ")}</p>}
    </div>
  );
}

function Stop({ name, note, strong }: { name: string; note: string; strong?: boolean }) {
  return <span className={cn("bg-card rounded-[6px] px-3 py-1.5 text-center", strong && "shadow-[inset_0_0_0_1.5px_var(--brand)]")}><span className="block font-medium">{name}</span><span className="text-muted-foreground block text-xs">{note}</span></span>;
}
