import { Activity, Boxes, Cpu, FileSliders, FolderTree, HardDrive, Layers2, LibraryBig, Network, Radar, Rss } from "lucide-react";
import type { NodeTab } from "@/app/navigation";
import type { Icon } from "@/components/panel";

export interface NodeSection { id: NodeTab; label: string; icon: Icon }

export const nodeGroups: { title: string; sections: NodeSection[] }[] = [
  { title: "Workloads", sections: [
    { id: "status", label: "Status", icon: Activity },
    { id: "containers", label: "Containers", icon: Boxes },
    { id: "images", label: "Images", icon: Layers2 },
    { id: "processes", label: "Processes", icon: Cpu },
  ] },
  { title: "Network and storage", sections: [
    { id: "network", label: "Network", icon: Network },
    { id: "packets", label: "Packet capture", icon: Radar },
    { id: "disks", label: "Disks", icon: HardDrive },
    { id: "files", label: "Files", icon: FolderTree },
  ] },
  { title: "Talos", sections: [
    { id: "resources", label: "Resources", icon: LibraryBig },
    { id: "events", label: "Events", icon: Rss },
    { id: "config", label: "Configuration", icon: FileSliders },
  ] },
];
export const nodeSections = nodeGroups.flatMap((g) => g.sections);

/** Where familiar Linux commands are found in the application; the search looks through these as well. */
export const linuxCommands: { command: string; label: string; to: { tab: NodeTab; resource?: string } | { service: string } }[] = [
  { command: "tcpdump", label: "Packet capture", to: { tab: "packets" } },
  { command: "ip link, ip addr, ip route", label: "Interfaces, addresses and routes", to: { tab: "network" } },
  { command: "netstat, ss", label: "Ports and connections", to: { tab: "network" } },
  { command: "ps aux, top", label: "Processes", to: { tab: "processes" } },
  { command: "lsblk, df", label: "Disks", to: { tab: "disks" } },
  { command: "systemctl", label: "Services", to: { tab: "status" } },
  { command: "journalctl", label: "Service logs", to: { service: "kubelet" } },
  { command: "dmesg", label: "Kernel log", to: { service: "kernel" } },
  { command: "crictl ps, docker ps", label: "Containers", to: { tab: "containers" } },
  { command: "crictl images", label: "Images", to: { tab: "images" } },
  { command: "ls, cat", label: "Files", to: { tab: "files" } },
  { command: "talosctl get", label: "All Talos resources", to: { tab: "resources" } },
  { command: "talosctl events", label: "Events", to: { tab: "events" } },
  { command: "sysctl -a", label: "Kernel parameters", to: { tab: "resources", resource: "KernelParamStatuses.runtime.talos.dev" } },
  { command: "lsmod", label: "Kernel modules", to: { tab: "resources", resource: "LoadedKernelModules.runtime.talos.dev" } },
  { command: "lspci", label: "PCI devices", to: { tab: "resources", resource: "PCIDevices.hardware.talos.dev" } },
  { command: "timedatectl, ntpq", label: "Time synchronization", to: { tab: "resources", resource: "TimeStatuses.v1alpha1.talos.dev" } },
  { command: "resolvectl", label: "DNS resolvers", to: { tab: "resources", resource: "ResolverStatuses.net.talos.dev" } },
  { command: "ethtool", label: "Ethernet details", to: { tab: "resources", resource: "EthernetStatuses.net.talos.dev" } },
  { command: "nft list, iptables", label: "Firewall chains", to: { tab: "resources", resource: "NfTablesChains.net.talos.dev" } },
];
