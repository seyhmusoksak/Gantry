import * as Access from "@bindings/adapters/inbound/wailsapi/accessservice";
import * as Backups from "@bindings/adapters/inbound/wailsapi/backupservice";
import * as Captures from "@bindings/adapters/inbound/wailsapi/captureservice";
import * as Clusters from "@bindings/adapters/inbound/wailsapi/clusterservice";
import * as Configs from "@bindings/adapters/inbound/wailsapi/configservice";
import * as EtcdOps from "@bindings/adapters/inbound/wailsapi/etcdservice";
import * as Inspect from "@bindings/adapters/inbound/wailsapi/inspectservice";
import * as Logs from "@bindings/adapters/inbound/wailsapi/logservice";
import * as Nodes from "@bindings/adapters/inbound/wailsapi/nodeservice";
import * as Resources from "@bindings/adapters/inbound/wailsapi/resourceservice";
import * as Runtime from "@bindings/adapters/inbound/wailsapi/runtimeservice";
import * as Terminals from "@bindings/adapters/inbound/wailsapi/terminalservice";
import * as Upgrades from "@bindings/adapters/inbound/wailsapi/upgradeservice";
import type * as d from "@bindings/domain/models";

/** Empty Go lists can arrive as null; the interface always sees an array. */
type Listed<T, K extends keyof T> = Omit<T, K> & { [P in K]: NonNullable<T[P]> };

export type Cluster = Listed<d.Cluster, "endpoints" | "nodes">;
export type Node = Listed<d.Node, "unmet">;
export type Problem = d.Problem;
export type Etcd = Listed<d.Etcd, "members" | "alarms">;
export type EtcdMember = d.EtcdMember;
export type Check = d.Check;
export type RestorePlan = Listed<d.RestorePlan, "nodes" | "checks">;
export type Kubernetes = Listed<d.Kubernetes, "problemPods">;
export type Metrics = Listed<d.Metrics, "disks">;
export type Service = d.Service;
export type Health = `${d.Health}`;
export type Tool = "freelens" | "k9s" | "shell";
export type PowerAction = "reboot" | "shutdown" | "rollback";
export type JobStage = Listed<d.JobStage, "log">;
export type JobStep = Omit<d.JobStep, "stages"> & { stages: JobStage[] };
export type Job = Omit<d.Job, "steps"> & { steps: JobStep[] };
export type Backup = d.Backup;
export type ConfigChange = Listed<d.ConfigChange, "warnings">;
export type UpgradePath = d.UpgradePath;
export type UpgradePlan = Listed<d.UpgradePlan, "nodes" | "checks">;
export type UpgradeKind = "talos" | "kubernetes";
export type ApplyWhen = "now" | "next-boot";
export type ServiceAction = "start" | "stop" | "restart";
export type Container = d.Container;
export type Pod = Listed<d.Pod, "containers">;
export interface NodeContainers { pods: Pod[]; system: Container[] }
export type ImageStore = "kubernetes" | "system";
export type NodeImage = Listed<d.NodeImage, "names" | "usedBy">;
export type Process = d.Process;
type NetworkLink = Listed<d.Link, "addresses">;
export interface NodeNetwork { links: NetworkLink[]; routes: d.Route[]; connections: d.Connection[] }
export type FileView = Listed<d.FileView, "entries">;
export type Packet = d.Packet;
export type CaptureRequest = d.CaptureRequest;
type ShellRequest = d.ShellRequest;
export interface TerminalRequest { clusterId: string; node: string; nodeImage?: string; pod?: ShellRequest; /** If set, the Talos dashboard for these nodes opens. */ dashboard?: string[] }
export type ResourceType = Listed<d.ResourceType, "aliases" | "columns">;
export type Resource = Listed<d.Resource, "cells">;
export type ResourceDetail = Listed<d.ResourceDetail, "labels">;
export type NodeEvent = Omit<d.NodeEvent, "kind" | "level"> & { kind: Exclude<`${d.EventKind}`, "">; level: Exclude<`${d.EventLevel}`, ""> };
export type NodeProxy = d.NodeProxy;
type Partition = Listed<d.Partition, "mounts">;
export type BlockDevice = Omit<Listed<d.BlockDevice, "mounts">, "partitions"> & { partitions: Partition[] };
export interface Overview {
  health: Health;
  problems: Problem[];
  nodes: Node[];
  etcd: Etcd;
  kubernetes: Kubernetes;
  checkedAt: string;
}

export class ApiError extends Error {
  constructor(readonly code: string, message: string) {
    super(message);
  }
}

function toApiError(e: unknown): ApiError {
  const cause = (e as { cause?: { code?: string; message?: string } })?.cause;
  if (cause?.code && cause.message) return new ApiError(cause.code, cause.message);
  return new ApiError("internal", e instanceof Error ? e.message : String(e));
}

async function call<T>(p: PromiseLike<T>): Promise<T> {
  try {
    return await p;
  } catch (e) {
    throw toApiError(e);
  }
}

const cluster = (c: d.Cluster): Cluster => ({ ...c, endpoints: c.endpoints ?? [], nodes: c.nodes ?? [] });
const clusters = async (p: PromiseLike<d.Cluster[] | null>) => ((await call(p)) ?? []).map(cluster);

export const toJob = (j: d.Job): Job => ({
  ...j,
  steps: (j.steps ?? []).map((s) => ({ ...s, stages: (s.stages ?? []).map((g) => ({ ...g, log: g.log ?? [] })) })),
});
const change = (c: d.ConfigChange): ConfigChange => ({ ...c, warnings: c.warnings ?? [] });

export const api = {
  clusters: () => clusters(Clusters.List()),
  pickTalosconfig: () => clusters(Clusters.PickTalosconfig()),
  importPath: (path: string) => clusters(Clusters.ImportPath(path)),
  disconnect: (id: string) => call(Clusters.Disconnect(id)),
  removeCluster: (id: string, deleteKubeconfig: boolean) => call(Clusters.Remove(id, deleteKubeconfig)),

  overview: async (id: string): Promise<Overview> => {
    const o = await call(Nodes.Overview(id));
    return {
      health: o.health,
      problems: o.problems ?? [],
      nodes: (o.nodes ?? []).map((n) => ({ ...n, unmet: n.unmet ?? [] })),
      etcd: { ...o.etcd, members: o.etcd.members ?? [], alarms: o.etcd.alarms ?? [] },
      kubernetes: { ...o.kubernetes, problemPods: o.kubernetes.problemPods ?? [] },
      checkedAt: o.checkedAt,
    };
  },
  services: async (id: string, node: string) => (await call(Nodes.Services(id, node))) ?? [],
  metrics: async (id: string, node: string): Promise<Metrics> => {
    const m = await call(Nodes.Metrics(id, node));
    return { ...m, disks: m.disks ?? [] };
  },
  powerRisk: (id: string, node: string) => call(Nodes.PowerRisk(id, node)),
  power: (id: string, node: string, action: PowerAction, riskAcknowledged: boolean) =>
    call(Nodes.Power(id, node, action, riskAcknowledged)),
  serviceAction: (id: string, node: string, service: string, action: ServiceAction) =>
    call(Nodes.ServiceAction(id, node, service, action)),
  setSchedulable: (id: string, node: string, schedulable: boolean) => call(Nodes.SetSchedulable(id, node, schedulable)),

  containers: async (id: string, node: string): Promise<NodeContainers> => {
    const c = await call(Runtime.Containers(id, node));
    return { pods: (c.pods ?? []).map((p) => ({ ...p, containers: p.containers ?? [] })), system: c.system ?? [] };
  },
  restartContainer: (id: string, node: string, container: string) => call(Runtime.RestartContainer(id, node, container)),
  deletePod: (id: string, namespace: string, pod: string, acknowledged: boolean) => call(Runtime.DeletePod(id, namespace, pod, acknowledged)),
  images: async (id: string, node: string, store: ImageStore): Promise<NodeImage[]> =>
    ((await call(Runtime.Images(id, node, store))) ?? []).map((i) => ({ ...i, names: i.names ?? [], usedBy: i.usedBy ?? [] })),
  pullImage: (id: string, node: string, store: ImageStore, image: string) => call(Runtime.PullImage(id, node, store, image)),
  removeImages: (id: string, node: string, store: ImageStore, digests: string[], acknowledged: boolean) => call(Runtime.RemoveImages(id, node, store, digests, acknowledged)),

  processes: async (id: string, node: string) => (await call(Inspect.Processes(id, node))) ?? [],
  network: async (id: string, node: string): Promise<NodeNetwork> => {
    const n = await call(Inspect.Network(id, node));
    return { links: (n.links ?? []).map((l) => ({ ...l, addresses: l.addresses ?? [] })), routes: n.routes ?? [], connections: n.connections ?? [] };
  },
  disks: async (id: string, node: string): Promise<BlockDevice[]> =>
    ((await call(Inspect.BlockDevices(id, node))) ?? []).map((b) => ({ ...b, mounts: b.mounts ?? [], partitions: (b.partitions ?? []).map((p) => ({ ...p, mounts: p.mounts ?? [] })) })),
  shells: async (id: string, node: string, runtimeId: string) => (await call(Inspect.Shells(id, node, runtimeId))) ?? [],
  files: async (id: string, node: string, path: string): Promise<FileView> => {
    const f = await call(Inspect.Browse(id, node, path));
    return { ...f, entries: f.entries ?? [] };
  },

  openTerminal: (terminal: string, r: TerminalRequest, cols: number, rows: number) =>
    call(Terminals.Open(terminal, { clusterId: r.clusterId, node: r.node, nodeImage: r.nodeImage ?? "", pod: r.pod ?? null, dashboard: r.dashboard ?? null }, cols, rows)),
  writeTerminal: (terminal: string, data: string) => call(Terminals.Write(terminal, data)),
  resizeTerminal: (terminal: string, cols: number, rows: number) => call(Terminals.Resize(terminal, cols, rows)),
  closeTerminal: (terminal: string) => call(Terminals.Close(terminal)),

  resourceTypes: async (id: string, node: string): Promise<ResourceType[]> =>
    ((await call(Resources.Types(id, node))) ?? []).map((t) => ({ ...t, aliases: t.aliases ?? [], columns: t.columns ?? [] })),
  resources: async (id: string, node: string, kind: string): Promise<Resource[]> =>
    ((await call(Resources.List(id, node, kind))) ?? []).map((r) => ({ ...r, cells: r.cells ?? [] })),
  resource: async (id: string, node: string, kind: string, namespace: string, name: string, reveal: boolean): Promise<ResourceDetail> => {
    const r = await call(Resources.Get(id, node, kind, namespace, name, reveal));
    return { ...r, labels: r.labels ?? [] };
  },
  watchEvents: (stream: string, id: string, nodes: string[]) => call(Resources.WatchEvents(stream, id, nodes)),
  stopEvents: (stream: string) => call(Resources.StopEvents(stream)),

  startCapture: (capture: string, id: string, node: string, request: CaptureRequest) => call(Captures.Start(capture, id, node, request)),
  stopCapture: (capture: string) => call(Captures.Stop(capture)),
  discardCapture: (capture: string) => call(Captures.Discard(capture)),
  packet: (capture: string, index: number) => call(Captures.Packet(capture, index)),
  podCapture: (id: string, node: string, namespace: string, pod: string) => call(Captures.PodTarget(id, node, namespace, pod)),
  saveCapture: (capture: string, name: string) => call(Captures.Save(capture, name)),

  proxy: (id: string, node: string) => call(Configs.Proxy(id, node)),
  setProxy: (id: string, nodes: string[], proxy: d.Proxy) => call(Configs.SetProxy(id, nodes, proxy)),

  upgradePaths: (id: string) => call(Upgrades.Paths(id)),
  upgradePlan: async (id: string, kind: UpgradeKind): Promise<UpgradePlan> => {
    const p = await call(Upgrades.Plan(id, kind));
    return { ...p, nodes: p.nodes ?? [], checks: p.checks ?? [] };
  },
  startUpgrade: async (id: string, kind: UpgradeKind, version: string, acknowledged: boolean) =>
    toJob(await call(Upgrades.Start(id, kind, version, acknowledged))),
  jobs: async () => ((await call(Upgrades.Jobs())) ?? []).map(toJob),
  stopJob: (jobId: string) => call(Upgrades.Stop(jobId)),

  backups: async (id: string) => (await call(Backups.List(id))) ?? [],
  createBackup: (id: string) => call(Backups.CreateEtcd(id)),
  revealBackup: (id: string, backup: string) => call(Backups.Reveal(id, backup)),
  deleteBackup: (id: string, backup: string) => call(Backups.Delete(id, backup)),
  restorePlan: async (id: string, backup: string): Promise<RestorePlan> => {
    const p = await call(Backups.RestorePlan(id, backup));
    return { ...p, nodes: p.nodes ?? [], checks: p.checks ?? [] };
  },
  restore: async (id: string, backup: string, confirm: string) => toJob(await call(Backups.Restore(id, backup, confirm))),

  moveEtcdLeader: (id: string, member: string) => call(EtcdOps.MoveLeader(id, member)),
  removeEtcdMember: (id: string, member: string, confirm: string) => call(EtcdOps.RemoveMember(id, member, confirm)),
  rejoinEtcd: async (id: string, node: string, confirm: string) => toJob(await call(EtcdOps.Rejoin(id, node, confirm))),
  defragment: async (id: string, members: string[]) => toJob(await call(EtcdOps.Defragment(id, members))),

  machineConfig: (id: string, node: string) => call(Configs.Read(id, node)),
  previewConfig: async (id: string, node: string, content: string) => change(await call(Configs.Preview(id, node, content))),
  applyConfig: async (id: string, node: string, content: string, revision: string, when: ApplyWhen) =>
    change(await call(Configs.Apply(id, node, content, revision, when))),

  startLog: (stream: string, id: string, node: string, service: string) => call(Logs.Start(stream, id, node, service)),
  stopLog: (stream: string) => call(Logs.Stop(stream)),

  tools: async () => ((await call(Access.Tools())) ?? []) as Tool[],
  openWith: (id: string, tool: Tool) => call(Access.Open(id, tool)),
  exportKubeconfig: (id: string) => call(Access.ExportKubeconfig(id)),
};
