import { Events } from "@wailsio/runtime";
import { useEffect, useState } from "react";
import { LogEnded, LogLines } from "../../../bindings/events";
import { api } from "@/lib/api";

const maxLines = 5_000;
export interface LogLine { id: number; text: string }

export function useLogStream(clusterId: string, node: string, service: string, attempt: number) {
  const [lines, setLines] = useState<LogLine[]>([]);
  const [ended, setEnded] = useState<string | null>(null);

  useEffect(() => {
    if (!node || !service) return;
    const stream = crypto.randomUUID();
    let next = 0;
    setLines([]);
    setEnded(null);
    const offLines = Events.On(LogLines, ({ data }) => {
      if (data.streamId !== stream) return;
      const added = (data.lines ?? []).map((text) => ({ id: next++, text }));
      setLines((old) => [...old, ...added].slice(-maxLines));
    });
    const offEnded = Events.On(LogEnded, ({ data }) => {
      if (data.streamId === stream) setEnded(data.error || "The stream ended");
    });
    api.startLog(stream, clusterId, node, service).catch((e: Error) => setEnded(e.message));
    return () => {
      offLines();
      offEnded();
      void api.stopLog(stream).catch(() => {});
    };
  }, [clusterId, node, service, attempt]);

  return { lines, ended };
}
