import { Events } from "@wailsio/runtime";
import { useEffect, useState } from "react";
import { NodeEvents, NodeEventState } from "../../../bindings/events";
import { api, type NodeEvent } from "@/lib/api";

const maxEvents = 3_000;

/** Events arrive sorted from newest to oldest. lost: the nodes that are currently disconnected, and why. */
export function useNodeEvents(clusterId: string, nodes: string[]) {
  const [events, setEvents] = useState<NodeEvent[]>([]);
  const [lost, setLost] = useState<Record<string, string>>({});
  const [error, setError] = useState<string | null>(null);
  const targets = nodes.toSorted().join(","); // The stream must not restart when only the order of the nodes changes.

  useEffect(() => {
    if (!targets) return;
    const stream = crypto.randomUUID();
    setEvents([]);
    setLost({});
    setError(null);
    const offEvents = Events.On(NodeEvents, ({ data }) => {
      if (data.streamId !== stream) return;
      // Identifiers increase over time, so the order is right even when the histories of several nodes are
      // interleaved.
      setEvents((old) => [...((data.events ?? []) as NodeEvent[]), ...old].sort((a, b) => (a.id < b.id ? 1 : a.id > b.id ? -1 : 0)).slice(0, maxEvents));
    });
    const offState = Events.On(NodeEventState, ({ data }) => {
      if (data.streamId !== stream) return;
      setLost(({ [data.node]: _, ...rest }) => (data.error ? { ...rest, [data.node]: data.error } : rest));
    });
    api.watchEvents(stream, clusterId, targets.split(",")).catch((e: Error) => setError(e.message));
    return () => { offEvents(); offState(); void api.stopEvents(stream).catch(() => {}); };
  }, [clusterId, targets]);

  return { events, lost, error };
}
