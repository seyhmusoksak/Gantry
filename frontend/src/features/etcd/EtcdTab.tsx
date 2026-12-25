import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowRightLeft, DatabaseBackup, DatabaseZap, RefreshCcw, Shrink, UserMinus } from "lucide-react";
import { Mark } from "@/components/tag";
import { useState } from "react";
import { toast } from "sonner";
import { useNavigation } from "@/app/navigation";
import { ActionContext, ActionMenu, type Action } from "@/components/actions";
import { useConfirm } from "@/components/confirm";
import { ConfirmDialog } from "@/components/confirm-dialog";
import { Notice } from "@/components/notice";
import { Empty, Panel } from "@/components/panel";
import { Lamp } from "@/components/status";
import { TypedConfirm } from "@/components/typed-confirm";
import { Button } from "@/components/ui/button";
import { JobPanel } from "@/features/jobs/JobPanel";
import { api, type Etcd, type EtcdMember, type Node } from "@/lib/api";
import { bytes, locale, percent, plural } from "@/lib/format";
import { addJob, refreshCluster, useJob } from "@/lib/queries";
import { cn } from "@/lib/utils";

/** Defragmentation helps when this much of the file is free; below that it is not worth the interruption. */
const worthwhile = (m: EtcdMember) => m.dbSize > 32 << 20 && m.dbSize - m.dbUsed > m.dbSize * 0.4;

export function EtcdTab({ clusterId, etcd, nodes }: { clusterId: string; etcd: Etcd; nodes: Node[] }) {
  const client = useQueryClient();
  const confirm = useConfirm();
  const { go } = useNavigation();
  const job = useJob(clusterId);
  const [removing, setRemoving] = useState<EtcdMember | null>(null);
  const [rejoining, setRejoining] = useState<Node | null>(null);
  const defragment = async (members: EtcdMember[]) => { addJob(client, await api.defragment(clusterId, members.map((m) => m.id))); };

  if (!etcd.available) {
    return (
      <div className="grid grid-cols-1 gap-6">
        {job?.area === "etcd" && <JobPanel job={job} />}
        <Panel>
          <Empty icon={DatabaseZap} tone="bad" title="etcd status is unavailable">
            <p>{etcd.error}</p>
            <p className="mt-2">If the control plane nodes are online but etcd does not start, restore the cluster from a backup.</p>
            <Button size="sm" variant="secondary" className="mt-4" onClick={() => go({ page: "cluster", clusterId, tab: "backups" })}><DatabaseBackup /> View backups</Button>
          </Empty>
        </Panel>
      </div>
    );
  }

  const voters = etcd.members.filter((m) => !m.learner);
  const healthy = voters.filter((m) => m.healthy).length;
  const quorum = Math.floor(voters.length / 2) + 1;
  const spare = healthy - quorum;
  const full = etcd.alarms.some((a) => a.kind === "NOSPACE");
  const corrupt = etcd.alarms.filter((a) => a.kind !== "NOSPACE");
  const outside = nodes.filter((n) => n.role === "controlplane" && n.reachable && !etcd.members.some((m) => m.hostname === n.hostname));
  const newest = Math.max(...etcd.members.map((m) => m.raftIndex));
  const pause = voters.length === 1 ? "The cluster has a single member, so the Kubernetes API is unavailable during the operation." : "Members are processed one at a time, with the leader last. The cluster remains available.";

  const actions = (m: EtcdMember): Action[] => [
    ...(m.leader && voters.length > 1 ? [{
      icon: ArrowRightLeft, label: "Transfer leadership", onSelect: () => confirm({
        title: `Transfer leadership from ${m.hostname}?`, description: "The remaining members elect a new leader. Writes are briefly paused.", button: "Transfer",
        run: async () => { await api.moveEtcdLeader(clusterId, m.id); toast.success("Leadership transferred"); void refreshCluster(client, clusterId); },
      }),
    }] : []),
    ...(m.healthy ? [{
      icon: Shrink, label: "Defragment database", onSelect: () => confirm({
        title: `Defragment the database on ${m.hostname}?`, description: `Reclaims unused space in the database file. The member does not respond for a few seconds.${voters.length === 1 ? ` ${pause}` : ""}`, button: "Defragment", run: () => defragment([m]),
      }),
    }] : [{ icon: UserMinus, label: "Remove member", destructive: true, onSelect: () => setRemoving(m) }]),
  ];

  return (
    <div className="grid grid-cols-1 gap-6">
      {job?.area === "etcd" && <JobPanel job={job} />}
      {full && (
        <Notice tone="bad">
          <p className="font-medium">Database space quota exceeded. The cluster is rejecting writes</p>
          <p className="text-muted-foreground">Defragmentation reclaims unused space, after which the alarm is cleared.</p>
          <Button size="sm" className="mt-1 w-fit" disabled={job?.state === "running"} onClick={() => confirm({ title: "Defragment all members?", description: pause, button: "Defragment and clear alarm", run: () => defragment(voters) })}><Shrink /> Defragment and clear alarm</Button>
        </Notice>
      )}
      {corrupt.map((a) => (
        <Notice key={a.member + a.kind} tone="bad">
          <p className="font-medium">Data corruption detected on {a.member} ({a.kind})</p>
          <p className="text-muted-foreground">This alarm cannot be cleared here, because doing so would conceal the fault. Inspect the member's disk and restore the cluster from a backup if required.</p>
        </Notice>
      ))}

      {outside.length > 0 && job?.state !== "running" && outside.map((n) => (
        <Notice key={n.address} tone="warn">
          <p className="font-medium">{n.hostname} is a control plane node but not an etcd member</p>
          <p className="text-muted-foreground">A newly added node may take several minutes to join. If outdated data prevents it from joining, wipe the node and rejoin it.</p>
          <Button size="sm" variant="secondary" className="mt-1 w-fit" onClick={() => setRejoining(n)}><RefreshCcw /> Wipe and rejoin</Button>
        </Notice>
      ))}

      <section className="bg-card flex flex-wrap items-center gap-x-8 gap-y-4 rounded-xl p-5">
        <Quorum members={voters} quorum={quorum} />
        <div className="min-w-56 flex-1">
          <p className={cn("plate text-[17px]", spare < 0 && "text-bad")}>{spare < 0 ? "Quorum lost" : healthy < voters.length ? "Degraded" : voters.length === 1 ? "Healthy" : "All members healthy"}</p>
          <p className="text-muted-foreground mt-1 max-w-[60ch] text-[13px] text-pretty">
            {spare < 0 ? `${quorum} healthy members are required to accept writes. If the members cannot be recovered, restore the cluster from a backup.`
              : voters.length === 1 ? "Single member, no fault tolerance. If this node is lost, the cluster can only be recovered from a backup."
              : spare === 0 ? "No fault tolerance remaining. The loss of another member stops all writes."
              : `Tolerates the loss of ${plural(spare, "member")}.`}
          </p>
        </div>
        <div className="flex gap-2">
          <Button size="sm" variant="secondary" onClick={() => go({ page: "cluster", clusterId, tab: "backups" })}><DatabaseBackup /> Backups</Button>
          <Button size="sm" variant="secondary" disabled={healthy < voters.length || job?.state === "running"} onClick={() => confirm({ title: "Defragment all members?", description: pause, button: "Defragment", run: () => defragment(voters) })}><Shrink /> Defragment all</Button>
        </div>
      </section>

      <Panel title="Members" flush>
        <ul className="divide-border/60 divide-y">
          {etcd.members.map((m) => (
            <ActionContext key={m.id} label={m.hostname} actions={actions(m)}>
              <li className="hover:bg-accent/45 grid grid-cols-[minmax(0,1fr)_minmax(12rem,20rem)_7rem_1.75rem] items-center gap-5 px-4 py-3 text-[13px] transition-colors">
                <div className="flex min-w-0 items-center gap-3">
                  <Lamp tone={m.healthy ? "ok" : "bad"} />
                  <div className="min-w-0">
                    <div className="flex items-center gap-2"><span className="truncate font-semibold">{m.hostname}</span>{m.leader && <Mark>Leader</Mark>}{m.learner && <Mark>Learner</Mark>}</div>
                    <div className="text-muted-foreground selectable truncate font-mono text-xs" title="Member ID">{m.id}</div>
                  </div>
                </div>
                {m.dbSize > 0 ? <Fill member={m} /> : <span className="text-bad">Not responding</span>}
                <div className="text-right tabular-nums">{m.healthy && <Lag behind={newest - m.raftIndex} />}</div>
                <ActionMenu label={m.hostname} actions={actions(m)} />
              </li>
            </ActionContext>
          ))}
        </ul>
      </Panel>
      {rejoining && <Rejoin clusterId={clusterId} node={rejoining} onClose={() => setRejoining(null)} />}
      {removing && <RemoveMember clusterId={clusterId} member={removing} onClose={() => setRemoving(null)} />}
    </div>
  );
}

/** The members in a ring; the line marks the limit needed for quorum. */
function Quorum({ members, quorum }: { members: EtcdMember[]; quorum: number }) {
  const n = members.length;
  const healthy = members.filter((m) => m.healthy).length;
  const gap = n === 1 ? 0 : 14;
  const arc = 360 / n;
  const point = (deg: number, r = 26) => { const a = ((deg - 90) * Math.PI) / 180; return `${32 + r * Math.cos(a)} ${32 + r * Math.sin(a)}`; };
  return (
    <svg viewBox="0 0 64 64" role="img" aria-label={`${healthy} of ${n} members healthy, quorum ${quorum}`} className="size-18 shrink-0">
      {n === 1
        ? <circle cx="32" cy="32" r="26" fill="none" strokeWidth="7" className={members[0]?.healthy ? "stroke-ok" : "stroke-bad"} />
        : members.map((m, i) => {
          const from = i * arc + gap / 2;
          const to = (i + 1) * arc - gap / 2;
          return <path key={m.id} d={`M ${point(from)} A 26 26 0 ${to - from > 180 ? 1 : 0} 1 ${point(to)}`} fill="none" strokeWidth="7" strokeDasharray={m.healthy ? undefined : "2.5 3"} className={m.healthy ? "stroke-ok" : "stroke-bad"}><title>{m.hostname}</title></path>;
        })}
      <text x="32" y="33" textAnchor="middle" dominantBaseline="middle" className="fill-foreground plate text-[17px] tabular-nums">{healthy}/{n}</text>
    </svg>
  );
}

/** The used and the reclaimable part of the file. */
function Fill({ member: m }: { member: EtcdMember }) {
  const used = percent(m.dbUsed, m.dbSize);
  return (
    <div>
      <div className="flex justify-between gap-3 text-xs tabular-nums"><span>{bytes(m.dbUsed)} in use</span><span className={worthwhile(m) ? "text-warn font-medium" : "text-muted-foreground"}>{bytes(m.dbSize - m.dbUsed)} reclaimable</span></div>
      <div className="mt-1.5 flex h-2 overflow-hidden rounded-[2px]" role="meter" aria-label={`Database usage on ${m.hostname}`} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(used)}>
        <span className="bg-chart-1" style={{ width: `${used}%` }} />
        <span className="flex-1 bg-[repeating-linear-gradient(135deg,var(--muted-foreground)_0_1.5px,transparent_1.5px_5px)] opacity-50" />
      </div>
    </div>
  );
}

function Lag({ behind }: { behind: number }) {
  // Members are asked one after another, so small differences are not a lag.
  return behind > 1000 ? <span className="text-warn font-medium">{behind.toLocaleString(locale)} entries behind</span> : <span className="text-muted-foreground">In sync</span>;
}

function RemoveMember({ clusterId, member, onClose }: { clusterId: string; member: EtcdMember; onClose: () => void }) {
  const client = useQueryClient();
  const [typed, setTyped] = useState("");
  const run = useMutation({
    mutationFn: () => api.removeEtcdMember(clusterId, member.id, typed),
    onSuccess: () => { toast.success(`${member.hostname} removed from etcd`); void refreshCluster(client, clusterId); onClose(); },
  });
  return (
    <ConfirmDialog title={`Remove ${member.hostname} from etcd?`} description="Remove a member only if its node is permanently lost. If the node is powered off, power it on instead."
      button={run.isPending ? "Removing…" : "Remove member"} destructive disabled={typed !== member.hostname || run.isPending} error={run.error} onConfirm={() => run.mutate()} onClose={onClose}>
      <Notice tone="warn"><p>If this node comes back online, it cannot join etcd with its existing data. Use Wipe and rejoin on this page to add it back.</p></Notice>
      <TypedConfirm phrase={member.hostname} value={typed} onChange={setTyped} />
    </ConfirmDialog>
  );
}

function Rejoin({ clusterId, node, onClose }: { clusterId: string; node: Node; onClose: () => void }) {
  const client = useQueryClient();
  const [typed, setTyped] = useState("");
  const run = useMutation({ mutationFn: () => api.rejoinEtcd(clusterId, node.address, typed), onSuccess: (job) => { addJob(client, job); onClose(); } });
  return (
    <ConfirmDialog title={`Wipe and rejoin ${node.hostname}?`} description="The node's /var partition is wiped and the node reboots, then synchronizes etcd data from the other members. The machine configuration is preserved."
      button={run.isPending ? "Starting…" : "Wipe and rejoin"} destructive disabled={typed !== node.hostname || run.isPending} error={run.error} onConfirm={() => run.mutate()} onClose={onClose}>
      <Notice tone="warn"><p>Application data stored under /var by local-path or hostPath volumes on this node is permanently lost.</p></Notice>
      <TypedConfirm phrase={node.hostname} value={typed} onChange={setTyped} />
    </ConfirmDialog>
  );
}
