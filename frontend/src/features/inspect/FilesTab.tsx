import { Copy, CornerLeftUp, File as FileIcon, FileX, Folder, FolderOpen, FolderSymlink, RotateCw } from "lucide-react";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { Notice } from "@/components/notice";
import { Empty, Panel } from "@/components/panel";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { FileView } from "@/lib/api";
import { bytes, dateTime } from "@/lib/format";
import { useFiles } from "@/lib/queries";
import { copyText } from "@/lib/platform";

const shortcuts = ["/", "/etc", "/var", "/var/log", "/etc/kubernetes", "/etc/cni", "/proc"];
const join = (dir: string, name: string) => `${dir === "/" ? "" : dir}/${name}`;
const parent = (path: string) => path.slice(0, path.lastIndexOf("/")) || "/";

export function FilesTab({ clusterId, node }: { clusterId: string; node: string }) {
  const [path, setPath] = useState("/");
  const [draft, setDraft] = useState("/");
  const { data, error, isFetching, refetch } = useFiles(clusterId, node, path);
  const open = (p: string) => { setPath(p); setDraft(p); };
  // If a symbolic link was followed, the box shows the real path.
  useEffect(() => { if (data) setDraft(data.path); }, [data]);

  return (
    <div className="grid grid-cols-1 gap-3">
      <form className="flex items-center gap-2" onSubmit={(e) => { e.preventDefault(); open(draft.trim() || "/"); }}>
        <Button type="button" size="icon-sm" variant="secondary" aria-label="Parent directory" disabled={path === "/"} onClick={() => open(parent(data?.path ?? path))}><CornerLeftUp /></Button>
        <Input value={draft} onChange={(e) => setDraft(e.target.value)} aria-label="Path" className="h-8 font-mono text-xs!" />
        <Button type="button" size="icon-sm" variant="secondary" aria-label="Refresh" disabled={isFetching} onClick={() => void refetch()}><RotateCw className={isFetching ? "animate-spin" : ""} /></Button>
      </form>
      <div className="flex flex-wrap gap-1">{shortcuts.map((s) => <Button key={s} size="xs" variant="ghost" className="text-muted-foreground font-mono" onClick={() => open(s)}>{s}</Button>)}</div>
      {error ? <Panel><Empty icon={FileX} title="The path could not be opened">{error.message}</Empty></Panel>
        : !data ? <Skeleton className="h-64" />
        : data.dir ? <Listing view={data} onOpen={open} /> : <Preview view={data} />}
    </div>
  );
}

function Listing({ view, onOpen }: { view: FileView; onOpen: (path: string) => void }) {
  if (view.entries.length === 0) return <Panel><Empty icon={FolderOpen} title="This directory is empty" /></Panel>;
  return (
    <Panel flush className="overflow-hidden">
      <Table className="table-fixed">
        <TableHeader><TableRow><TableHead className="pl-4">Name</TableHead><TableHead className="w-24 text-right">Size</TableHead><TableHead className="w-32 pl-6">Permissions</TableHead><TableHead className="w-44 pr-4 text-right">Modified</TableHead></TableRow></TableHeader>
        <TableBody>
          {view.entries.map((f) => {
            const Icon = f.dir ? Folder : f.link ? FolderSymlink : FileIcon;
            return (
              <TableRow key={f.name}>
                <TableCell className="p-0">
                  <button type="button" className="flex w-full items-center gap-2 py-1.5 pl-4 text-left" onClick={() => onOpen(join(view.path, f.name))}>
                    <Icon aria-hidden className={f.dir ? "text-chart-1 size-4 shrink-0" : "text-muted-foreground size-4 shrink-0"} />
                    <span className="truncate">{f.name}{f.link && <span className="text-muted-foreground"> → {f.link}</span>}</span>
                  </button>
                </TableCell>
                <TableCell className="text-muted-foreground py-1.5 text-right tabular-nums">{!f.dir && !f.link && bytes(f.size)}</TableCell>
                <TableCell className="text-muted-foreground py-1.5 pl-6 font-mono text-xs">{f.mode}</TableCell>
                <TableCell className="text-muted-foreground py-1.5 pr-4 text-right text-xs">{dateTime(f.modified)}</TableCell>
              </TableRow>
            );
          })}
        </TableBody>
      </Table>
    </Panel>
  );
}

function Preview({ view }: { view: FileView }) {
  if (view.binary) return <Panel><Empty icon={FileX} title="Binary file">The contents of binary files cannot be displayed.</Empty></Panel>;
  const copy = () => copyText(view.content).then(() => toast.success("File contents copied"), () => toast.error("The contents could not be copied"));
  return (
    <Panel title={view.path.split("/").pop()} flush action={<Button size="sm" variant="secondary" onClick={copy}><Copy /> Copy</Button>}>
      {view.truncated && <Notice tone="warn" className="rounded-none">Only the first 1 MB of this file is shown.</Notice>}
      {view.content ? <pre className="selectable max-h-[60vh] overflow-auto p-4 font-mono text-xs leading-5">{view.content}</pre> : <Empty title="This file is empty" />}
    </Panel>
  );
}
