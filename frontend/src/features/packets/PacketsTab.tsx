import { useMutation, useQuery } from "@tanstack/react-query";
import { ArrowDown, Download, EthernetPort, LoaderCircle, Play, Radar, Square } from "lucide-react";
import { memo, useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { Inspector } from "@/components/inspector";
import { Notice } from "@/components/notice";
import { Empty } from "@/components/panel";
import { Picker } from "@/components/picker";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { api, type CaptureRequest, type Packet } from "@/lib/api";
import { locale } from "@/lib/format";
import { useNetwork } from "@/lib/queries";
import { cn } from "@/lib/utils";
import { useCapture } from "./useCapture";

export interface CapturePreset { request: CaptureRequest; label: string }

const presets = [
  { label: "DNS", filter: "port 53" },
  { label: "HTTP", filter: "tcp port 80" },
  { label: "HTTPS", filter: "tcp port 443" },
  { label: "Kubernetes API", filter: "tcp port 6443" },
  { label: "etcd", filter: "tcp portrange 2379-2380" },
  { label: "Ping", filter: "icmp or icmp6" },
  { label: "Connection setup and teardown", filter: "tcp[tcpflags] & (tcp-syn|tcp-fin|tcp-rst) != 0" },
];

/** Stays mounted while the tab is hidden; the capture continues in the background. */
export function PacketsTab({ clusterId, node, nodeName, active, preset }: { clusterId: string; node: string; nodeName: string; active: boolean; preset: CapturePreset | null }) {
  const { data: network } = useNetwork(clusterId, node, active);
  const { id, packets, total, state, error, start, stop } = useCapture(clusterId, node);
  const [link, setLink] = useState("");
  const [filter, setFilter] = useState("");
  const [includeApi, setIncludeApi] = useState(false);
  const [promiscuous, setPromiscuous] = useState(false);
  const [follow, setFollow] = useState(true);
  const [open, setOpen] = useState<Packet | null>(null);
  const box = useRef<HTMLDivElement>(null);
  const busy = state === "running" || state === "starting";

  const links = network?.links ?? [];
  const selected = link || (links.find((l) => l.physical && l.up) ?? links[0])?.name || "";

  useEffect(() => {
    if (!preset) return;
    setLink(preset.request.interface);
    setFilter(preset.request.filter);
    void start(preset.request);
  }, [preset, start]);

  useLayoutEffect(() => {
    if (follow && active && box.current) box.current.scrollTop = box.current.scrollHeight;
  }, [packets, follow, active]);

  const save = useMutation({
    mutationFn: () => api.saveCapture(id ?? "", `${nodeName}-${selected}.pcap`),
    onSuccess: (path) => path && toast.success("Capture saved", { description: path }),
    onError: (e) => toast.error("The capture could not be saved", { description: e.message }),
  });
  const show = useCallback((p: Packet) => { setFollow(false); setOpen(p); }, []);
  const closeDetail = useCallback(() => setOpen(null), []);

  return (
    <div className="flex h-full flex-col gap-3">
      <form className="flex items-center gap-2" onSubmit={(e) => { e.preventDefault(); if (!busy && selected) { setFollow(true); setOpen(null); void start({ interface: selected, filter, includeApi, promiscuous }); } }}>
        <Picker icon={EthernetPort} label="Interface" value={selected} onChange={setLink} disabled={busy} options={links.map((l) => ({ value: l.name, label: l.name, hint: l.addresses.find((a) => !a.includes(":")) ?? (l.physical ? "physical" : l.kind) }))} />
        <Input value={filter} onChange={(e) => setFilter(e.target.value)} disabled={busy} aria-label="tcpdump filter" placeholder="tcpdump filter: host 10.0.0.5 and tcp port 443" spellCheck={false} className="h-7.5 font-mono text-xs!" />
        {busy
          ? <Button type="button" size="sm" variant="destructive" onClick={stop}>{state === "starting" ? <LoaderCircle className="animate-spin" /> : <Square />} Stop</Button>
          : <Button type="submit" size="sm" disabled={!selected}><Play /> Start capture</Button>}
      </form>
      <div className="flex flex-wrap items-center gap-x-5 gap-y-2 text-[13px]">
        <span className="-ml-2 flex flex-wrap gap-0.5">{presets.map((p) => <Button key={p.label} size="xs" variant={filter === p.filter ? "secondary" : "ghost"} disabled={busy} aria-pressed={filter === p.filter} className={filter === p.filter ? "" : "text-muted-foreground"} onClick={() => setFilter(filter === p.filter ? "" : p.filter)}>{p.label}</Button>)}</span>
        <label className="text-muted-foreground flex items-center gap-2"><Switch checked={includeApi} disabled={busy} onCheckedChange={setIncludeApi} /> Include Talos API traffic</label>
        <label className="text-muted-foreground flex items-center gap-2"><Switch checked={promiscuous} disabled={busy} onCheckedChange={setPromiscuous} /> Promiscuous mode</label>
      </div>
      {error && <Notice tone="bad">{error}</Notice>}
      <div className="bg-card relative flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg">
        {packets.length === 0 ? (
          <div className="m-auto"><Empty icon={Radar} title={busy ? "Waiting for packets…" : state === "stopped" ? "No packets captured" : "Live packet capture"}>{!busy && "Select an interface and an optional filter, then start the capture. Saved captures can be opened in Wireshark."}</Empty></div>
        ) : (
          <>
            <div ref={box} onScroll={(e) => { const b = e.currentTarget; setFollow(b.scrollHeight - b.scrollTop - b.clientHeight < 24); }} className="min-h-0 flex-1 overflow-auto text-xs">
              <div role="table" aria-label="Captured packets">
                <div role="row" className={cn(columns, "bg-card text-muted-foreground sticky top-0 z-10 border-b py-2")}>{["Time", "Protocol", "Source", "Destination", "Size", "Info"].map((h) => <span key={h} role="columnheader" className={h === "Size" ? "text-right" : ""}>{h}</span>)}</div>
                {packets.map((p) => <Row key={p.index} packet={p} selected={p.index === open?.index} onOpen={show} />)}
              </div>
            </div>
            <footer className="flex h-11 shrink-0 items-center gap-3 border-t pr-2 pl-4 text-[13px] tabular-nums">
              <span>{total.toLocaleString(locale)} packets {total > packets.length && <span className="text-muted-foreground">latest {packets.length.toLocaleString(locale)} shown, all are saved to the file</span>}</span>
              {!follow && <Button size="sm" variant="ghost" className="ml-auto" onClick={() => setFollow(true)}><ArrowDown /> Jump to latest</Button>}
              <Button size="sm" variant="secondary" className={follow ? "ml-auto" : ""} disabled={!id || save.isPending} onClick={() => save.mutate()}><Download /> Save as pcap</Button>
            </footer>
          </>
        )}
        {open && id && <PacketInspector captureId={id} packet={open} onClose={closeDetail} />}
      </div>
    </div>
  );
}

const columns = "grid grid-cols-[6.5rem_4.5rem_minmax(8rem,1fr)_minmax(8rem,1fr)_3.5rem_minmax(10rem,2fr)] items-center gap-3 px-4";
const tones: Record<string, string> = { DNS: "text-warn", HTTP: "text-ok", TLS: "text-ok", ICMP: "text-info", ICMPv6: "text-info", ARP: "text-muted-foreground" };
const clock = new Intl.DateTimeFormat(locale, { hour: "2-digit", minute: "2-digit", second: "2-digit", fractionalSecondDigits: 3 });

// Hundreds of rows can arrive per second; old rows are not drawn again and off-screen rows are not laid out.
const Row = memo(({ packet: p, selected, onOpen }: { packet: Packet; selected: boolean; onOpen: (p: Packet) => void }) => (
  <button type="button" role="row" onClick={() => onOpen(p)} className={cn(columns, "hover:bg-accent/45 border-border/60 w-full border-b py-1.5 text-left font-mono [contain-intrinsic-size:auto_28px] [content-visibility:auto]", selected && "bg-accent", p.info.startsWith("[RST") && "text-bad")}>
    <span role="cell" className="text-muted-foreground">{clock.format(new Date(p.at))}</span>
    <span role="cell" className={cn("truncate", tones[p.protocol])}>{p.protocol}</span>
    <span role="cell" className="truncate" title={p.source}>{p.source}</span>
    <span role="cell" className="truncate" title={p.target}>{p.target}</span>
    <span role="cell" className="text-right tabular-nums">{p.length}</span>
    <span role="cell" className="truncate" title={p.info}>{p.info}</span>
  </button>
));

function PacketInspector({ captureId, packet, onClose }: { captureId: string; packet: Packet; onClose: () => void }) {
  const { data, error } = useQuery({ queryKey: ["packet", captureId, packet.index], queryFn: () => api.packet(captureId, packet.index), gcTime: 0, retry: false });
  return (
    <Inspector wide title={`${packet.protocol} packet, ${packet.length} bytes`} subtitle={<span className="font-mono text-xs break-all">{packet.source} → {packet.target}</span>} onClose={onClose}>
      {error ? <Notice tone="bad">{error.message}</Notice> : <pre className="selectable bg-well min-h-32 shrink-0 rounded-lg p-3.5 font-mono text-xs leading-5 break-words whitespace-pre-wrap">{data?.replaceAll("\t", "  ") ?? "Decoding…"}</pre>}
    </Inspector>
  );
}
