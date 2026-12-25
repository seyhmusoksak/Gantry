import { CircleArrowUp, Database, DatabaseBackup, LayoutDashboard, Rss, ScrollText, Server, type LucideIcon } from "lucide-react";
import type { ClusterTab } from "@/app/navigation";

/** The sections of a cluster; the sidebar, the header and the command palette use this list. */
export const sections: { tab: ClusterTab; label: string; icon: LucideIcon }[] = [
  { tab: "overview", label: "Overview", icon: LayoutDashboard },
  { tab: "nodes", label: "Nodes", icon: Server },
  { tab: "events", label: "Events", icon: Rss },
  { tab: "logs", label: "Logs", icon: ScrollText },
  { tab: "etcd", label: "etcd", icon: Database },
  { tab: "upgrades", label: "Upgrades", icon: CircleArrowUp },
  { tab: "backups", label: "Backups", icon: DatabaseBackup },
];
