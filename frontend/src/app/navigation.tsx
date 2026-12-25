import { createContext, useCallback, useContext, useState, type ReactNode } from "react";

export type ClusterTab = "overview" | "nodes" | "events" | "logs" | "etcd" | "upgrades" | "backups";
export type NodeTab = "status" | "containers" | "images" | "processes" | "network" | "packets" | "disks" | "files" | "resources" | "events" | "config";
export type View =
  | { page: "home" }
  | { page: "cluster"; clusterId: string; tab: ClusterTab; node?: string; service?: string }
  | { page: "node"; clusterId: string; node: string; tab?: NodeTab; resource?: string };

const Context = createContext<{ view: View; go: (v: View) => void } | null>(null);

export function NavigationProvider({ children }: { children: ReactNode }) {
  const [view, setView] = useState<View>({ page: "home" });
  const go = useCallback((v: View) => setView(v), []);
  return <Context value={{ view, go }}>{children}</Context>;
}

export function useNavigation() {
  const value = useContext(Context);
  if (!value) throw new Error("NavigationProvider is missing");
  return value;
}
