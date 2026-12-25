import { useMutation } from "@tanstack/react-query";
import { Copy } from "lucide-react";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { Panel } from "@/components/panel";
import { Notice } from "@/components/notice";
import { Status, type Tone } from "@/components/status";
import { Button } from "@/components/ui/button";
import { api, type Job } from "@/lib/api";
import { elapsed } from "@/lib/format";
import { cn } from "@/lib/utils";
import { copyText } from "@/lib/platform";
import { currentStep, jobText, stepSpan } from "./job-info";
import { StageList } from "./StageList";
import { StateIcon } from "./StateIcon";

const states: Record<string, { tone: Tone; label: string; bar: string }> = {
  running: { tone: "busy", label: "In progress", bar: "bg-brand" },
  succeeded: { tone: "ok", label: "Completed", bar: "bg-ok" },
  failed: { tone: "bad", label: "Failed", bar: "bg-bad" },
  stopped: { tone: "idle", label: "Stopped", bar: "bg-muted-foreground" },
};

export function JobPanel({ job }: { job: Job }) {
  const running = job.state === "running";
  const now = useNow(running);
  // The view follows the running step until the user selects one.
  const [picked, setPicked] = useState<number | null>(null);
  const live = currentStep(job);
  const shown = picked ?? live;
  const stop = useMutation({
    mutationFn: () => api.stopJob(job.id),
    onError: (e) => toast.error("The operation could not be stopped", { description: e.message }),
  });
  const copy = () => copyText(jobText(job)).then(() => toast.success("Log copied"), () => toast.error("The log could not be copied"));

  const state = states[job.state] ?? states.running;
  const stages = job.steps.flatMap((s) => s.stages);
  const finished = stages.filter((s) => s.state === "succeeded").length;
  const step = job.steps[shown];

  return (
    <Panel
      title={<span className="flex items-center gap-2.5">{job.title} <Status tone={state.tone} className="font-sans text-[13px] tracking-normal [font-stretch:100%]">{state.label}</Status></span>}
      action={
        <div className="flex items-center gap-2">
          <Button size="sm" variant="ghost" onClick={copy}><Copy /> Copy log</Button>
          {running && job.stoppable && (
            <Button size="sm" variant="secondary" disabled={job.stopping || stop.isPending} onClick={() => stop.mutate()}>
              {job.stopping ? "Stopping after this node" : "Stop after this node"}
            </Button>
          )}
        </div>
      }
    >
      <div className="flex items-center gap-3">
        <div role="progressbar" aria-label="Progress" aria-valuemin={0} aria-valuemax={stages.length} aria-valuenow={finished} className="bg-well h-2 flex-1 overflow-hidden rounded-[3px]">
          <div className={cn("h-full transition-[width] duration-500", state.bar)} style={{ width: `${(finished / Math.max(stages.length, 1)) * 100}%` }} />
        </div>
        <span className="text-muted-foreground text-xs whitespace-nowrap tabular-nums">
          {finished} of {stages.length} stages, {elapsed(job.startedAt, job.finishedAt, now)}
        </span>
      </div>
      {job.error && <Notice tone="bad" className="mt-4">{job.error}</Notice>}
      <div className="mt-4 grid grid-cols-[11rem_minmax(0,1fr)] items-start gap-4 xl:grid-cols-[14rem_minmax(0,1fr)]">
        <ol className="grid gap-0.5">
          {job.steps.map((s, i) => {
            const span = stepSpan(s);
            return (
              <li key={s.title}>
                <button
                  // Selecting the running step returns to following it live.
                  onClick={() => setPicked(i === live && running ? null : i)}
                  aria-current={i === shown ? "step" : undefined}
                  className={cn(
                    "flex h-9 w-full items-center gap-2 rounded-md px-2.5 text-left text-[13px] transition-colors",
                    i === shown ? "bg-accent font-medium" : "hover:bg-accent/60",
                    s.state === "pending" && "text-muted-foreground",
                  )}
                >
                  <StateIcon state={s.state} />
                  <span className="truncate">{s.title}</span>
                  {span && <span className="text-muted-foreground ml-auto text-xs font-normal whitespace-nowrap tabular-nums">{elapsed(span.start, span.end, now)}</span>}
                </button>
              </li>
            );
          })}
        </ol>
        {step && <StageList key={`${job.id}/${shown}`} stages={step.stages} now={now} />}
      </div>
    </Panel>
  );
}

/** A clock that advances once a second while the job is running. */
function useNow(active: boolean) {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    if (!active) return;
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, [active]);
  return now;
}
