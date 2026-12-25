import { useMutation, useQueryClient } from "@tanstack/react-query";
import { CircleAlert, Database, DatabaseBackup, FileSliders, FolderOpen, History, Loader2, Trash2 } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { ActionContext, IconAction, type Action } from "@/components/actions";
import { useConfirm } from "@/components/confirm";
import { Empty, Panel } from "@/components/panel";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { JobPanel } from "@/features/jobs/JobPanel";
import { api, type Backup } from "@/lib/api";
import { bytes, dateTime } from "@/lib/format";
import { keys, useBackups, useJob } from "@/lib/queries";
import { RestoreDialog } from "./RestoreDialog";

const kinds: Record<string, string> = { etcd: "etcd", config: "Machine configuration" };

export function BackupsTab({ clusterId }: { clusterId: string }) {
  const client = useQueryClient();
  const confirm = useConfirm();
  const { data, error } = useBackups(clusterId);
  const job = useJob(clusterId);
  const busy = job?.state === "running";
  const [restoring, setRestoring] = useState<Backup | null>(null);
  const refresh = () => client.invalidateQueries({ queryKey: keys.backups(clusterId) });
  const create = useMutation({
    mutationFn: () => api.createBackup(clusterId),
    onSuccess: (b) => { toast.success("etcd backup created and verified", { description: bytes(b.size) }); void refresh(); },
    onError: (e) => toast.error("The backup could not be created", { description: e.message }),
  });
  const reveal = (b: Backup) => void api.revealBackup(clusterId, b.id).catch((e: Error) => toast.error("The file could not be shown", { description: e.message }));
  const remove = (b: Backup) => confirm({
    title: "Delete this backup?", button: "Delete", destructive: true, description: `The ${kinds[b.kind]?.toLowerCase() ?? b.kind} backup from ${dateTime(b.createdAt)} will be permanently deleted from this device.`,
    run: async () => { await api.deleteBackup(clusterId, b.id); void refresh(); },
  });

  return (
    <div className="grid grid-cols-1 gap-3">
      {job?.area === "backups" && <div className="mb-3"><JobPanel job={job} /></div>}
      <Panel flush title="Local backups" note={data && data.length > 0 && bytes(data.reduce((n, b) => n + b.size, 0))}
        action={<Button size="sm" disabled={create.isPending || busy} onClick={() => create.mutate()}>{create.isPending ? <Loader2 className="animate-spin" /> : <DatabaseBackup />} Create etcd backup</Button>}>
        {error && <Empty icon={CircleAlert} tone="bad" title="Backups are unavailable">{error.message}</Empty>}
        {data?.length === 0 && <Empty icon={DatabaseBackup} title="No backups">A backup is created automatically before every upgrade and configuration change.</Empty>}
        {data && data.length > 0 && (
          <Table>
            <TableHeader><TableRow><TableHead className="pl-4">Created</TableHead><TableHead>Type</TableHead><TableHead>Node</TableHead><TableHead className="text-right">Size</TableHead><TableHead className="w-32" /></TableRow></TableHeader>
            <TableBody>
              {data.map((b) => {
                const Icon = b.kind === "etcd" ? Database : FileSliders;
                const actions: Action[] = [...(b.kind === "etcd" && !busy ? [{ icon: History, label: "Restore from this backup", onSelect: () => setRestoring(b) }] : []), { icon: FolderOpen, label: "Show in file manager", onSelect: () => reveal(b) }, { icon: Trash2, label: "Delete backup", destructive: true, onSelect: () => remove(b) }];
                return (
                  <ActionContext key={b.id} label={dateTime(b.createdAt)} actions={actions}>
                    <TableRow>
                      <TableCell className="pl-4 font-medium tabular-nums">{dateTime(b.createdAt)}</TableCell>
                      <TableCell><span className="flex items-center gap-2"><Icon className="text-muted-foreground size-4" />{kinds[b.kind] ?? b.kind}</span></TableCell>
                      <TableCell className="text-muted-foreground">{b.node}</TableCell>
                      <TableCell className="text-right tabular-nums">{bytes(b.size)}</TableCell>
                      <TableCell className="py-1 pr-3"><span className="flex justify-end">{actions.map((a) => <IconAction key={a.label} icon={a.icon} label={a.label} onClick={a.onSelect} />)}</span></TableCell>
                    </TableRow>
                  </ActionContext>
                );
              })}
            </TableBody>
          </Table>
        )}
      </Panel>
      <p className="text-muted-foreground max-w-[75ch] text-[13px] text-pretty">Backups contain cluster secrets. Store and share them accordingly.</p>
      {restoring && <RestoreDialog clusterId={clusterId} backup={restoring} onClose={() => setRestoring(null)} />}
    </div>
  );
}
