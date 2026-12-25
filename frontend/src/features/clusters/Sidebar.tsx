import { ArrowLeft, Check, ChevronRight, ChevronsUpDown, LayoutGrid, Loader2, Moon, Search, Sun } from "lucide-react";
import { useState, type ReactNode } from "react";
import { useNavigation, type ClusterTab, type View } from "@/app/navigation";
import { Lamp, linkStatus, nodeStatus, roleLabel } from "@/components/status";
import { Tag } from "@/components/tag";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { menuItem } from "@/components/ui/overlay";
import { Tooltip } from "@/components/ui/tooltip";
import { sections } from "@/features/cluster/sections";
import { openPalette } from "@/features/command/CommandPalette";
import { nodeGroups } from "@/features/node/tabs";
import type { Cluster, Overview } from "@/lib/api";
import { nodeName } from "@/lib/format";
import { useClusters, useJobs, useOverviews, useUpgradePaths, type ClusterLink } from "@/lib/queries";
import { shortcut } from "@/lib/platform";
import { useStored } from "@/lib/storage";
import { cn } from "@/lib/utils";
import { AddCluster } from "./AddCluster";

type NodeView = Extract<View, { page: "node" }>;

/** The menu depends on where you are: the clusters, or the sections of the open node. */
export function Sidebar({ theme, open }: { theme: { dark: boolean; toggle: () => void }; open: boolean }) {
  const { view } = useNavigation();
  const { data: clusters = [] } = useClusters();
  const links = useOverviews(clusters);
  const at = view.page === "node" ? clusters.findIndex((c) => c.id === view.clusterId) : -1;

  return (
    // It is only hidden while closed; cluster states stay current in the background.
    <aside className={cn("flex w-60 shrink-0 flex-col", !open && "hidden")}>
      {/* The window buttons and TitleBar sit on top of this gap. */}
      <div className="drag h-13 shrink-0" />
      <div className="mb-3 flex shrink-0 items-center gap-1 pr-2 pl-3">
        <button onClick={openPalette} className="text-muted-foreground bg-well hover:text-foreground flex h-8 min-w-0 flex-1 items-center gap-2 rounded-[6px] px-2.5 text-[13px] whitespace-nowrap shadow-[inset_0_0_0_1px_var(--border)] transition-colors">
          <Search className="size-4 shrink-0" /> Search <kbd className="ml-auto font-sans text-xs">{shortcut("K")}</kbd>
        </button>
        <Button variant="ghost" size="icon-xs" className="text-muted-foreground size-8" onClick={theme.toggle} aria-label={theme.dark ? "Switch to light theme" : "Switch to dark theme"}>
          {theme.dark ? <Sun className="size-4" /> : <Moon className="size-4" />}
        </Button>
      </div>
      {view.page === "node" && links[at]?.connected
        ? <NodeNav cluster={clusters[at]} overview={links[at].data} view={view} />
        : <ClusterNav clusters={clusters} links={links} />}
    </aside>
  );
}

function ClusterNav({ clusters, links }: { clusters: Cluster[]; links: ClusterLink[] }) {
  const { view, go } = useNavigation();
  const { data: jobs = [] } = useJobs();
  // The list of the open cluster is shown automatically; the ones opened or closed by hand are kept here.
  const [lists, setLists] = useStored<Record<string, boolean>>("sidebar.lists", {});
  return (
    <nav className="flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto px-3 pb-3">
      <Item active={view.page === "home"} onClick={() => go({ page: "home" })}><LayoutGrid /> All clusters</Item>
      <div className="text-muted-foreground mt-4 flex h-7 shrink-0 items-center justify-between pl-2.5 text-xs">Clusters <AddCluster compact /></div>
      {clusters.map((c, i) => {
        const { connected, data: overview } = links[i];
        const status = linkStatus(links[i]);
        const open = view.page === "cluster" && view.clusterId === c.id;
        const busy = jobs.some((j) => j.clusterId === c.id && j.state === "running");
        const listed = connected && (lists[c.id] ?? open);
        const enter = () => {
          if (connected) setLists(({ [c.id]: listed, ...rest }) => (listed ? { ...rest, [c.id]: true } : rest));
          go({ page: "cluster", clusterId: c.id, tab: "overview" });
        };
        return (
          <div key={c.id} className="flex shrink-0 flex-col gap-0.5">
            <div className="relative flex flex-col">
              <Item active={open && !connected} emphasis={open} className="pr-9" onClick={enter} label={`${c.name}, ${status.label}`}>
                <Lamp tone={status.tone} className="mx-[4.5px] h-3.5! w-[7px]!" />
                <span className="truncate">{c.name}</span>
                {busy && <Loader2 aria-label="Operation in progress" className="ml-auto animate-spin" />}
              </Item>
              {connected && <button aria-label={`${listed ? "Collapse" : "Expand"} ${c.name}`} aria-expanded={listed} onClick={() => setLists((old) => ({ ...old, [c.id]: !listed }))} className="text-muted-foreground hover:text-foreground hover:bg-accent focus-visible:ring-ring/60 absolute top-1 right-1 grid size-6 place-items-center rounded-[5px] transition-colors outline-none focus-visible:ring-2">
                <ChevronRight className={cn("size-4 transition-transform", listed && "rotate-90")} />
              </button>}
            </div>
            {listed && <Sections clusterId={c.id} tab={open ? view.tab : undefined} overview={overview} />}
          </div>
        );
      })}
    </nav>
  );
}

function Sections({ clusterId, tab: current, overview }: { clusterId: string; tab?: ClusterTab; overview?: Overview }) {
  const { go } = useNavigation();
  const { data: paths } = useUpgradePaths(clusterId);
  const next = paths?.talos.next || paths?.kubernetes.next;
  const notes: Partial<Record<ClusterTab, ReactNode>> = {
    nodes: overview && <span className="text-muted-foreground text-xs tabular-nums">{overview.nodes.length}</span>,
    upgrades: next && <span className="text-brand text-xs font-medium tabular-nums">{next}</span>,
  };
  return (
    <ul className="mb-1">
      {sections.map(({ tab, label, icon: Icon }) => (
        // The branches start right below the cluster lamp; the line ends at the last branch.
        <li key={tab} className="before:border-branch after:bg-branch relative flex flex-col pb-0.5 pl-8 before:absolute before:-top-0.5 before:left-[17.5px] before:h-[18.5px] before:w-3 before:rounded-bl-[6px] before:border-b before:border-l after:absolute after:-top-0.5 after:bottom-0 after:left-[17.5px] after:w-px last:after:hidden">
          <Item active={tab === current} onClick={() => go({ page: "cluster", clusterId, tab })}><Icon /> {label}<span className="ml-auto flex">{notes[tab]}</span></Item>
        </li>
      ))}
    </ul>
  );
}

function NodeNav({ cluster, overview, view }: { cluster: Cluster; overview?: Overview; view: NodeView }) {
  const { go } = useNavigation();
  const [switching, setSwitching] = useState(false);
  const node = overview?.nodes.find((n) => n.address === view.node);
  const tab = view.tab ?? "status";
  return (
    <>
      <div className="flex shrink-0 flex-col gap-0.5 px-3">
        <Item onClick={() => go({ page: "cluster", clusterId: cluster.id, tab: "nodes" })} label={`Back to ${cluster.name}`}><ArrowLeft /> <span className="truncate">{cluster.name}</span></Item>
        <Popover open={switching} onOpenChange={setSwitching}>
          <PopoverTrigger asChild>
            <button aria-label="Switch node" className="bg-background hover:bg-card data-[state=open]:bg-card mt-1 mb-1 flex h-12 items-center gap-2.5 rounded-lg px-2.5 text-left transition-colors">
              <Lamp tone={node ? nodeStatus(node).tone : "idle"} className="mx-[3px]" />
              <span className="min-w-0 flex-1"><span className="block truncate text-[13px] font-semibold">{node ? nodeName(node) : view.node}</span><span className="text-muted-foreground block truncate font-mono text-xs">{view.node}</span></span>
              <ChevronsUpDown aria-hidden className="text-muted-foreground size-4 shrink-0" />
            </button>
          </PopoverTrigger>
          <PopoverContent align="start" className="w-(--radix-popover-trigger-width) p-1">
            {overview?.nodes.map((n) => (
              <button key={n.address} className={cn(menuItem, "hover:bg-accent focus-visible:bg-accent w-full")} onClick={() => { setSwitching(false); go({ ...view, node: n.address }); }}>
                <Lamp tone={nodeStatus(n).tone} /><span className="truncate">{nodeName(n)}</span>{n.address === view.node && <Check className="text-brand! ml-auto" />}
              </button>
            ))}
          </PopoverContent>
        </Popover>
      </div>
      <nav className="min-h-0 flex-1 overflow-y-auto px-3 pb-3">
        {nodeGroups.map((g) => (
          <div key={g.title} className="flex flex-col gap-0.5">
            <p className="text-muted-foreground mt-2 flex h-7 shrink-0 items-center pl-2.5 text-xs">{g.title}</p>
            {g.sections.map(({ id, label, icon: Icon }) => <Item key={id} active={id === tab} onClick={() => go({ page: "node", clusterId: cluster.id, node: view.node, tab: id })}><Icon /> {label}</Item>)}
          </div>
        ))}
      </nav>
      {node && (
        <div className="flex shrink-0 flex-wrap gap-1.5 px-3 pb-3.5">
          <Tag label="Role">{roleLabel(node.role)}</Tag>
          <Tag label="Talos">{node.talosVersion}</Tag>
          <Tooltip content="Kubelet version"><span className="flex"><Tag label="K8s">{node.kubeletVersion}</Tag></span></Tooltip>
          <Tag label="CPU">{node.arch}</Tag>
        </div>
      )}
    </>
  );
}

function Item({ active, emphasis, label, className, ...props }: { active?: boolean; emphasis?: boolean; label?: string; className?: string; onClick: () => void; children: ReactNode }) {
  return (
    <button
      {...props}
      aria-label={label}
      aria-current={active ? "page" : undefined}
      className={cn(
        "flex h-8 shrink-0 items-center gap-2.5 rounded-[6px] px-2.5 text-left text-[13px] transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring/60 [&>svg]:size-4 [&>svg]:shrink-0",
        active ? "bg-card dark:bg-secondary [&>svg]:text-brand font-medium" : "hover:bg-background hover:text-foreground",
        !active && (emphasis ? "font-medium" : "text-muted-foreground"),
        className,
      )}
    />
  );
}
