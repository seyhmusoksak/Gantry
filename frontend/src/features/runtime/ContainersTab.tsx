import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Radar, RotateCw, ScrollText, SearchX, Shapes, SquareTerminal, Trash2 } from "lucide-react";
import { Fragment, useState, type ReactNode } from "react";
import { toast } from "sonner";
import { ActionContext, ActionMenu, IconAction, type Action } from "@/components/actions";
import { useConfirm } from "@/components/confirm";
import { Empty, Panel } from "@/components/panel";
import { Picker } from "@/components/picker";
import { SearchInput } from "@/components/search-input";
import { Status } from "@/components/status";
import { Flag } from "@/components/tag";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useDock } from "@/features/dock/useDock";
import type { CapturePreset } from "@/features/packets/PacketsTab";
import { useShell } from "@/features/shell/ShellChooser";
import { api, type Container, type Pod } from "@/lib/api";
import { bytes, plural, share } from "@/lib/format";
import { keys, useContainers } from "@/lib/queries";
import { cn } from "@/lib/utils";

const states: Record<string, string> = { running: "Running", exited: "Exited", created: "Created", unknown: "Unknown" };
/** Finished older copies of a restarted container; they take no space in the list, their logs are in the selector. */
const previous = (p: Pod, c: Container) => {
  const at = p.containers.indexOf(c);
  return !c.running && p.containers.some((o, i) => i !== at && o.name === c.name && (o.running || i < at));
};
const all = "*";
const talos = "talos";

export function ContainersTab({ clusterId, node, onCapture }: { clusterId: string; node: string; onCapture: (preset: CapturePreset) => void }) {
  const { data, error } = useContainers(clusterId, node);
  const [filter, setFilter] = useState("");
  const [namespace, setNamespace] = useState(all);
  const client = useQueryClient();
  const confirm = useConfirm();
  const dock = useDock();
  const shell = useShell();
  const refresh = () => client.invalidateQueries({ queryKey: keys.containers(clusterId, node) });
  const capture = useMutation({
    mutationFn: (p: Pod) => api.podCapture(clusterId, node, p.namespace, p.name),
    onSuccess: (request, p) => onCapture({ request, label: p.name }),
    onError: (e) => toast.error("The packet capture could not be opened", { description: e.message }),
  });

  const counts = new Map<string, number>();
  for (const p of data?.pods ?? []) counts.set(p.namespace, (counts.get(p.namespace) ?? 0) + 1);
  const namespaces = [
    { value: all, label: "All namespaces", hint: String(data?.pods.length ?? 0) },
    ...[...counts].sort(([a], [b]) => a.localeCompare(b)).map(([n, count]) => ({ value: n, label: n, hint: String(count), flag: true })),
    { value: talos, label: "Talos system", hint: String(data?.system.length ?? 0) },
  ];

  const needle = filter.trim().toLowerCase();
  const match = (...texts: string[]) => texts.some((t) => t.toLowerCase().includes(needle));
  const pods = (data?.pods ?? [])
    .filter((p) => namespace === all || p.namespace === namespace)
    .map((p) => ({ ...p, containers: p.containers.filter((c) => !previous(p, c)) }))
    .map((p) => (match(p.name) ? p : { ...p, containers: p.containers.filter((c) => match(c.name, c.image)) }))
    .filter((p) => p.containers.length > 0 || match(p.name));
  const groups = [...Map.groupBy(pods, (p) => p.namespace)].sort(([a], [b]) => a.localeCompare(b));
  const system = namespace === all || namespace === talos ? (data?.system ?? []).filter((c) => match(c.name, "talos")) : [];
  const running = pods.reduce((n, p) => n + p.containers.filter((c) => c.running).length, 0);

  const openLogs = (p: Pod, container?: Container) => {
    // The filter may show only part of a pod; the selector must contain all of it.
    const whole = data?.pods.find((o) => o.namespace === p.namespace && o.name === p.name) ?? p;
    const containers = whole.containers;
    const pod = `pod/${p.namespace}/${p.name}`;
    dock.open({
      kind: "logs", title: container && containers.length > 1 ? container.name : p.name, detail: p.namespace, clusterId, node,
      source: container && containers.length > 1 ? `cri/${container.id}` : pod,
      options: containers.length > 1 ? [{ value: pod, label: "All" }, ...containers.map((c) => ({ value: `cri/${c.id}`, label: c.name, hint: c.running ? undefined : previous(whole, c) ? "previous run" : "exited" }))] : undefined,
    });
  };
  const openShell = (p: Pod, container: Container) => shell.askPod({ clusterId, node, namespace: p.namespace, pod: p.name, container });

  const containerActions = (p: Pod, c: Container): Action[] => [
    { icon: ScrollText, label: "View logs", onSelect: () => openLogs(p, c) },
    ...(c.running ? [
      { icon: SquareTerminal, label: "Open shell", onSelect: () => openShell(p, c) },
      { icon: RotateCw, label: "Restart", onSelect: () => confirm({
        title: `Restart ${c.name}?`, button: "Restart",
        description: "The container is stopped and Kubernetes starts it again within a few seconds, unless the pod's restart policy prevents it.",
        run: async () => { await api.restartContainer(clusterId, node, c.id); toast.success(`${c.name} is restarting`); void refresh(); },
      }) },
    ] : []),
  ];
  const podActions = (p: Pod): Action[] => [
    { icon: Radar, label: "Capture packets", onSelect: () => capture.mutate(p) },
    { icon: Trash2, label: "Delete pod", destructive: true, onSelect: () => confirm({
      title: `Delete ${p.name}?`, button: "Delete pod", destructive: true,
      description: "The pod is terminated. If a controller such as a Deployment owns it, Kubernetes creates a replacement.",
      run: async (acknowledged) => { await api.deletePod(clusterId, p.namespace, p.name, acknowledged); toast.success(`Deleting ${p.name}`); void refresh(); },
    }) },
  ];

  return (
    <Panel title="Pods" note={data && `${plural(pods.length, "pod")}, ${plural(running, "running container")}`} flush
      action={<><Picker icon={Shapes} label="Namespace" value={namespace} options={namespaces} onChange={setNamespace} /><SearchInput value={filter} onChange={setFilter} label="Search pods and images" className="w-56" /></>}>
      {error && !data && <Empty title="Containers are unavailable">{error.message}</Empty>}
      {!data && !error && <Skeleton className="h-40" />}
      {data && pods.length + system.length === 0 && <Empty icon={SearchX} title={needle ? "No matching containers" : "No containers"} />}
      {data && pods.length + system.length > 0 && (
        <Table className="table-fixed">
          <TableHeader><TableRow><TableHead className="pl-4">Name</TableHead><TableHead className="w-30">Status</TableHead><TableHead className="w-16 text-right">CPU</TableHead><TableHead className="w-22 text-right">Memory</TableHead><TableHead className="w-30 pr-4" /></TableRow></TableHeader>
          <TableBody>
            {groups.map(([name, list]) => (
              <Fragment key={name}>
                <Group><Flag name={name} /> <span className="font-medium">{name}</span></Group>
                {list.map((p) => {
                  const [only] = p.containers;
                  const single = p.containers.length === 1 && only;
                  const own = single ? containerActions(p, single) : [{ icon: ScrollText, label: "View all logs", onSelect: () => openLogs(p) }];
                  return (
                    <Fragment key={p.name}>
                      <ActionContext label={p.name} actions={[...own, ...podActions(p)]}>
                        <Row title={p.name} detail={single ? single.image : plural(p.containers.length, "container")} container={single || undefined}>
                          <IconAction icon={ScrollText} label={`View ${p.name} logs`} onClick={() => openLogs(p)} />
                          {single && single.running && <IconAction icon={SquareTerminal} label={`Open shell in ${p.name}`} onClick={() => openShell(p, single)} />}
                          <ActionMenu label={p.name} actions={[...own.slice(single && single.running ? 2 : 1), ...podActions(p)]} />
                        </Row>
                      </ActionContext>
                      {!single && p.containers.map((c) => (
                        <ActionContext key={c.id} label={c.name} actions={containerActions(p, c)}>
                          <Row title={c.name} detail={c.image} container={c} nested>
                            <IconAction icon={ScrollText} label={`View ${c.name} logs`} onClick={() => openLogs(p, c)} />
                            {c.running && <IconAction icon={SquareTerminal} label={`Open shell in ${c.name}`} onClick={() => openShell(p, c)} />}
                            {c.running ? <ActionMenu label={c.name} actions={containerActions(p, c).slice(2)} /> : <span className="size-7" />}
                          </Row>
                        </ActionContext>
                      ))}
                    </Fragment>
                  );
                })}
              </Fragment>
            ))}
            {system.length > 0 && <Group><span className="font-medium">Talos</span> <span className="text-muted-foreground">system containers</span></Group>}
            {system.map((c) => (
              <Row key={c.id} title={c.name} detail={c.image} container={c}><IconAction icon={ScrollText} label={`View ${c.name} logs`} onClick={() => dock.open({ kind: "logs", title: c.name, detail: "Talos", clusterId, node, source: c.id })} /></Row>
            ))}
          </TableBody>
        </Table>
      )}
    </Panel>
  );
}

function Group({ children }: { children: ReactNode }) {
  return <TableRow className="bg-well hover:bg-well"><TableCell colSpan={5} className="py-1.5 pl-4"><span className="flex items-center gap-2">{children}</span></TableCell></TableRow>;
}

function Row({ title, detail, container: c, nested, children, ...props }: { title: string; detail: string; container?: Container; nested?: boolean; children: ReactNode }) {
  return (
    <TableRow {...props} className={cn(c && !c.running && "text-muted-foreground")}>
      <TableCell className={cn("py-1.5 pl-4", nested && "pl-9")}>
        <span className={cn("selectable block truncate", !nested && "font-medium")} title={title}>{title}</span>
        {detail && <span className={cn("text-muted-foreground selectable block truncate text-xs", c && "font-mono")} title={detail}>{detail}</span>}
      </TableCell>
      <TableCell>{c && <Status tone={c.running ? "ok" : "idle"}>{states[c.state] ?? c.state}</Status>}</TableCell>
      <TableCell className="text-right tabular-nums">{c?.running && share(c.cpu)}</TableCell>
      <TableCell className="text-right tabular-nums">{c?.running && bytes(c.memory)}</TableCell>
      <TableCell className="py-0.5 pr-4"><span className="flex justify-end gap-0.5">{children}</span></TableCell>
    </TableRow>
  );
}
