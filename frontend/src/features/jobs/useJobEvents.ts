import { useQueryClient } from "@tanstack/react-query";
import { Events } from "@wailsio/runtime";
import { useEffect } from "react";
import { toast } from "sonner";
import { toJob, type Job } from "@/lib/api";
import { keys, refreshCluster } from "@/lib/queries";
import { JobChanged, QuitBlocked } from "../../../bindings/events";

/** Writes the job state coming from Go into the cache; the views read it from there. */
export function useJobEvents() {
  const client = useQueryClient();
  useEffect(() => {
    const offJob = Events.On(JobChanged, ({ data }) => {
      const job = toJob(data);
      client.setQueryData<Job[]>(keys.jobs, (old = []) => [...old.filter((j) => j.clusterId !== job.clusterId), job]);
      if (job.state === "running") return;
      void refreshCluster(client, job.clusterId);
      if (job.state === "succeeded") toast.success(`${job.title} completed`);
      else if (job.state === "failed") toast.error(`${job.title} failed`, { description: job.error, duration: Infinity, closeButton: true });
      else toast.info(`${job.title} stopped`);
    });
    const offQuit = Events.On(QuitBlocked, () => {
      toast.warning("An operation is in progress", { description: "Quitting now could leave the cluster in an incomplete state. Wait for the operation to finish." });
    });
    return () => {
      offJob();
      offQuit();
    };
  }, [client]);
}
