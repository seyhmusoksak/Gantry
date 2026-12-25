import type { CSSProperties } from "react";
import { Toaster } from "sonner";
import { ClusterPage } from "@/features/cluster/ClusterPage";
import { Disconnected } from "@/features/clusters/Disconnected";
import { Home } from "@/features/clusters/Home";
import { Sidebar } from "@/features/clusters/Sidebar";
import { CommandPalette } from "@/features/command/CommandPalette";
import { Dock } from "@/features/dock/DockPanel";
import { useJobEvents } from "@/features/jobs/useJobEvents";
import { NodePage } from "@/features/node/NodePage";
import { useClusters } from "@/lib/queries";
import { cn } from "@/lib/utils";
import { useConnections } from "./connections";
import { useNavigation } from "./navigation";
import { useTheme } from "./theme";
import { TitleBar, useSidebar } from "./TitleBar";

export function App() {
  const theme = useTheme();
  const sidebar = useSidebar();
  useJobEvents();
  const { view } = useNavigation();
  const { isConnected } = useConnections();
  const { data } = useClusters();
  const clusters = data ?? [];
  const cluster = view.page === "home" ? undefined : clusters.find((c) => c.id === view.clusterId);
  const live = cluster && isConnected(cluster.id);

  return (
    <div data-sidebar={sidebar.open ? "open" : "closed"} className="relative flex h-full" style={{ "--lead": `${sidebar.lead}px` } as CSSProperties}>
      <TitleBar sidebar={sidebar} />
      <Sidebar theme={theme} open={sidebar.open} />
      <div className="relative flex min-w-0 flex-1 flex-col">
        <main className={cn("bg-background flex min-h-0 flex-1 flex-col overflow-hidden", sidebar.open && "rounded-bl-xl")}>
          {!cluster && <Home />}
          {cluster && !live && <Disconnected cluster={cluster} />}
          {live && view.page === "cluster" && <ClusterPage key={cluster.id} cluster={cluster} view={view} />}
          {live && view.page === "node" && <NodePage key={cluster.id + view.node} cluster={cluster} address={view.node} tab={view.tab ?? "status"} resource={view.resource} />}
        </main>
        <Dock />
      </div>
      <CommandPalette toggleTheme={theme.toggle} toggleSidebar={sidebar.toggle} />
      <Toaster theme={theme.dark ? "dark" : "light"} position="bottom-right" toastOptions={{ classNames: { toast: "bg-popover! text-popover-foreground! border-0! rounded-lg! shadow-[0_0_0_1px_var(--border),0_12px_32px_-8px_rgb(0_0_0/0.45)]! font-sans!", description: "text-muted-foreground!", success: "[&_[data-icon]]:text-ok!", error: "[&_[data-icon]]:text-bad!", warning: "[&_[data-icon]]:text-warn!", info: "[&_[data-icon]]:text-info!" } }} />
    </div>
  );
}
