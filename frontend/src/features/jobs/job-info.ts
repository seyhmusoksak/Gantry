import type { Job, JobStep } from "@/lib/api";

/** The step to show: the running one, else the failed one, else the one started last. */
export function currentStep(job: Job): number {
  for (const state of ["running", "failed"]) {
    const i = job.steps.findIndex((s) => s.state === state);
    if (i >= 0) return i;
  }
  return Math.max(job.steps.filter((s) => s.state !== "pending").length - 1, 0);
}

/** The start of the first stage of the step and, once finished, the end of its last stage. */
export function stepSpan(step: JobStep): { start: string; end: string | null } | null {
  const ran = step.stages.filter((s) => s.startedAt);
  if (!ran[0]?.startedAt) return null;
  return { start: ran[0].startedAt, end: step.state === "running" ? null : ran[ran.length - 1].finishedAt };
}

export function jobText(job: Job): string {
  const stages = job.steps.flatMap((step) => step.stages.filter((s) => s.startedAt).map((s) => [`## ${step.title}: ${s.title}`, ...s.log].join("\n")));
  return [job.title, ...stages, job.error].filter(Boolean).join("\n\n");
}
