import { createContext, useContext, useMemo, useState, type ReactNode } from "react";
import type { PickerOption } from "@/components/picker";
import type { TerminalRequest } from "@/lib/api";

export type DockTab = { id: string; title: string; detail: string } & (
  | { kind: "terminal"; request: TerminalRequest }
  | { kind: "logs"; clusterId: string; node: string; source: string; options?: PickerOption[] }
);
type NewTab = DockTab extends infer T ? (T extends DockTab ? Omit<T, "id"> : never) : never;

interface DockState {
  tabs: DockTab[];
  active: string | null;
  collapsed: boolean;
  /** The panel covers the whole page. */
  full: boolean;
  open: (tab: NewTab, full?: boolean) => void;
  close: (id: string) => void;
  closeCluster: (clusterId: string) => void;
  select: (id: string) => void;
  setCollapsed: (v: boolean) => void;
  setFull: (v: boolean) => void;
}

const Context = createContext<DockState | null>(null);

/** Bottom panel: shells and logs stay open here while the page changes. */
export function DockProvider({ children }: { children: ReactNode }) {
  const [tabs, setTabs] = useState<DockTab[]>([]);
  const [active, setActive] = useState<string | null>(null);
  const [collapsed, setCollapsed] = useState(false);
  const [full, setFull] = useState(false);
  const value = useMemo<DockState>(() => ({
    tabs, active, collapsed, full, setCollapsed, setFull,
    open: (tab, wide) => {
      setCollapsed(false);
      if (wide) setFull(true);
      const same = tab.kind === "logs" && tabs.find((t) => t.kind === "logs" && t.clusterId === tab.clusterId && t.node === tab.node && t.source === tab.source);
      if (same) return setActive(same.id);
      const id = crypto.randomUUID();
      setTabs([...tabs, { ...tab, id } as DockTab]);
      setActive(id);
    },
    close: (id) => {
      const i = tabs.findIndex((t) => t.id === id);
      const rest = tabs.filter((t) => t.id !== id);
      setTabs(rest);
      if (rest.length === 0) setFull(false);
      if (active === id) setActive(rest[Math.min(i, rest.length - 1)]?.id ?? null);
    },
    closeCluster: (clusterId) => {
      const rest = tabs.filter((t) => (t.kind === "logs" ? t.clusterId : t.request.clusterId) !== clusterId);
      setTabs(rest);
      if (rest.length === 0) setFull(false);
      if (!rest.some((t) => t.id === active)) setActive(rest[0]?.id ?? null);
    },
    select: (id) => { setActive(id); setCollapsed(false); },
  }), [tabs, active, collapsed, full]);
  return <Context value={value}>{children}</Context>;
}

export function useDock() {
  const value = useContext(Context);
  if (!value) throw new Error("DockProvider is missing");
  return value;
}
