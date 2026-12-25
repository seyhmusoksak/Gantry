import { ChevronRight, Loader2 } from "lucide-react";
import { useNavigation, type ClusterTab } from "@/app/navigation";
import { useJob } from "@/lib/queries";

/** A reminder of the running job, shown outside the section where the job is followed. */
export function JobStrip({ clusterId, tab }: { clusterId: string; tab: ClusterTab }) {
  const { go } = useNavigation();
  const job = useJob(clusterId);
  if (job?.state !== "running" || job.area === tab) return null;
  const step = job.steps.find((s) => s.state === "running");
  const stage = step?.stages.find((s) => s.state === "running");
  return (
    <button
      onClick={() => go({ page: "cluster", clusterId, tab: job.area as ClusterTab })}
      className="bg-brand/12 hover:bg-brand/18 mx-6 mt-1 flex items-center gap-2.5 rounded-lg px-3.5 py-2 text-left text-[13px] transition-colors"
    >
      <Loader2 className="size-3.5 shrink-0 animate-spin" />
      <span className="font-medium">{job.title}</span>
      {step && <span className="text-muted-foreground truncate">{step.title}{stage && `: ${stage.title}`}</span>}
      <ChevronRight className="text-muted-foreground ml-auto size-4 shrink-0" />
    </button>
  );
}
