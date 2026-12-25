import { Box, Boxes, Cable, Database, FileClock, Fingerprint, Monitor, Puzzle, ScrollText, Settings2, ShipWheel, Usb, type LucideIcon } from "lucide-react";

const known: Record<string, { icon: LucideIcon; about: string }> = {
  apid: { icon: Cable, about: "Talos API" },
  auditd: { icon: FileClock, about: "Kernel audit log" },
  containerd: { icon: Box, about: "System containers" },
  cri: { icon: Boxes, about: "Kubernetes containers" },
  dashboard: { icon: Monitor, about: "Console dashboard" },
  etcd: { icon: Database, about: "Cluster datastore" },
  kubelet: { icon: ShipWheel, about: "Kubernetes node agent" },
  machined: { icon: Settings2, about: "Talos core service" },
  syslogd: { icon: ScrollText, about: "System log" },
  trustd: { icon: Fingerprint, about: "Certificate distribution" },
  udevd: { icon: Usb, about: "Device manager" },
};

export const serviceInfo = (id: string) => known[id] ?? { icon: Puzzle, about: id.startsWith("ext-") ? "System extension" : "" };
