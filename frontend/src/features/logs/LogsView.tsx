import { Layers, Server } from "lucide-react";
import { useState } from "react";
import { Picker } from "@/components/picker";
import type { Node } from "@/lib/api";
import { nodeName } from "@/lib/format";
import { useServices } from "@/lib/queries";
import { LogStream } from "./LogStream";

const kernel = "kernel";

export function LogsView({ clusterId, nodes, initialNode, initialService }: { clusterId: string; nodes: Node[]; initialNode?: string; initialService?: string }) {
  const [node, setNode] = useState(initialNode ?? nodes.find((n) => n.reachable)?.address ?? "");
  const [service, setService] = useState(initialService ?? "kubelet");
  const { data: services = [] } = useServices(clusterId, node);
  const serviceOptions = [...services.map((s) => ({ value: s.id, label: s.id })), { value: kernel, label: "Kernel (dmesg)" }];
  return (
    <LogStream clusterId={clusterId} node={node} source={service}>
      <Picker icon={Server} label="Node" value={node} onChange={setNode} options={nodes.map((n) => ({ value: n.address, label: nodeName(n) }))} />
      <Picker icon={Layers} label="Service" value={service} onChange={setService} options={serviceOptions} />
    </LogStream>
  );
}
