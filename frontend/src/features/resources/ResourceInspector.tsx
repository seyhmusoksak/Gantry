import { useQuery } from "@tanstack/react-query";
import { Copy, Eye, KeyRound } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { Inspector } from "@/components/inspector";
import { Notice } from "@/components/notice";
import { Empty } from "@/components/panel";
import { Tag } from "@/components/tag";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { api, type ResourceType } from "@/lib/api";
import { dateTime } from "@/lib/format";
import { copyText } from "@/lib/platform";

/** version is the current version in the list; the details are refreshed when it changes. */
export function ResourceInspector({ clusterId, node, type, namespace, id, version, onClose }: { clusterId: string; node: string; type: ResourceType; namespace: string; id: string; version?: string; onClose: () => void }) {
  const [reveal, setReveal] = useState(false);
  const { data, error } = useQuery({
    queryKey: ["resource", clusterId, node, type.type, namespace, id, reveal, version],
    queryFn: () => api.resource(clusterId, node, type.type, namespace, id, reveal),
    gcTime: 0, retry: false, placeholderData: (old) => old, // Sensitive content is not kept in the cache.
  });
  const copy = () => copyText(data?.yaml ?? "").then(() => toast.success("YAML copied"), () => toast.error("The YAML could not be copied"));
  return (
    <Inspector title={id} subtitle={<span className="font-mono text-xs">{type.type}</span>} onClose={onClose} actions={data?.yaml && <Button size="sm" variant="secondary" onClick={copy}><Copy /> YAML</Button>}>
      {error && !data ? <Notice tone="bad">{error.message}</Notice> : !data ? <Skeleton className="h-40" /> : (
        <>
          <div className="flex flex-wrap gap-1.5">
            <Tag label="Namespace">{data.namespace}</Tag><Tag label="Version">{data.version}</Tag><Tag label="Phase">{data.phase === "running" ? "Running" : data.phase}</Tag>
            <Tag label="Owner">{data.owner}</Tag><Tag label="Updated">{dateTime(data.updated)}</Tag>
            {data.labels.map((l) => <Tag key={l} label={l.split("=")[0]}>{l.slice(l.indexOf("=") + 1) || "present"}</Tag>)}
          </div>
          {data.hidden ? (
            <Empty icon={KeyRound} title="Sensitive content">
              <p>Resources of this type may contain keys or passwords.</p>
              <Button size="sm" variant="secondary" className="mt-3" onClick={() => setReveal(true)}><Eye /> Reveal</Button>
            </Empty>
          ) : <Yaml text={data.yaml} />}
        </>
      )}
    </Inspector>
  );
}

function Yaml({ text }: { text: string }) {
  if (!text.trim() || text.trim() === "{}") return <p className="text-muted-foreground text-[13px]">This resource has no content.</p>;
  return (
    <pre className="selectable bg-well rounded-lg p-3.5 font-mono text-xs leading-5 break-words whitespace-pre-wrap">
      {text.split("\n").map((line, i) => {
        const m = /^(\s*(?:- )*)([^\s:#'"][^:]*)(:)(.*)$/.exec(line);
        return <div key={i}>{m ? <>{m[1]}<span className="text-chart-1">{m[2]}</span><span className="text-muted-foreground">:</span>{m[4]}</> : line || " "}</div>;
      })}
    </pre>
  );
}
