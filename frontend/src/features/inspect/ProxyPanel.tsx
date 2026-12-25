import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Pencil } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { Notice } from "@/components/notice";
import { Panel } from "@/components/panel";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Skeleton } from "@/components/ui/skeleton";
import { api, type NodeProxy } from "@/lib/api";
import { keys, useOverview, useProxy } from "@/lib/queries";

const hidePassword = (url: string) => url.replace(/\/\/([^:@/]*):[^@]*@/, "//$1:•••@");

export function ProxyPanel({ clusterId, node }: { clusterId: string; node: string }) {
  const { data, error } = useProxy(clusterId, node);
  const [editing, setEditing] = useState(false);
  const p = data?.proxy;
  return (
    <Panel title="Proxy" action={data && <Button size="sm" variant="secondary" onClick={() => setEditing(true)}><Pencil /> {p?.http || p?.https ? "Edit" : "Configure proxy"}</Button>}>
      {error && !data ? <p className="text-muted-foreground selectable text-[13px]">The proxy configuration is unavailable: {error.message}</p>
        : !p ? <Skeleton className="h-5 w-64" />
        : !p.http && !p.https ? <p className="text-muted-foreground text-[13px]">Not configured. The node connects directly.</p>
        : (
          <dl className="selectable grid grid-cols-[auto_1fr] gap-x-6 gap-y-1 text-[13px]">
            {([["HTTP", hidePassword(p.http)], ["HTTPS", hidePassword(p.https)], ["Exceptions", p.noProxy.replaceAll(",", ", ")]] as const).map(([k, v]) => v && <div key={k} className="contents"><dt className="text-muted-foreground">{k}</dt><dd className="font-mono text-xs leading-5 break-all">{v}</dd></div>)}
          </dl>
        )}
      {editing && data && <ProxyDialog clusterId={clusterId} node={node} current={data} onClose={() => setEditing(false)} />}
    </Panel>
  );
}

function ProxyDialog({ clusterId, node, current, onClose }: { clusterId: string; node: string; current: NodeProxy; onClose: () => void }) {
  const client = useQueryClient();
  const { data: overview } = useOverview(clusterId);
  const [http, setHttp] = useState(current.proxy.http);
  const [https, setHttps] = useState(current.proxy.https);
  const [noProxy, setNoProxy] = useState(current.proxy.noProxy || current.suggested);
  const [all, setAll] = useState(false);
  const others = (overview?.nodes ?? []).map((n) => n.address).filter((a) => a !== node);
  const nodes = all ? [node, ...others] : [node];
  const empty = !http.trim() && !https.trim();
  const save = useMutation({
    mutationFn: () => api.setProxy(clusterId, nodes, { http, https, noProxy }),
    onSuccess: () => { toast.success(empty ? "Proxy removed" : "Proxy applied", { description: "Reboot the node for the change to apply to image pulls" }); onClose(); },
    onSettled: () => client.invalidateQueries({ queryKey: keys.proxies(clusterId) }),
  });
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader><DialogTitle>Node proxy</DialogTitle><DialogDescription>The proxy used for image pulls and outbound connections. It is written to the machine configuration after the current configuration is backed up. Services use the new value after the node reboots.</DialogDescription></DialogHeader>
        <form className="grid gap-4" onSubmit={(e) => { e.preventDefault(); if (!save.isPending) save.mutate(); }}>
          <Field label="HTTP proxy" value={http} onChange={setHttp} placeholder="http://10.0.0.5:3128" />
          <Field label="HTTPS proxy" value={https} onChange={setHttps} placeholder="http://10.0.0.5:3128" />
          <label className="grid gap-1.5 text-[13px]">
            <span className="flex items-center justify-between font-medium">Bypass proxy for {noProxy !== current.suggested && <button type="button" className="text-muted-foreground hover:text-foreground text-xs font-normal underline" onClick={() => setNoProxy(current.suggested)}>Use recommended</button>}</span>
            <textarea value={noProxy} onChange={(e) => setNoProxy(e.target.value)} rows={4} spellCheck={false} className="bg-well focus-visible:ring-ring/50 rounded-md px-3 shadow-[inset_0_0_0_1px_var(--input)] py-2 font-mono text-xs leading-5 outline-none focus-visible:ring-[3px]" />
            <span className="text-muted-foreground text-xs">The recommended value covers the cluster networks and node addresses. Nodes cannot reach each other if this traffic is sent to the proxy.</span>
          </label>
          {others.length > 0 && <label className="flex items-center justify-between gap-2 text-[13px] font-medium">Also apply to {others.length} other node{others.length === 1 ? "" : "s"} <Switch checked={all} onCheckedChange={setAll} /></label>}
          {save.error && <Notice tone="bad">{save.error.message}</Notice>}
          <DialogFooter><Button type="submit" disabled={save.isPending}>{save.isPending ? "Applying…" : empty ? "Remove proxy" : "Apply"}</Button></DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

function Field({ label, value, onChange, placeholder }: { label: string; value: string; onChange: (v: string) => void; placeholder: string }) {
  return <label className="grid gap-1.5 text-[13px] font-medium">{label}<Input value={value} onChange={(e) => onChange(e.target.value)} placeholder={placeholder} spellCheck={false} className="h-8 font-mono text-xs! font-normal" /></label>;
}
