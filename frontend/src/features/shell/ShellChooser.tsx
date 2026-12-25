import { useQuery } from "@tanstack/react-query";
import { Bug, LoaderCircle, SquareTerminal } from "lucide-react";
import { useCallback, useState, type ReactNode } from "react";
import { useBubble } from "@/components/bubble";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useDock } from "@/features/dock/useDock";
import { api, type Container } from "@/lib/api";

const nodeImages = [
  { image: "alpine:3.22", about: "Minimal image. Install tools with apk" },
  { image: "nicolaka/netshoot", about: "Network tools, including tcpdump, dig and iperf" },
];
const debugImages = [
  { image: "busybox:1.37", about: "Minimal image with sh, ls, wget and nslookup" },
  { image: "nicolaka/netshoot", about: "Network tools, including tcpdump, dig and curl" },
];

export interface ShellTarget { clusterId: string; node: string; namespace: string; pod: string; container: Container }

/** Opens the bubble that asks for the shell at the clicked spot; the selected shell starts in the bottom panel. */
export function useShell() {
  const bubble = useBubble();
  const dock = useDock();
  const node = useCallback((clusterId: string, address: string, name: string, image: string) =>
    dock.open({ kind: "terminal", title: name, detail: image, request: { clusterId, node: address, nodeImage: image } }), [dock]);
  return {
    node,
    /** Talos's own dashboard; the panel opens at full height so that its tables and charts fit. */
    dashboard: (clusterId: string, name: string, nodes: string[]) =>
      dock.open({ kind: "terminal", title: `${name} dashboard`, detail: "talosctl dashboard", request: { clusterId, node: nodes[0] ?? "", dashboard: nodes } }, true),
    askNode: (clusterId: string, address: string, name: string) =>
      bubble("Node shell", (close) => <NodeShell onPick={(image) => { close(); node(clusterId, address, name, image); }} />),
    askPod: (t: ShellTarget) =>
      bubble("Container shell", (close) => (
        <PodShell target={t} onPick={(pick) => {
          close();
          dock.open({
            kind: "terminal", title: t.container.name, detail: `${t.pod}, ${pick.command || pick.debugImage}`,
            request: { clusterId: t.clusterId, node: t.node, pod: { namespace: t.namespace, pod: t.pod, container: t.container.name, command: pick.command ?? "", debugImage: pick.debugImage ?? "" } },
          });
        }} />
      )),
  };
}

function NodeShell({ onPick }: { onPick: (image: string) => void }) {
  return (
    <div className="grid gap-3">
      <div className="grid gap-1">
        <p className="font-semibold">Open a shell on the node</p>
        <p className="text-muted-foreground text-[13px] text-pretty">Runs a temporary privileged container as root with access to the node's network and processes. The node's file system is mounted at <code className="font-mono text-xs">/host</code>. The container is removed when the session ends.</p>
      </div>
      <Images images={nodeImages} onPick={onPick} />
    </div>
  );
}

function PodShell({ target: t, onPick }: { target: ShellTarget; onPick: (what: { command?: string; debugImage?: string }) => void }) {
  const shells = useQuery({ queryKey: ["shells", t.clusterId, t.node, t.container.runtimeId], queryFn: () => api.shells(t.clusterId, t.node, t.container.runtimeId), retry: false });
  const none = shells.data?.length === 0;
  const [debug, setDebug] = useState(false);
  return (
    <div className="grid gap-3">
      <p className="font-semibold break-words">Open a shell in {t.container.name}</p>
      {shells.isPending && <p className="text-muted-foreground flex items-center gap-2 text-[13px]"><LoaderCircle className="size-4 animate-spin" /> Detecting shells…</p>}
      {shells.data && shells.data.length > 0 && (
        <div className="flex flex-wrap gap-1.5">
          {shells.data.map((path, i) => <Button key={path} size="sm" autoFocus={i === 0} variant={i === 0 ? "default" : "secondary"} title={path} onClick={() => onPick({ command: path })}><SquareTerminal /> {path.split("/").pop()}</Button>)}
        </div>
      )}
      {none && <p className="text-muted-foreground text-[13px]">This image does not include a shell. Use one of the debug containers below.</p>}
      {shells.error && <p className="text-muted-foreground selectable text-[13px]">Shells could not be detected: {shells.error.message}</p>}
      <Custom label="Custom command" placeholder="/bin/sh -l" onSubmit={(command) => onPick({ command })} />
      {debug || none ? (
        <div className="grid gap-2 border-t pt-3">
          <p className="text-muted-foreground text-[13px] text-pretty">Adds an ephemeral debug container that can access the processes of {t.container.name}. It remains until the pod is deleted.</p>
          <Images images={debugImages} onPick={(debugImage) => onPick({ debugImage })} />
        </div>
      ) : <Button size="sm" variant="ghost" className="text-muted-foreground -mx-1 justify-start px-1" onClick={() => setDebug(true)}><Bug /> Use a debug container</Button>}
    </div>
  );
}

function Images({ images, onPick }: { images: { image: string; about: string }[]; onPick: (image: string) => void }) {
  return (
    <div className="grid gap-1.5">
      {images.map((d) => (
        <button key={d.image} onClick={() => onPick(d.image)} className="bg-secondary focus-visible:ring-ring/60 hover:bg-[color-mix(in_oklch,var(--secondary),var(--foreground)_9%)] grid rounded-md px-3 py-2 text-left outline-none focus-visible:ring-2">
          <span className="font-mono text-xs font-medium">{d.image}</span><span className="text-muted-foreground text-xs">{d.about}</span>
        </button>
      ))}
      <Custom label="Custom image" placeholder="ghcr.io/company/tools:v1" onSubmit={onPick} />
    </div>
  );
}

function Custom({ label, placeholder, onSubmit }: { label: string; placeholder: string; onSubmit: (v: string) => void }): ReactNode {
  const [value, setValue] = useState("");
  return (
    <form className="flex gap-1.5" onSubmit={(e) => { e.preventDefault(); if (value.trim()) onSubmit(value.trim()); }}>
      <Input value={value} onChange={(e) => setValue(e.target.value)} aria-label={label} placeholder={`${label}: ${placeholder}`} spellCheck={false} className="h-7.5 font-mono text-xs!" />
      <Button type="submit" size="sm" variant="secondary" disabled={!value.trim()}>Open</Button>
    </form>
  );
}
