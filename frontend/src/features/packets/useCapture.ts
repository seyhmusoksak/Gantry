import { Events } from "@wailsio/runtime";
import { useCallback, useEffect, useRef, useState } from "react";
import { CaptureEnded, CapturePackets } from "../../../bindings/events";
import { api, type CaptureRequest, type Packet } from "@/lib/api";

const maxShown = 2_000;

/** Keeps a single capture: the old one is deleted when a new one starts or the view closes. */
export function useCapture(clusterId: string, node: string) {
  const id = useRef<string | null>(null);
  const [packets, setPackets] = useState<Packet[]>([]);
  const [total, setTotal] = useState(0);
  const [state, setState] = useState<"idle" | "starting" | "running" | "stopped">("idle");
  const [error, setError] = useState<string | null>(null);

  const discard = useCallback(() => {
    if (id.current) void api.discardCapture(id.current).catch(() => {});
    id.current = null;
  }, []);

  useEffect(() => {
    const offPackets = Events.On(CapturePackets, ({ data }) => {
      const added = data.packets ?? [];
      if (data.captureId !== id.current || added.length === 0) return;
      setPackets((old) => [...old, ...added].slice(-maxShown));
      setTotal((added.at(-1)?.index ?? 0) + 1);
    });
    const offEnded = Events.On(CaptureEnded, ({ data }) => {
      if (data.captureId !== id.current) return;
      setState("stopped");
      setError(data.error || null);
    });
    return () => { offPackets(); offEnded(); discard(); };
  }, [discard]);

  const start = useCallback(async (request: CaptureRequest) => {
    discard();
    const next = crypto.randomUUID();
    id.current = next;
    setPackets([]);
    setTotal(0);
    setError(null);
    setState("starting");
    try {
      await api.startCapture(next, clusterId, node, request);
      if (id.current === next) setState((s) => (s === "starting" ? "running" : s));
      else void api.discardCapture(next).catch(() => {});
    } catch (e) {
      if (id.current !== next) return;
      id.current = null;
      setState("idle");
      setError((e as Error).message);
    }
  }, [clusterId, node, discard]);

  const stop = useCallback(() => { if (id.current) void api.stopCapture(id.current).catch(() => {}); }, []);
  return { id: id.current, packets, total, state, error, start, stop };
}
