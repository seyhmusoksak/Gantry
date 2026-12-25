import { useQueryClient } from "@tanstack/react-query";
import { LayoutGrid, Monitor, Moon, PanelLeft, Plug, ScrollText, SquareTerminal } from "lucide-react";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { useConnections } from "@/app/connections";
import { useNavigation, type NodeTab, type View } from "@/app/navigation";
import { healthTone, Lamp, RoleIcon } from "@/components/status";
import { CommandDialog, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from "@/components/ui/command";
import { toolIcons, toolLabels } from "@/features/access/OpenWith";
import { sections } from "@/features/cluster/sections";
import { linuxCommands, nodeSections } from "@/features/node/tabs";
import { useShell } from "@/features/shell/ShellChooser";
import { api, type Overview } from "@/lib/api";
import { nodeName } from "@/lib/format";
import { pressed, shortcut } from "@/lib/platform";
import { keys, useClusters, useTools } from "@/lib/queries";

function icon(tab?: NodeTab) {
  const Icon = nodeSections.find((s) => s.id === tab)?.icon ?? ScrollText;
  return <Icon />;
}

const openEvent = "palette:open";
export const openPalette = () => window.dispatchEvent(new Event(openEvent));

export function CommandPalette({ toggleTheme, toggleSidebar }: { toggleTheme: () => void; toggleSidebar: () => void }) {
  const [open, setOpen] = useState(false);
  const { go, view } = useNavigation();
  const client = useQueryClient();
  const { isConnected, connect } = useConnections();
  const shell = useShell();
  const { data: clusters = [] } = useClusters();
  const { data: tools = [] } = useTools();

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!pressed(e, "k")) return;
      e.preventDefault();
      setOpen((o) => !o);
    };
    const onOpen = () => setOpen(true);
    window.addEventListener("keydown", onKey);
    window.addEventListener(openEvent, onOpen);
    return () => {
      window.removeEventListener("keydown", onKey);
      window.removeEventListener(openEvent, onOpen);
    };
  }, []);

  const run = (action: () => void) => () => { setOpen(false); action(); };
  const to = (view: View) => run(() => go(view));

  return (
    <CommandDialog open={open} onOpenChange={setOpen} title="Search or jump to" description="Search clusters, nodes and commands">
      <CommandInput placeholder="Search clusters, nodes and commands" />
      <CommandList>
        <CommandEmpty>No results</CommandEmpty>
        {clusters.filter((c) => isConnected(c.id)).flatMap((c) => (client.getQueryData<Overview>(keys.overview(c.id))?.nodes ?? []).map((n) => ({ c, n }))).filter(({ c, n }) => (view.page === "node" ? view.node === n.address && view.clusterId === c.id : view.page === "cluster" && view.clusterId === c.id)).map(({ c, n }) => (
          <CommandGroup key={`${c.id}-${n.address}`} heading={`On ${nodeName(n)}`}>
            <CommandItem value={`talosctl debug ssh shell terminal ${nodeName(n)} ${n.address} ${c.id}`} onSelect={run(() => shell.askNode(c.id, n.address, nodeName(n)))}>
              <SquareTerminal /> Node shell <span className="text-muted-foreground ml-auto font-mono text-xs">talosctl debug, ssh</span>
            </CommandItem>
            <CommandItem value={`talosctl dashboard ${nodeName(n)} ${n.address} ${c.id}`} onSelect={run(() => shell.dashboard(c.id, nodeName(n), [n.address]))}>
              <Monitor /> Talos dashboard <span className="text-muted-foreground ml-auto font-mono text-xs">talosctl dashboard</span>
            </CommandItem>
            {linuxCommands.map(({ command, label, to: target }) => (
              <CommandItem key={command} value={`${command} ${label} ${nodeName(n)} ${n.address} ${c.id}`} onSelect={to("tab" in target ? { page: "node", clusterId: c.id, node: n.address, tab: target.tab, resource: target.resource } : { page: "cluster", clusterId: c.id, tab: "logs", node: n.address, service: target.service })}>
                {icon("tab" in target ? target.tab : undefined)} {label} <span className="text-muted-foreground ml-auto font-mono text-xs">{command}</span>
              </CommandItem>
            ))}
          </CommandGroup>
        ))}
        {clusters.map((c) => {
          if (!isConnected(c.id)) {
            return (
              <CommandGroup key={c.id} heading={c.name}>
                <CommandItem value={`${c.name} ${c.id} connect open`} onSelect={run(() => { connect(c.id); go({ page: "cluster", clusterId: c.id, tab: "overview" }); })}>
                  <Plug /> Connect to {c.name}
                </CommandItem>
              </CommandGroup>
            );
          }
          const overview = client.getQueryData<Overview>(keys.overview(c.id));
          const prefix = `${c.name} ${c.id}`;
          return (
            <CommandGroup key={c.id} heading={c.name}>
              <CommandItem value={`${prefix} open`} onSelect={to({ page: "cluster", clusterId: c.id, tab: "overview" })}>
                <Lamp tone={healthTone(overview?.health)} className="mx-[4.5px] h-3.5! w-[7px]!" /> Open {c.name}
              </CommandItem>
              {sections.filter((s) => s.tab !== "overview").map(({ tab, label, icon: Icon }) => (
                <CommandItem key={tab} value={`${prefix} section ${label}`} onSelect={to({ page: "cluster", clusterId: c.id, tab })}><Icon /> {label}</CommandItem>
              ))}
              {overview?.nodes.flatMap((n) => [
                <CommandItem key={n.address} value={`${prefix} ${nodeName(n)} ${n.address}`} onSelect={to({ page: "node", clusterId: c.id, node: n.address })}>
                  <RoleIcon role={n.role} /> {nodeName(n)}
                </CommandItem>,
                <CommandItem key={`${n.address}-log`} value={`${prefix} ${nodeName(n)} ${n.address} logs`} onSelect={to({ page: "cluster", clusterId: c.id, tab: "logs", node: n.address })}>
                  <ScrollText /> {nodeName(n)} logs
                </CommandItem>,
              ])}
              {tools.map((t) => { const Icon = toolIcons[t]; return (
                <CommandItem key={t} value={`${prefix} ${toolLabels[t]}`} onSelect={run(() => void api.openWith(c.id, t).catch((e: Error) => toast.error("The application could not be opened", { description: e.message })))}>
                  <Icon /> {toolLabels[t]}
                </CommandItem>
              ); })}
            </CommandGroup>
          );
        })}
        <CommandGroup heading="General">
          <CommandItem onSelect={to({ page: "home" })}><LayoutGrid /> All clusters</CommandItem>
          <CommandItem onSelect={run(toggleTheme)}><Moon /> Toggle theme</CommandItem>
          <CommandItem onSelect={run(toggleSidebar)}><PanelLeft /> Toggle sidebar <kbd className="text-muted-foreground ml-auto font-sans text-xs">{shortcut("B")}</kbd></CommandItem>
        </CommandGroup>
      </CommandList>
    </CommandDialog>
  );
}
