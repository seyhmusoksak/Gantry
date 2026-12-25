import { Check, Circle, CircleStop, Loader2, X } from "lucide-react";
import { cn } from "@/lib/utils";

export function StateIcon({ state }: { state: string }) {
  const base = "size-4 shrink-0";
  if (state === "running") return <Loader2 aria-label="In progress" className={cn(base, "text-brand animate-spin")} />;
  if (state === "succeeded") return <Check aria-label="Completed" className={cn(base, "text-ok")} />;
  if (state === "failed") return <X aria-label="Failed" className={cn(base, "text-bad")} />;
  if (state === "stopped") return <CircleStop aria-label="Stopped" className={cn(base, "text-muted-foreground")} />;
  return <Circle aria-label="Pending" className={cn(base, "text-muted-foreground/50")} />;
}
