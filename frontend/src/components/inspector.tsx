import { X } from "lucide-react";
import { useEffect, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

/** Details that open to the right of a list; the list behind stays usable. The parent must be `relative`. */
export function Inspector({ title, subtitle, actions, wide, onClose, children }: { wide?: boolean; title: ReactNode; subtitle?: ReactNode; actions?: ReactNode; onClose: () => void; children: ReactNode }) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape" && !e.defaultPrevented) onClose(); };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);
  return (
    <aside aria-label="Details" className={cn("bg-popover animate-in slide-in-from-right-8 fade-in-0 absolute inset-y-0 right-0 z-20 flex max-w-full min-w-88 flex-col shadow-[-1px_0_0_var(--border),-16px_0_40px_-16px_rgb(0_0_0/0.5)] duration-150", wide ? "w-[min(41rem,75%)]" : "w-[min(34rem,58%)]")}>
      <header className="flex items-start gap-2 p-4 pb-3">
        <div className="min-w-0 flex-1"><h3 className="plate selectable text-[15px] break-words">{title}</h3>{subtitle && <div className="text-muted-foreground selectable mt-0.5 text-[13px] break-words">{subtitle}</div>}</div>
        {actions}
        <Button variant="ghost" size="icon-xs" className="size-7" aria-label="Close details" onClick={onClose}><X className="size-4" /></Button>
      </header>
      <div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-4 pb-4">{children}</div>
    </aside>
  );
}
