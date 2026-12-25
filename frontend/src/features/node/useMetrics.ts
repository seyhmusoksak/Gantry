import { useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { api, type Metrics } from "@/lib/api";

const maxSamples = 100; // every 3 seconds, about the last 5 minutes

export function useMetrics(clusterId: string, node: string) {
  const [history, setHistory] = useState<Metrics[]>([]);
  const query = useQuery({
    queryKey: ["metrics", clusterId, node],
    queryFn: () => api.metrics(clusterId, node),
    refetchInterval: 3_000,
    gcTime: 0,
  });
  const { data } = query;
  useEffect(() => {
    if (!data?.ratesReady) return;
    setHistory((h) => (h.at(-1)?.at === data.at ? h : [...h, data].slice(-maxSamples)));
  }, [data]);
  return { latest: data, history, error: query.error };
}
