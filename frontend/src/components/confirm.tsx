import { useMutation } from "@tanstack/react-query";
import { useCallback, useEffect, useRef, type ReactNode } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api";
import { useBubble } from "./bubble";
import { Notice } from "./notice";

interface Question {
  title: string;
  description?: ReactNode;
  button: string;
  destructive?: boolean;
  /** If the backend wants a risk to be acknowledged, the bubble stays open and the second press calls this with true. */
  run: (acknowledged: boolean) => Promise<unknown>;
}

export function useConfirm() {
  const open = useBubble();
  return useCallback((q: Question) => open(q.title, (close) => <Ask question={q} close={close} />), [open]);
}

function Ask({ question: q, close }: { question: Question; close: () => void }) {
  const shown = useRef(true);
  useEffect(() => { shown.current = true; return () => { shown.current = false; }; }, []);
  const run = useMutation({
    mutationFn: (acknowledged: boolean) => q.run(acknowledged),
    onSuccess: close,
    onError: (e) => { if (!shown.current) toast.error("The operation failed", { description: e.message }); },
  });
  const risky = run.error instanceof ApiError && run.error.code === "risk_not_acknowledged";
  return (
    <div className="grid gap-3">
      <div className="grid gap-1">
        <p className="font-semibold break-words">{q.title}</p>
        {q.description && <p className="text-muted-foreground text-[13px] text-pretty">{q.description}</p>}
      </div>
      {run.error && <Notice tone={risky ? "warn" : "bad"} className="p-2.5">{run.error.message}</Notice>}
      <div className="flex justify-end gap-2">
        <Button size="sm" variant="ghost" onClick={close}>Cancel</Button>
        <Button size="sm" autoFocus variant={q.destructive ? "destructive" : "default"} disabled={run.isPending} onClick={() => run.mutate(risky)}>{run.isPending ? "Working…" : risky ? "Proceed anyway" : q.button}</Button>
      </div>
    </div>
  );
}
