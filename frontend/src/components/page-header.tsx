import { ChevronRight } from "lucide-react";
import type { ReactNode } from "react";

export type Crumb = { label: string; onClick: () => void };

/** path shows where the page is; it is hidden while the sidebar is open because the sidebar already shows it. */
export function PageHeader({ title, path = [], meta, actions }: { title: ReactNode; path?: Crumb[]; meta?: ReactNode; actions?: ReactNode }) {
  return (
    <header className="drag flex min-h-13 shrink-0 items-center justify-between gap-4 pr-6 pl-[max(1.5rem,var(--lead))]">
      <div className="flex min-w-0 items-center gap-3.5">
        <div className="flex min-w-0 items-center">
          {path.length > 0 && (
            <nav aria-label="Location" className="text-muted-foreground hidden min-w-0 items-center text-[13px] in-data-[sidebar=closed]:flex">
              {path.map(({ label, onClick }, i) => (
                <span key={i} className="flex min-w-0 items-center">
                  <button onClick={onClick} className="hover:text-foreground focus-visible:ring-ring/60 truncate rounded-[4px] transition-colors outline-none focus-visible:ring-2">{label}</button>
                  <ChevronRight aria-hidden className="mx-1 size-3.5 shrink-0 opacity-60" />
                </span>
              ))}
            </nav>
          )}
          <h1 className="plate shrink-0 text-lg in-data-[sidebar=closed]:text-[15px]">{title}</h1>
        </div>
        {meta && <span className="flex min-w-0 items-center gap-2 text-[13px]">{meta}</span>}
      </div>
      <div className="flex shrink-0 items-center gap-2">{actions}</div>
    </header>
  );
}
