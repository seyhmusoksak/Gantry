import { useQueryClient } from "@tanstack/react-query";
import { Play, RotateCw, ScrollText, Square } from "lucide-react";
import { toast } from "sonner";
import { ActionContext, ActionMenu, IconAction, type Action } from "@/components/actions";
import { useConfirm } from "@/components/confirm";
import { Empty, Panel } from "@/components/panel";
import { Status, type Tone } from "@/components/status";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useDock } from "@/features/dock/useDock";
import { api, type Service, type ServiceAction } from "@/lib/api";
import { refreshCluster, useServices } from "@/lib/queries";
import { serviceInfo } from "./service-info";

const labels: Record<ServiceAction, string> = { start: "Start", stop: "Stop", restart: "Restart" };
const actionIcons = { start: Play, stop: Square, restart: RotateCw };
const states: Record<string, string> = { Running: "Running", Finished: "Finished", Failed: "Failed", Waiting: "Waiting", Preparing: "Preparing", Skipped: "Skipped", Stopping: "Stopping" };

const tone = (s: Service): Tone =>
  s.state === "Failed" || s.healthy === false ? "bad" : s.state === "Running" ? "ok" : s.state === "Finished" || s.state === "Skipped" ? "idle" : "warn";

export function ServicesTable({ clusterId, node }: { clusterId: string; node: string }) {
  const { data, error } = useServices(clusterId, node);
  const client = useQueryClient();
  const confirm = useConfirm();
  const dock = useDock();

  const logs = (s: Service) => dock.open({ kind: "logs", title: s.id, detail: node, clusterId, node, source: s.id });
  const ask = (s: Service, action: ServiceAction) => confirm({
    title: `${labels[action]} ${s.id}?`, button: labels[action], destructive: action === "stop",
    description: action === "start" ? undefined : "Workloads that depend on this service may be briefly interrupted. Talos does not permit some services to be stopped.",
    run: async () => {
      await api.serviceAction(clusterId, node, s.id, action);
      toast.success(`${labels[action]} requested for ${s.id}`);
      void refreshCluster(client, clusterId);
    },
  });

  return (
    <Panel title="Services" flush>
      {error && !data && <Empty title="Services are unavailable">{error.message}</Empty>}
      {!data && !error && <Skeleton className="h-40" />}
      {data && (
        <Table>
          <TableHeader><TableRow><TableHead className="pl-4">Service</TableHead><TableHead>Status</TableHead><TableHead>Last event</TableHead><TableHead className="w-20 pr-4" /></TableRow></TableHeader>
          <TableBody>
            {data.map((s) => {
              const { icon: Icon, about } = serviceInfo(s.id);
              const actions: Action[] = [
                { icon: ScrollText, label: "View logs", onSelect: () => logs(s) },
                ...(s.state === "Running" ? (["restart", "stop"] as const) : (["start"] as const)).map((a) => ({ icon: actionIcons[a], label: labels[a], destructive: a === "stop", onSelect: () => ask(s, a) })),
              ];
              return (
                <ActionContext key={s.id} label={s.id} actions={actions}>
                  <TableRow>
                    <TableCell className="py-1.5 pl-4">
                      <span className="flex items-center gap-3">
                        <Icon aria-hidden className="text-muted-foreground size-4 shrink-0" />
                        <span><span className="block font-medium">{s.id}</span>{about && <span className="text-muted-foreground block text-xs">{about}</span>}</span>
                      </span>
                    </TableCell>
                    <TableCell><Status tone={tone(s)}>{s.state === "Running" && s.healthy === false ? "Unhealthy" : states[s.state] ?? s.state}</Status></TableCell>
                    <TableCell className="text-muted-foreground max-w-80 truncate text-xs" title={s.message}>{s.message}</TableCell>
                    <TableCell className="py-1 pr-4"><span className="flex justify-end gap-0.5"><IconAction icon={ScrollText} label={`View ${s.id} logs`} onClick={() => logs(s)} /><ActionMenu label={s.id} actions={actions.slice(1)} /></span></TableCell>
                  </TableRow>
                </ActionContext>
              );
            })}
          </TableBody>
        </Table>
      )}
    </Panel>
  );
}
