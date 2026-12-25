import { CircleHelp, Server, ServerCog } from "lucide-react";
import type { ReactNode } from "react";
import type { Health, Node } from "@/lib/api";
import type { ClusterLink } from "@/lib/queries";
import { cn } from "@/lib/utils";

export type Tone = "ok" | "warn" | "bad" | "idle" | "busy" | "info";

const colors: Record<Tone, string> = { ok: "text-ok", warn: "text-warn", bad: "text-bad", idle: "text-muted-foreground", busy: "text-brand", info: "text-info" };

// Each state has its own shape so that color-blind people can tell them apart: solid, split, broken, hollow.
const shapes: Record<Tone, ReactNode> = {
  ok: <rect x="1.5" y="1" width="5" height="14" rx="1.6" fill="currentColor" />,
  info: <rect x="1.5" y="1" width="5" height="14" rx="1.6" fill="currentColor" />,
  warn: <><rect x="1.5" y="1" width="5" height="8" rx="1.4" fill="currentColor" /><rect x="1.5" y="11" width="5" height="4" rx="1.4" fill="currentColor" /></>,
  bad: <><path d="M.4 2.4C.4 1.6 1 1 1.8 1h2.4c.8 0 1.4.6 1.4 1.4v3.8L.4 8.8z" fill="currentColor" /><path d="M7.6 13.6c0 .8-.6 1.4-1.4 1.4H3.8c-.8 0-1.4-.6-1.4-1.4V9.8l5.2-2.6z" fill="currentColor" /></>,
  idle: <rect x="2.2" y="1.7" width="3.6" height="12.6" rx="1.2" fill="none" stroke="currentColor" strokeWidth="1.3" />,
  busy: <><rect x="1.5" y="1" width="5" height="14" rx="1.6" fill="currentColor" opacity=".25" /><rect x="1.5" y="1" width="5" height="6" rx="1.6" fill="currentColor"><animate attributeName="y" values="1;9;1" dur="1.4s" repeatCount="indefinite" /></rect></>,
};

/** The status lamp on a server. */
export function Lamp({ tone, className }: { tone: Tone; className?: string }) {
  return <svg viewBox="0 0 8 16" aria-hidden className={cn("h-3.5 w-[7px] shrink-0", colors[tone], className)}>{shapes[tone]}</svg>;
}

/** The lamp and the name of the state. The text is not colored when all is well, so the eye only stops at problems. */
export function Status({ tone, children, className }: { tone: Tone; children: ReactNode; className?: string }) {
  return (
    <span className={cn("inline-flex items-center gap-2 whitespace-nowrap", (tone === "warn" || tone === "bad") && cn("font-medium", colors[tone]), tone === "idle" && "text-muted-foreground", className)}>
      <Lamp tone={tone} />{children}
    </span>
  );
}

export const healthTone = (h?: Health): Tone =>
  h === "healthy" ? "ok" : h === "warning" ? "warn" : h === "critical" || h === "unreachable" ? "bad" : "idle";

const healthLabel = (h?: Health) =>
  ({ healthy: "Healthy", warning: "Warning", critical: "Critical", unreachable: "Unreachable", "": "Unknown" })[h ?? ""];

/** The state of a cluster in lists: not connected, connecting, or its health. */
export function linkStatus({ connected, data, error }: ClusterLink): { tone: Tone; label: string } {
  if (!connected) return { tone: "idle", label: "Not connected" };
  if (data) return { tone: healthTone(data.health), label: healthLabel(data.health) };
  return error ? { tone: "bad", label: "Connection failed" } : { tone: "busy", label: "Connecting" };
}

export function nodeStatus(n: Node): { tone: Tone; label: string } {
  if (!n.reachable) return { tone: "bad", label: "Unreachable" };
  if (n.stage !== "running") return { tone: n.stage === "maintenance" ? "warn" : "busy", label: stageLabels[n.stage] ?? n.stage };
  if (!n.ready || n.kubeReady === false) return { tone: "warn", label: "Not ready" };
  if (n.unschedulable) return { tone: "warn", label: "Cordoned" };
  return { tone: "ok", label: "Ready" };
}

const stageLabels: Record<string, string> = {
  booting: "Booting",
  installing: "Installing",
  maintenance: "Maintenance",
  rebooting: "Rebooting",
  shutting_down: "Shutting down",
  resetting: "Resetting",
  upgrading: "Upgrading",
};

export const roleLabel = (r: string) => (r === "controlplane" ? "Control plane" : r === "worker" ? "Worker" : "Unknown");

export function RoleIcon({ role, className }: { role: string; className?: string }) {
  const Icon = role === "controlplane" ? ServerCog : role === "worker" ? Server : CircleHelp;
  return <Icon aria-hidden className={cn("size-4 shrink-0", className)} />;
}
