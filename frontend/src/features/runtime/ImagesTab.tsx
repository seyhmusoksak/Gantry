import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Download, LoaderCircle, SearchX, Sparkles, Trash2 } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { ConfirmDialog } from "@/components/confirm-dialog";
import { IconAction } from "@/components/actions";
import { Notice } from "@/components/notice";
import { Empty, Panel } from "@/components/panel";
import { SearchInput } from "@/components/search-input";
import { Segmented } from "@/components/segmented";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { HoverCard } from "@/components/ui/hover-card";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { api, type ImageStore, type NodeImage } from "@/lib/api";
import { bytes, dateTime, plural } from "@/lib/format";
import { keys, useImages } from "@/lib/queries";

const about: Record<ImageStore, string> = {
  kubernetes: "Images used by pods. Deleted images are pulled again when required.",
  system: "Images pulled by Talos for the kubelet, etcd and upgrades.",
};
const removable = (i: NodeImage) => i.usedBy.length === 0 && !i.pinned;
const label = (i: NodeImage) => i.names[0] ?? i.digest.slice(0, 19);
const total = (list: NodeImage[]) => bytes(list.reduce((n, i) => n + i.size, 0));

export function ImagesTab({ clusterId, node }: { clusterId: string; node: string }) {
  const [store, setStore] = useState<ImageStore>("kubernetes");
  const { data, error } = useImages(clusterId, node, store);
  const [filter, setFilter] = useState("");
  const [selected, setSelected] = useState<string[]>([]);
  const [removing, setRemoving] = useState<NodeImage[] | null>(null);
  const [pulling, setPulling] = useState(false);

  const needle = filter.trim().toLowerCase();
  const visible = (data ?? []).filter((i) => [...i.names, i.digest, ...i.usedBy].some((t) => t.toLowerCase().includes(needle)));
  const unused = (data ?? []).filter(removable);
  const chosen = (data ?? []).filter((i) => selected.includes(i.digest));
  const toggle = (digest: string, on: boolean) => setSelected((s) => (on ? [...s, digest] : s.filter((d) => d !== digest)));

  return (
    <div className="grid grid-cols-1 gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <Segmented value={store} onChange={(s) => { setStore(s); setSelected([]); }} options={[{ value: "kubernetes", label: "Kubernetes" }, { value: "system", label: "System" }]} label="Image store" />
        <SearchInput value={filter} onChange={setFilter} label="Search images and pods" className="max-w-56" />
        <div className="ml-auto flex gap-2">
          {chosen.length > 0
            ? <Button size="sm" variant="destructive" onClick={() => setRemoving(chosen)}><Trash2 /> Delete selected ({chosen.length})</Button>
            : unused.length > 0 && <Button size="sm" variant="secondary" onClick={() => setRemoving(unused)}><Sparkles /> Delete unused <span className="text-muted-foreground font-normal">{total(unused)}</span></Button>}
          <Button size="sm" variant="secondary" onClick={() => setPulling(true)}><Download /> Pull image</Button>
        </div>
      </div>
      <p className="text-muted-foreground text-[13px]">{about[store]}{data && ` ${plural(data.length, "image")}, ${total(data)} in total.`}</p>
      <Panel flush>
        {error && !data && <Empty title="Images are unavailable">{error.message}</Empty>}
        {!data && !error && <Skeleton className="h-40" />}
        {data && visible.length === 0 && <Empty icon={SearchX} title={needle ? "No matching images" : "No images in this store"} />}
        {visible.length > 0 && (
          <Table className="table-fixed">
            <TableHeader><TableRow><TableHead className="w-11 pl-4" /><TableHead>Image</TableHead><TableHead className="w-24 text-right">Size</TableHead><TableHead className="w-44 pl-6">Used by</TableHead><TableHead className="w-14 pr-4" /></TableRow></TableHeader>
            <TableBody>
              {visible.map((i) => (
                <TableRow key={i.digest}>
                  <TableCell className="pl-4"><Checkbox aria-label={`Select ${label(i)}`} checked={selected.includes(i.digest)} onCheckedChange={(v) => toggle(i.digest, v === true)} /></TableCell>
                  <TableCell className="py-2">
                    {(i.names.length ? i.names : [i.digest]).map((n) => <span key={n} className="selectable block truncate font-mono text-xs" title={n}>{n}</span>)}
                    <span className="text-muted-foreground block truncate text-xs" title={i.digest}>{i.digest.slice(7, 19)}, pulled {dateTime(i.createdAt)}</span>
                  </TableCell>
                  <TableCell className="text-right tabular-nums">{bytes(i.size)}</TableCell>
                  <TableCell className="truncate pl-6 text-[13px]"><Usage image={i} /></TableCell>
                  <TableCell className="py-1 pr-4 text-right"><IconAction icon={Trash2} label={`Delete ${label(i)}`} onClick={() => setRemoving([i])} /></TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </Panel>
      {removing && <RemoveImages clusterId={clusterId} node={node} store={store} images={removing} onClose={() => setRemoving(null)} />}
      {pulling && <PullImage clusterId={clusterId} node={node} store={store} onClose={() => setPulling(false)} />}
    </div>
  );
}

const users = (images: NodeImage[]) => {
  const names = [...new Set(images.flatMap((i) => (i.usedBy.length ? i.usedBy : ["the container runtime"])).map((n) => n.split("/").pop() ?? n))];
  return names.length > 3 ? `${names.slice(0, 2).join(", ")} and ${names.length - 2} more` : names.join(", ");
};

function Usage({ image: { usedBy, pinned } }: { image: NodeImage }) {
  if (usedBy.length === 0) return <span className="text-muted-foreground">{pinned ? "Container runtime" : "Unused"}</span>;
  return (
    <HoverCard side="left" content={<ul className="selectable grid max-h-64 gap-1 overflow-y-auto">{usedBy.map((u) => <li key={u} className="break-all">{u}</li>)}</ul>}>
      <button className="decoration-muted-foreground/60 max-w-full truncate underline decoration-dotted underline-offset-4">{usedBy.length === 1 ? usedBy[0]?.split("/").pop() : `${usedBy.length} pods`}</button>
    </HoverCard>
  );
}

function RemoveImages({ clusterId, node, store, images, onClose }: { clusterId: string; node: string; store: ImageStore; images: NodeImage[]; onClose: () => void }) {
  const client = useQueryClient();
  const used = images.filter((i) => !removable(i));
  const run = useMutation({
    mutationFn: () => api.removeImages(clusterId, node, store, images.map((i) => i.digest), used.length > 0),
    onSuccess: (r) => { toast.success(`Images deleted: ${r.removed}`, { description: `Approximately ${bytes(r.freed)} reclaimed` }); onClose(); },
    onSettled: () => client.invalidateQueries({ queryKey: keys.images(clusterId, node, store) }),
  });
  const [only] = images;
  return (
    <ConfirmDialog title={images.length === 1 && only ? `Delete ${label(only)}?` : `Delete ${images.length} images?`} description={`Reclaims approximately ${total(images)} on this node.${used.length ? "" : images.length === 1 ? " The image is not in use." : " None of the images are in use."}`}
      button={run.isPending ? "Deleting…" : used.length ? "Delete anyway" : "Delete"} destructive disabled={run.isPending} error={run.error} onConfirm={() => run.mutate()} onClose={onClose}>
      {images.length > 1 && <ul className="selectable max-h-52 overflow-y-auto bg-well rounded-lg p-3 font-mono text-xs leading-5">{images.map((i) => <li key={i.digest} className="truncate" title={label(i)}>{label(i)}</li>)}</ul>}
      {used.length > 0 && (
        <Notice tone="warn">
          <p>{store === "system" ? `In use by ${users(used)}. The running service is not affected. The image is pulled again when the service or the node restarts.` : `In use by ${users(used)}. Running pods are not affected. The image is pulled again when the pod is recreated.`}</p>
          <p className="text-muted-foreground">If the registry is unreachable at that time, the {store === "system" ? "service" : "pod"} cannot start.</p>
        </Notice>
      )}
    </ConfirmDialog>
  );
}

function PullImage({ clusterId, node, store, onClose }: { clusterId: string; node: string; store: ImageStore; onClose: () => void }) {
  const client = useQueryClient();
  const [image, setImage] = useState("");
  // The download continues when the dialog closes; the result arrives as a notification.
  const run = useMutation({
    mutationFn: () => api.pullImage(clusterId, node, store, image.trim()),
    onSuccess: () => { toast.success(`${image.trim()} pulled`); onClose(); },
    onError: (e) => toast.error(`${image.trim()} could not be pulled`, { description: e.message }),
    onSettled: () => client.invalidateQueries({ queryKey: keys.images(clusterId, node, store) }),
  });
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader><DialogTitle>Pull image</DialogTitle><DialogDescription>{store === "kubernetes" ? "Pulls the image to this node in advance, so that pods start without delay." : "Pulls the image to the Talos system store."}</DialogDescription></DialogHeader>
        <form className="grid gap-4" onSubmit={(e) => { e.preventDefault(); if (image.trim() && !run.isPending) run.mutate(); }}>
          <Input autoFocus value={image} onChange={(e) => setImage(e.target.value)} disabled={run.isPending} aria-label="Image reference" placeholder="nginx:1.29 or ghcr.io/company/app:v1" className="font-mono text-xs!" />
          {run.error && <Notice tone="bad">{run.error.message}</Notice>}
          <DialogFooter>
            <Button type="submit" disabled={!image.trim() || run.isPending}>{run.isPending ? <LoaderCircle className="animate-spin" /> : <Download />} {run.isPending ? "Pulling…" : "Pull"}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
