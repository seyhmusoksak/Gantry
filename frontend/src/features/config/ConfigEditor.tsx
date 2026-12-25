import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CircleAlert, Loader2, RotateCw, SearchCheck, Undo2 } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { Notice } from "@/components/notice";
import { Empty, Panel } from "@/components/panel";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Switch } from "@/components/ui/switch";
import { Skeleton } from "@/components/ui/skeleton";
import { api, type ApplyWhen, type ConfigChange } from "@/lib/api";
import { refreshCluster } from "@/lib/queries";
import { YamlEditor } from "./YamlEditor";

export default function ConfigEditor({ clusterId, node, controlPlane }: { clusterId: string; node: string; controlPlane: boolean }) {
  const [draft, setDraft] = useState<string | null>(null);
  const [change, setChange] = useState<ConfigChange | null>(null);
  const [secrets, setSecrets] = useState(false);
  const [version, setVersion] = useState(0); // recreates the editor
  // It is not refreshed automatically, so the text does not change while the user is typing.
  const config = useQuery({
    queryKey: ["config", clusterId, node], queryFn: () => api.machineConfig(clusterId, node),
    gcTime: 0, staleTime: Infinity, refetchOnWindowFocus: false, refetchOnReconnect: false,
  });
  const reload = async () => {
    await config.refetch();
    setDraft(null);
    preview.reset();
    setVersion((v) => v + 1);
  };
  const preview = useMutation({
    mutationFn: (text: string) => api.previewConfig(clusterId, node, text),
    onSuccess: setChange,
  });
  const edit = (text: string) => {
    setDraft(text);
    if (preview.isError) preview.reset(); // The old error does not apply to the corrected text.
  };

  if (config.error) return <Panel><Empty icon={CircleAlert} tone="bad" title="The machine configuration is unavailable">{config.error.message}</Empty></Panel>;
  if (!config.data) return <Skeleton className="h-full" />;
  const dirty = draft !== null && draft !== config.data.content;

  return (
    <div className="flex h-full flex-col gap-3">
      <div className="flex items-center gap-4">
        <p className="text-muted-foreground min-w-0 flex-1 text-[13px] text-pretty">Validate checks the change with Talos without applying it.</p>
        <label className="text-muted-foreground flex items-center gap-2 text-[13px]">Show secrets <Switch checked={secrets} onCheckedChange={setSecrets} /></label>
        <Button size="sm" variant="secondary" disabled={config.isFetching} onClick={() => void reload()}>{dirty ? <><Undo2 /> Discard changes</> : <><RotateCw /> Reload</>}</Button>
        <Button size="sm" disabled={!dirty || preview.isPending} onClick={() => draft && preview.mutate(draft)}>{preview.isPending ? <Loader2 className="animate-spin" /> : <SearchCheck />} Validate</Button>
      </div>
      {preview.error && <Notice tone="bad" className="whitespace-pre-wrap">{preview.error.message}</Notice>}
      <div data-secrets={secrets ? "shown" : "hidden"} className="bg-well min-h-0 flex-1 overflow-hidden rounded-lg shadow-[inset_0_0_0_1px_var(--border)]"><YamlEditor key={`${version}-${config.data.revision}`} initial={config.data.content} onChange={edit} /></div>
      {change && draft && (
        <ApplyDialog clusterId={clusterId} node={node} controlPlane={controlPlane} draft={draft} revision={config.data.revision} change={change} onClose={() => setChange(null)} onApplied={() => { setChange(null); void reload(); }} />
      )}
    </div>
  );
}

function ApplyDialog({ clusterId, node, controlPlane, draft, revision, change, onClose, onApplied }: {
  clusterId: string; node: string; controlPlane: boolean; draft: string; revision: string; change: ConfigChange; onClose: () => void; onApplied: () => void;
}) {
  const client = useQueryClient();
  const apply = useMutation({
    mutationFn: (when: ApplyWhen) => api.applyConfig(clusterId, node, draft, revision, when),
    onSuccess: (_, when) => {
      toast.success(when === "now" ? "Configuration applied" : "Configuration saved. It takes effect on the next boot");
      void refreshCluster(client, clusterId);
      onApplied();
    },
  });
  return (
    <Dialog open onOpenChange={(o) => !o && !apply.isPending && onClose()}>
      <DialogContent className="sm:max-w-3xl">
        <DialogHeader>
          <DialogTitle>The configuration is valid</DialogTitle>
          <DialogDescription>The current configuration is saved to Backups before the change is applied. The node is not rebooted automatically.</DialogDescription>
        </DialogHeader>
        {controlPlane && (
          <Notice tone="warn">This is a control plane node. Applying the change restarts the Kubernetes API server, and kubectl may be disconnected for up to a minute.</Notice>
        )}
        {change.warnings.map((w) => <p key={w} className="text-warn selectable text-[13px]">{w}</p>)}
        <Diff text={change.details} />
        {apply.error && <Notice tone="bad">{apply.error.message}</Notice>}
        <DialogFooter>
          <Button variant="secondary" disabled={apply.isPending} onClick={onClose}>Continue editing</Button>
          <Button variant="secondary" disabled={apply.isPending} onClick={() => apply.mutate("next-boot")}>Apply on next boot</Button>
          <Button disabled={apply.isPending} onClick={() => apply.mutate("now")}>{apply.isPending && <Loader2 className="animate-spin" />} Apply now</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function Diff({ text }: { text: string }) {
  return (
    <pre className="bg-well selectable max-h-[50vh] overflow-auto rounded-lg p-3 font-mono text-xs">
      {text.split("\n").map((line, i) => (
        <div key={i} className={line.startsWith("+") ? "text-ok" : line.startsWith("-") ? "text-bad" : "text-muted-foreground"}>{line || " "}</div>
      ))}
    </pre>
  );
}
