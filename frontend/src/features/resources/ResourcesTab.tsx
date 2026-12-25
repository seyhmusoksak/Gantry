import { CircleAlert, KeyRound, LibraryBig, SearchX, Star } from "lucide-react";
import { memo, useEffect, useMemo, useRef, useState } from "react";
import { useNavigation } from "@/app/navigation";
import { Empty } from "@/components/panel";
import { SearchInput } from "@/components/search-input";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Resource, ResourceType } from "@/lib/api";
import { useResources, useResourceTypes } from "@/lib/queries";
import { plural } from "@/lib/format";
import { cn } from "@/lib/utils";
import { categories, category, commonTypes, loadPins, savePins } from "./catalog";
import { ResourceInspector } from "./ResourceInspector";

/** Everything Talos knows about the node (talosctl get). If kind is given, that type is open at the start. */
export function ResourcesTab({ clusterId, node, kind }: { clusterId: string; node: string; kind?: string }) {
  const { go } = useNavigation();
  const { data: types, error } = useResourceTypes(clusterId, node);
  const [pins, setPins] = useState(loadPins);
  const [filter, setFilter] = useState("");
  const current = kind ?? pins[0] ?? commonTypes[0];
  // When the command palette switches to another type, the old search must not hide it.
  const chosen = useRef(kind);
  useEffect(() => { if (kind !== chosen.current) setFilter(""); chosen.current = kind; }, [kind]);
  const select = (type: string) => { chosen.current = type; go({ page: "node", clusterId, node, tab: "resources", resource: type }); };
  const pin = (type: string) => { const next = pins.includes(type) ? pins.filter((p) => p !== type) : [...pins, type]; setPins(next); savePins(next); };

  if (error && !types) return <Empty icon={CircleAlert} tone="bad" title="Resource types are unavailable">{error.message}</Empty>;
  if (!types) return <Skeleton className="h-full" />;

  const needle = filter.trim().toLowerCase();
  const found = types.filter((t) => [t.type, t.name, ...t.aliases].some((v) => v.toLowerCase().includes(needle)));
  const groups: [string, ResourceType[]][] = needle
    ? [[plural(found.length, "type"), found]]
    : [["Pinned", pins.flatMap((p) => types.find((t) => t.type === p) ?? [])], ...categories.map((c): [string, ResourceType[]] => [c, types.filter((t) => category(t) === c)])];
  const type = types.find((t) => t.type === current);

  return (
    <div className="bg-card flex h-full overflow-hidden rounded-lg">
      <div className="bg-well flex w-56 shrink-0 flex-col">
        <form className="p-2" onSubmit={(e) => { e.preventDefault(); if (needle && found[0]) select(found[0].type); }}><SearchInput value={filter} onChange={setFilter} label={`Search ${types.length} types`} /></form>
        <nav aria-label="Resource types" className="min-h-0 flex-1 overflow-y-auto px-2 pb-2">
          {groups.map(([title, list]) => list.length > 0 && (
            <div key={title} className="[&:not(:first-child)]:mt-3">
              <p className="text-muted-foreground px-2 pb-1 text-xs">{title}</p>
              {list.map((t) => (
                <button key={t.type} title={t.type} aria-current={t.type === current ? "true" : undefined} onClick={() => select(t.type)}
                  className={cn("focus-visible:ring-ring/60 flex h-7 w-full items-center gap-2 rounded-[5px] px-2 text-left text-[13px] outline-none focus-visible:ring-2", t.type === current ? "bg-secondary font-medium" : "text-muted-foreground hover:bg-card hover:text-foreground")}>
                  <span className="truncate">{t.name}</span>{t.sensitive && <KeyRound aria-label="Sensitive" className="ml-auto size-3 shrink-0 opacity-70" />}
                </button>
              ))}
            </div>
          ))}
        </nav>
      </div>
      {type ? <Browser key={type.type} clusterId={clusterId} node={node} type={type} pinned={pins.includes(type.type)} onPin={() => pin(type.type)} />
        : <div className="flex-1"><Empty icon={LibraryBig} title="Resource type not available">The Talos version on this node may not support this type. Select another type from the list.</Empty></div>}
    </div>
  );
}

function Browser({ clusterId, node, type, pinned, onPin }: { clusterId: string; node: string; type: ResourceType; pinned: boolean; onPin: () => void }) {
  const { data, error } = useResources(clusterId, node, type.type);
  const [filter, setFilter] = useState("");
  const [open, setOpen] = useState<{ namespace: string; id: string } | null>(null);
  const changed = useChanged(data);
  const needle = filter.trim().toLowerCase();
  const visible = useMemo(() => (data ?? []).filter((r) => [r.id, ...r.cells].some((t) => t.toLowerCase().includes(needle))), [data, needle]);
  // For types with a single resource the list is of no use; the details open directly.
  const single = data?.length === 1 && type.columns.length === 0;
  useEffect(() => { if (single && data[0]) setOpen({ namespace: data[0].namespace, id: data[0].id }); }, [single]); // eslint-disable-line

  return (
    <div className="relative flex min-w-0 flex-1 flex-col">
      <header className="flex items-center gap-3 px-4 py-2.5">
        <div className="min-w-0 flex-1">
          <h2 className="flex items-center gap-1"><span className="plate truncate text-[15px]">{type.name}</span>
            <Button variant="ghost" size="icon-xs" aria-pressed={pinned} aria-label={pinned ? "Unpin" : "Pin"} title={pinned ? "Unpin" : "Pin to top"} onClick={onPin}><Star className={cn("size-3.5!", pinned ? "fill-brand text-brand" : "text-muted-foreground")} /></Button>
          </h2>
          <p className="text-muted-foreground selectable truncate font-mono text-xs" title={type.type}>talosctl get {type.aliases[0] ?? type.name.toLowerCase()}</p>
        </div>
        {data && data.length > 1 && <SearchInput value={filter} onChange={setFilter} label={`Search ${plural(data.length, "item")}`} className="max-w-52" />}
      </header>
      <div className="min-h-0 flex-1 overflow-auto">
        {error && !data ? <Empty icon={CircleAlert} tone="bad" title="Resources are unavailable">{error.message}</Empty>
          : !data ? <Skeleton className="m-4 h-40" />
          : visible.length === 0 ? <Empty icon={SearchX} title={needle ? "No matching resources" : "No resources of this type"} />
          : (
            <Table>
              <TableHeader className="bg-card sticky top-0 z-10"><TableRow><TableHead className="pl-4">ID</TableHead>{type.columns.map((c) => <TableHead key={c}>{c}</TableHead>)}<TableHead className="pr-4 text-right">Version</TableHead></TableRow></TableHeader>
              <TableBody>{visible.map((r) => <Row key={`${r.namespace}/${r.id}`} resource={r} changed={changed.has(`${r.namespace}/${r.id}`)} selected={open?.id === r.id && open.namespace === r.namespace} onOpen={setOpen} />)}</TableBody>
            </Table>
          )}
      </div>
      {open && <ResourceInspector key={`${open.namespace}/${open.id}`} clusterId={clusterId} node={node} type={type} {...open} version={data?.find((r) => r.id === open.id && r.namespace === open.namespace)?.version} onClose={() => setOpen(null)} />}
    </div>
  );
}

const Row = memo(({ resource: r, changed, selected, onOpen }: { resource: Resource; changed: boolean; selected: boolean; onOpen: (r: Resource) => void }) => (
  // The version is part of the key so that the highlight of a changed row restarts on every change.
  <TableRow key={r.version} data-state={selected ? "selected" : undefined} className={cn("cursor-default", changed && "changed")} onClick={() => onOpen(r)}>
    <TableCell className="max-w-80 py-1.5 pl-4"><button className="block max-w-full truncate text-left font-medium outline-none focus-visible:underline" title={r.id}>{r.id}</button></TableCell>
    {r.cells.map((c, i) => <TableCell key={i} className="max-w-72 truncate py-1.5 font-mono text-xs" title={c}>{c}</TableCell>)}
    <TableCell className="text-muted-foreground py-1.5 pr-4 text-right text-xs tabular-nums">{r.version}</TableCell>
  </TableRow>
), (a, b) => a.resource.version === b.resource.version && a.resource.id === b.resource.id && a.changed === b.changed && a.selected === b.selected && a.resource.cells.join() === b.resource.cells.join());

/** The records added or changed in the last refresh; empty on the first load. */
function useChanged(data?: Resource[]) {
  const before = useRef<Map<string, string> | null>(null);
  const [changed, setChanged] = useState<Set<string>>(new Set());
  useEffect(() => {
    if (!data) return;
    const now = new Map(data.map((r) => [`${r.namespace}/${r.id}`, r.version]));
    const old = before.current;
    before.current = now;
    setChanged(new Set(old ? [...now].filter(([id, v]) => old.get(id) !== v).map(([id]) => id) : []));
  }, [data]);
  return changed;
}
