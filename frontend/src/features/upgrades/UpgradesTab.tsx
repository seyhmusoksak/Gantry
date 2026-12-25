import { ArrowRight, CircleCheck, Server, ShipWheel } from "lucide-react";
import { useState } from "react";
import { Notice } from "@/components/notice";
import type { Icon } from "@/components/panel";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { JobPanel } from "@/features/jobs/JobPanel";
import type { UpgradeKind, UpgradePath } from "@/lib/api";
import { useJob, useUpgradePaths } from "@/lib/queries";
import { cn } from "@/lib/utils";
import { PlanDialog } from "./PlanDialog";

export function UpgradesTab({ clusterId }: { clusterId: string }) {
  const { data, error } = useUpgradePaths(clusterId);
  const job = useJob(clusterId);
  const [planning, setPlanning] = useState<UpgradeKind | null>(null);
  const busy = job?.state === "running";

  return (
    <div className="grid grid-cols-1 gap-6">
      {job?.area === "upgrades" && <JobPanel job={job} />}
      {error && <Notice tone="bad">{error.message}</Notice>}
      {!data && !error && <Skeleton className="h-40" />}
      {data && (
        <div className="grid grid-cols-1 gap-2">
          <VersionCard
            icon={Server} title="Talos" path={data.talos} busy={busy} onPlan={() => setPlanning("talos")}
            note="An etcd backup is created first. Nodes are then rebooted one at a time, starting with workers. Each node must be healthy before the next one starts."
          />
          <VersionCard
            icon={ShipWheel} title="Kubernetes" path={data.kubernetes} busy={busy} onPlan={() => setPlanning("kubernetes")}
            note="An etcd backup is created first. Control plane components and kubelets are then upgraded in sequence. Nodes are not rebooted."
          />
        </div>
      )}
      {planning && <PlanDialog clusterId={clusterId} kind={planning} onClose={() => setPlanning(null)} />}
    </div>
  );
}

/** The path from the installed version to the next one. */
function VersionCard({ icon: Icon, title, path, note, busy, onPlan }: {
  icon: Icon; title: string; path: UpgradePath; note: string; busy: boolean; onPlan: () => void;
}) {
  return (
    <section className="bg-card grid gap-4 rounded-xl p-5">
      <div className="flex flex-wrap items-center gap-x-6 gap-y-3">
        <h2 className="plate flex w-36 items-center gap-2.5 text-[15px]"><Icon className="size-5" />{title}</h2>
        <div className="flex min-w-0 flex-1 items-center gap-3 tabular-nums">
          <Step label="Installed">{path.current || "Unknown"}</Step>
          {path.next && <><ArrowRight aria-hidden className="text-muted-foreground size-4" /><Step label="Next" next>{path.next}</Step></>}
          {path.next && path.later && <><ArrowRight aria-hidden className="text-muted-foreground size-4" /><Step label="Later" dim>{path.later}</Step></>}
        </div>
        {path.next ? <Button disabled={busy} onClick={onPlan}>Review {path.next}</Button>
          : !path.error && <span className="flex items-center gap-2 text-[13px]"><CircleCheck className="text-ok size-4" /> Up to date</span>}
      </div>
      {path.error ? <Notice tone="info">{path.error}</Notice> : path.next && <p className="text-muted-foreground max-w-[75ch] text-[13px] text-pretty">{note}</p>}
    </section>
  );
}

function Step({ label, next, dim, children }: { label: string; next?: boolean; dim?: boolean; children: string }) {
  return <span><span className="text-muted-foreground block text-xs">{label}</span><span className={cn("plate text-xl", next && "text-brand", dim && "text-muted-foreground")}>{children}</span></span>;
}
