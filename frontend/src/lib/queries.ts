import { useQueries, useQuery, type QueryClient } from "@tanstack/react-query";
import { useConnections } from "@/app/connections";
import { api, type Cluster, type ImageStore, type Job, type Overview } from "./api";

export const keys = {
  clusters: ["clusters"] as const,
  overview: (id: string) => ["overview", id] as const,
  jobs: ["jobs"] as const,
  backups: (id: string) => ["backups", id] as const,
  upgradePaths: (id: string) => ["upgrade-paths", id] as const,
  services: (id: string, node: string) => ["services", id, node] as const,
  containers: (id: string, node: string) => ["containers", id, node] as const,
  proxies: (id: string) => ["proxy", id] as const,
  images: (id: string, node: string, store: ImageStore) => ["images", id, node, store] as const,
};

const overviewQuery = (id: string, interval: number) => ({
  queryKey: keys.overview(id),
  queryFn: () => api.overview(id),
  refetchInterval: interval,
});

export const useClusters = () => useQuery({ queryKey: keys.clusters, queryFn: api.clusters });
export const useOverview = (id: string) => useQuery(overviewQuery(id, 5_000));
/** Only connected clusters are polled, and less often when they are not on screen. */
export function useOverviews(clusters: Cluster[]) {
  const { isConnected } = useConnections();
  const results = useQueries({ queries: clusters.map((c) => ({ ...overviewQuery(c.id, 30_000), enabled: isConnected(c.id) })) });
  return results.map(({ data, error }, i): ClusterLink => (isConnected(clusters[i].id) ? { connected: true, data, error } : { connected: false }));
}
export type ClusterLink = { connected: boolean; data?: Overview; error?: Error | null };
export const useServices = (id: string, node: string) =>
  useQuery({ queryKey: keys.services(id, node), queryFn: () => api.services(id, node), refetchInterval: 5_000 });
// The following are polled only while their own tab is open.
export const useContainers = (id: string, node: string) =>
  useQuery({ queryKey: keys.containers(id, node), queryFn: () => api.containers(id, node), refetchInterval: 5_000 });
export const useImages = (id: string, node: string, store: ImageStore) =>
  useQuery({ queryKey: keys.images(id, node, store), queryFn: () => api.images(id, node, store), refetchInterval: 15_000 });
export const useProcesses = (id: string, node: string) =>
  useQuery({ queryKey: ["processes", id, node], queryFn: () => api.processes(id, node), refetchInterval: 5_000 });
export const useNetwork = (id: string, node: string, enabled = true) =>
  useQuery({ queryKey: ["network", id, node], queryFn: () => api.network(id, node), refetchInterval: 10_000, enabled });
export const useDisks = (id: string, node: string) =>
  useQuery({ queryKey: ["disks", id, node], queryFn: () => api.disks(id, node), refetchInterval: 30_000 });
export const useProxy = (id: string, node: string) => useQuery({ queryKey: [...keys.proxies(id), node], queryFn: () => api.proxy(id, node) });
export const useFiles = (id: string, node: string, path: string) =>
  useQuery({ queryKey: ["files", id, node, path], queryFn: () => api.files(id, node, path), gcTime: 0, retry: false });
export const useResourceTypes = (id: string, node: string) =>
  useQuery({ queryKey: ["resource-types", id, node], queryFn: () => api.resourceTypes(id, node), staleTime: 10 * 60_000 });
export const useResources = (id: string, node: string, kind: string) =>
  useQuery({ queryKey: ["resources", id, node, kind], queryFn: () => api.resources(id, node, kind), refetchInterval: 3_000, enabled: !!kind, retry: false });
/** The same measurement as the charts on the node page; taken less often in the rack view. */
export const useLiveMetrics = (id: string, node: string, enabled: boolean) =>
  useQuery({ queryKey: ["metrics", id, node], queryFn: () => api.metrics(id, node), refetchInterval: 5_000, enabled, retry: false });
/** The initial state comes from here and is then updated by `job:changed` events. */
export const useJobs = () => useQuery({ queryKey: keys.jobs, queryFn: api.jobs, staleTime: Infinity });
export const useJob = (clusterId: string) => useJobs().data?.find((j) => j.clusterId === clusterId);
export const useBackups = (id: string) => useQuery({ queryKey: keys.backups(id), queryFn: () => api.backups(id) });
export const useUpgradePaths = (id: string) =>
  useQuery({ queryKey: keys.upgradePaths(id), queryFn: () => api.upgradePaths(id), staleTime: 60_000 });
export const useTools = () => useQuery({ queryKey: ["tools"], queryFn: api.tools });

/** Adds the started job to the list. The event may have arrived before the response; newer information is not overwritten. */
export const addJob = (client: QueryClient, job: Job) =>
  client.setQueryData<Job[]>(keys.jobs, (old = []) => (old.some((j) => j.id === job.id) ? old : [...old.filter((j) => j.clusterId !== job.clusterId), job]));

export const refreshCluster = (client: QueryClient, id: string) =>
  Promise.all([
    client.invalidateQueries({ queryKey: keys.overview(id) }),
    client.invalidateQueries({ queryKey: ["services", id] }),
    client.invalidateQueries({ queryKey: keys.upgradePaths(id) }),
    client.invalidateQueries({ queryKey: keys.backups(id) }),
  ]);
