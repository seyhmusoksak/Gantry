import { ChevronRight, CircleArrowUp, CircleCheck, DatabaseZap, Unplug } from "lucide-react";
import { useNavigation } from "@/app/navigation";
import { Empty, Panel } from "@/components/panel";
import { Lamp } from "@/components/status";
import { Flag, Mark, Tag } from "@/components/tag";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Etcd, Kubernetes, Overview, Problem } from "@/lib/api";
import { bytes, locale, plural, versions } from "@/lib/format";
import { useUpgradePaths } from "@/lib/queries";
import { cn } from "@/lib/utils";
import { NodeRack } from "./NodeRack";

export function OverviewTab({ clusterId, data }: { clusterId: string; data: Overview }) {
  const ready = data.nodes.filter((n) => n.reachable && n.ready).length;
  const voters = data.etcd.members.filter((m) => !m.learner);
  return (
    // If the page is shorter than the window, the two sections at the bottom fill the remaining height.
    <div className="flex min-h-full flex-col gap-7">
      <div className="grid gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <Tag label="Talos">{versions(data.nodes.map((n) => n.talosVersion)).join(", ")}</Tag>
          <Tag label="Kubernetes">{data.kubernetes.version}</Tag>
          <Tag label="etcd">{data.etcd.available ? `${voters.filter((m) => m.healthy).length}/${voters.length} healthy` : "Unknown"}</Tag>
          <Tag label="Pods">{data.kubernetes.available ? data.kubernetes.podCount.toLocaleString(locale) : ""}</Tag>
        </div>
        <NewVersion clusterId={clusterId} />
        {data.problems.length > 0 && <Problems clusterId={clusterId} problems={data.problems} />}
      </div>
      <section className="grid gap-2.5">
        <h2 className="flex items-baseline gap-2.5"><span className="plate text-[14px]">Nodes</span><span className="text-muted-foreground text-[13px] tabular-nums">{ready}/{data.nodes.length} ready</span></h2>
        <NodeRack clusterId={clusterId} nodes={data.nodes} />
      </section>
      <div className="grid flex-1 auto-rows-fr grid-cols-1 gap-7 lg:grid-cols-2 lg:gap-5">
        <EtcdPanel clusterId={clusterId} etcd={data.etcd} />
        <KubernetesPanel kube={data.kubernetes} />
      </div>
    </div>
  );
}

function NewVersion({ clusterId }: { clusterId: string }) {
  const { go } = useNavigation();
  const { data: paths } = useUpgradePaths(clusterId);
  const news = [paths?.talos.next && `Talos ${paths.talos.next}`, paths?.kubernetes.next && `Kubernetes ${paths.kubernetes.next}`].filter(Boolean);
  if (news.length === 0) return null;
  return (
    <div className="flex items-center gap-3 rounded-lg bg-brand/12 py-2 pr-2 pl-3.5 text-[13px]">
      <CircleArrowUp className="text-brand size-4.5 shrink-0" /><span className="min-w-0 flex-1"><span className="font-medium">{news.join(" and ")}</span> {news.length > 1 ? "are" : "is"} available</span>
      <Button size="sm" onClick={() => go({ page: "cluster", clusterId, tab: "upgrades" })}>Review upgrade</Button>
    </div>
  );
}

function Problems({ clusterId, problems }: { clusterId: string; problems: Problem[] }) {
  const { go } = useNavigation();
  return (
    <ul className="grid gap-1.5">
      {problems.map((p, i) => {
        const critical = p.severity === "critical";
        return (
          <li key={i} className={cn("flex items-start gap-3 rounded-lg px-3.5 py-2.5", critical ? "bg-bad/12" : "bg-warn/10")}>
            <Lamp tone={critical ? "bad" : "warn"} className="mt-0.5" />
            <div className="min-w-0 flex-1">
              <div className="text-[13px] font-medium">{p.title}</div>
              {p.detail && <div className="text-muted-foreground selectable text-[13px] break-words">{p.detail}</div>}
            </div>
            {p.node && <Button size="xs" variant="ghost" onClick={() => go({ page: "node", clusterId, node: p.node! })}>View node</Button>}
          </li>
        );
      })}
    </ul>
  );
}

function EtcdPanel({ clusterId, etcd }: { clusterId: string; etcd: Etcd }) {
  const { go } = useNavigation();
  const voters = etcd.members.filter((m) => !m.learner);
  const quorum = Math.floor(voters.length / 2) + 1;
  const spare = voters.filter((m) => m.healthy).length - quorum;
  return (
    <Panel title="etcd" flush fill action={<Button size="xs" variant="ghost" onClick={() => go({ page: "cluster", clusterId, tab: "etcd" })}>Manage <ChevronRight /></Button>}>
      {!etcd.available ? <Empty icon={DatabaseZap} tone="bad" title="etcd status is unavailable">{etcd.error}</Empty> : <>
        <Table>
          <TableHeader><TableRow><TableHead className="pl-4">Member</TableHead><TableHead>Role</TableHead><TableHead className="pr-4 text-right">Database</TableHead></TableRow></TableHeader>
          <TableBody>
            {etcd.members.map((m) => (
              <TableRow key={m.id}>
                <TableCell className="pl-4"><span className="flex items-center gap-2.5"><Lamp tone={m.healthy ? "ok" : "bad"} />{m.hostname}{!m.healthy && <span className="text-bad text-xs font-medium">Not responding</span>}</span></TableCell>
                <TableCell>{m.leader ? <Mark>Leader</Mark> : <span className="text-muted-foreground">{m.learner ? "Learner" : "Follower"}</span>}</TableCell>
                <TableCell className="pr-4 text-right tabular-nums">{m.dbSize ? bytes(m.dbSize) : "Unknown"}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        <dl className="mt-auto grid grid-cols-3 gap-4 border-t px-4 py-3 text-[13px]">
          <Fact label="Quorum" value={`${quorum} of ${voters.length}`} />
          <Fact label="Fault tolerance" value={spare < 0 ? "Quorum lost" : spare === 0 ? "None" : plural(spare, "member")} tone={spare < 0 ? "text-bad" : undefined} />
          <Fact label="Alarms" value={etcd.alarms.length ? String(etcd.alarms.length) : "None"} tone={etcd.alarms.length ? "text-bad" : undefined} />
        </dl>
      </>}
    </Panel>
  );
}

function Fact({ label, value, tone }: { label: string; value: string; tone?: string }) {
  return <div className="grid gap-0.5"><dt className="text-muted-foreground text-xs">{label}</dt><dd className={cn("font-medium tabular-nums", tone)}>{value}</dd></div>;
}

function KubernetesPanel({ kube }: { kube: Kubernetes }) {
  return (
    <Panel title="Failing pods" flush fill>
      {!kube.available ? <Empty icon={Unplug} tone="bad" title="The Kubernetes API is unreachable">{kube.error}</Empty>
        : kube.problemPods.length === 0 ? <Empty icon={CircleCheck} tone="ok" title="No failing pods">All pods are running as expected.</Empty>
        : (
          <Table>
            <TableHeader><TableRow><TableHead className="pl-4">Pod</TableHead><TableHead>Reason</TableHead><TableHead className="pr-4 text-right">Restarts</TableHead></TableRow></TableHeader>
            <TableBody>
              {kube.problemPods.map((p) => (
                <TableRow key={p.namespace + p.name}>
                  <TableCell className="max-w-64 pl-4"><div className="selectable truncate font-medium">{p.name}</div><div className="text-muted-foreground flex items-center gap-1.5 text-xs"><Flag name={p.namespace} />{p.namespace}</div></TableCell>
                  <TableCell className="text-warn font-medium">{p.reason}</TableCell>
                  <TableCell className="pr-4 text-right tabular-nums">{p.restarts}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
    </Panel>
  );
}
