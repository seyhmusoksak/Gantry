import { ChevronRight, FileKey2, FolderOpen, Loader2, Plus } from "lucide-react";
import { useState } from "react";
import { Notice } from "@/components/notice";
import type { Icon } from "@/components/panel";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api } from "@/lib/api";
import { useAddCluster } from "./useAddCluster";

const defaultConfig = "~/.talos/config";

/** The ways to add a cluster; used both on first launch and in the "Add cluster" dialog. */
export function ClusterSources({ onAdded }: { onAdded?: () => void }) {
  const [path, setPath] = useState("");
  const add = useAddCluster(onAdded);
  return (
    <div className="grid gap-4">
      <div className="grid gap-2">
        <Source icon={FileKey2} title="Default talosconfig" detail={defaultConfig} disabled={add.isPending} onClick={() => add.mutate(() => api.importPath(defaultConfig))} />
        <Source icon={FolderOpen} title="Choose a file" detail="A talosconfig stored elsewhere" disabled={add.isPending} onClick={() => add.mutate(api.pickTalosconfig)} />
      </div>
      <form className="flex gap-2" onSubmit={(e) => { e.preventDefault(); add.mutate(() => api.importPath(path)); }}>
        <Input value={path} onChange={(e) => setPath(e.target.value)} placeholder="Or enter a path" aria-label="File or directory path" />
        <Button type="submit" variant="secondary" disabled={!path.trim() || add.isPending}>
          {add.isPending ? <Loader2 className="animate-spin" /> : <Plus />} Add
        </Button>
      </form>
      {add.error && <Notice tone="bad">{add.error.message}</Notice>}
    </div>
  );
}

function Source({ icon: Icon, title, detail, ...props }: { icon: Icon; title: string; detail: string; disabled: boolean; onClick: () => void }) {
  return (
    <button {...props} className="bg-secondary hover:bg-[color-mix(in_oklch,var(--secondary),var(--foreground)_9%)] flex items-center gap-3 rounded-lg p-3 text-left transition-colors disabled:opacity-50">
      <Icon className="text-brand mx-1 size-5 shrink-0" />
      <span>
        <span className="block text-[13px] font-medium">{title}</span>
        <span className="text-muted-foreground block text-xs">{detail}</span>
      </span>
      <ChevronRight className="text-muted-foreground ml-auto size-4" />
    </button>
  );
}
