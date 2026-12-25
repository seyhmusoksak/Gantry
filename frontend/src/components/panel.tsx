import type { LucideIcon } from "lucide-react";
import type { ComponentType, ReactNode } from "react";
import { cn } from "@/lib/utils";

/** A lucide icon, or a drawing such as Logo that takes only className. */
export type Icon = LucideIcon | ComponentType<{ className?: string }>;

/** Section: its title and buttons sit on the background, its content on a surface one tone lighter. */
export function Panel({ title, note, action, children, className, flush, fill }: {
  title?: ReactNode; note?: ReactNode; action?: ReactNode; children: ReactNode; className?: string; flush?: boolean;
  /** The surface fills the full height of the section; when empty, its content is centered. */
  fill?: boolean;
}) {
  return (
    <section className={cn("min-w-0 gap-2.5", fill ? "flex flex-col" : "grid content-start", className)}>
      {(title || action) && (
        <header className="flex min-h-7.5 flex-wrap items-center justify-between gap-x-4 gap-y-2">
          <h2 className="flex min-w-0 items-baseline gap-2.5"><span className="plate text-[14px]">{title}</span>{note && <span className="text-muted-foreground truncate text-[13px] tabular-nums">{note}</span>}</h2>
          {action && <div className="flex min-w-0 items-center gap-2">{action}</div>}
        </header>
      )}
      <div className={cn("bg-card overflow-clip rounded-lg", !flush && "p-4", fill && "flex flex-1 flex-col")}>{children}</div>
    </section>
  );
}

export function Empty({ title, icon: Icon, tone, children }: { title: string; icon?: Icon; tone?: "ok" | "bad"; children?: ReactNode }) {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-1 px-6 py-10 text-center">
      {Icon && <Icon className={cn("mb-2 size-7 stroke-[1.4]", tone === "ok" ? "text-ok" : tone === "bad" ? "text-bad" : "text-muted-foreground")} />}
      <p className="font-medium">{title}</p>
      {children && <div className="text-muted-foreground selectable max-w-md text-[13px] text-pretty">{children}</div>}
    </div>
  );
}
