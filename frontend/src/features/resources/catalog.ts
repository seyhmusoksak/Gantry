import type { ResourceType } from "@/lib/api";

/** Readable titles for the dozens of Talos groups; the order here is the order in the list. */
const titles: [string, string[]][] = [
  ["Network", ["net", "kubespan", "siderolink"]],
  ["Storage", ["block", "storage"]],
  ["Hardware", ["hardware", "perf"]],
  ["Runtime", ["runtime", "v1alpha1", "containers", "cri", "files"]],
  ["Kubernetes", ["kubernetes", "k8s"]],
  ["Cluster and etcd", ["cluster", "etcd"]],
  ["Configuration and security", ["config", "security", "secrets"]],
];
const other = "Other";

export function category(t: ResourceType): string {
  const group = t.group.split(".")[0];
  return titles.find(([, groups]) => groups.includes(group))?.[0] ?? other;
}
export const categories = [...titles.map(([title]) => title), other];

/** The types that are pinned at first launch. */
export const commonTypes = [
  "MachineStatuses.runtime.talos.dev", "Members.cluster.talos.dev", "AddressStatuses.net.talos.dev", "LinkStatuses.net.talos.dev",
  "VolumeStatuses.block.talos.dev", "ExtensionStatuses.runtime.talos.dev", "KernelParamStatuses.runtime.talos.dev", "TimeStatuses.v1alpha1.talos.dev",
];

const storageKey = "resource-pins";
export function loadPins(): string[] {
  try {
    const saved: unknown = JSON.parse(localStorage.getItem(storageKey) ?? "null");
    return Array.isArray(saved) ? saved.filter((v) => typeof v === "string") : commonTypes;
  } catch {
    return commonTypes;
  }
}
export const savePins = (pins: string[]) => localStorage.setItem(storageKey, JSON.stringify(pins));
