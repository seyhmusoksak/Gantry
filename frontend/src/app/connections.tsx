import { useQueryClient } from "@tanstack/react-query";
import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from "react";

interface Connections {
  isConnected: (id: string) => boolean;
  connect: (id: string) => void;
  drop: (id: string) => void;
}

const Context = createContext<Connections | null>(null);

/** No cluster receives a request until the user asks for it. The choice is deliberately not saved: every launch starts disconnected. */
export function ConnectionsProvider({ children }: { children: ReactNode }) {
  const client = useQueryClient();
  const [ids, setIds] = useState<readonly string[]>([]);
  const connect = useCallback((id: string) => {
    if (ids.includes(id)) return;
    // State left over from the previous connection must not look current.
    client.removeQueries({ predicate: ({ queryKey }) => queryKey.includes(id) });
    setIds([...ids, id]);
  }, [client, ids]);
  const drop = useCallback((id: string) => setIds((old) => old.filter((x) => x !== id)), []);
  const value = useMemo(() => ({ isConnected: (id: string) => ids.includes(id), connect, drop }), [ids, connect, drop]);
  return <Context value={value}>{children}</Context>;
}

export function useConnections() {
  const value = useContext(Context);
  if (!value) throw new Error("ConnectionsProvider is missing");
  return value;
}
