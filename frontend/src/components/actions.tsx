import { MoreHorizontal } from "lucide-react";
import type { ReactElement } from "react";
import type { Icon } from "@/components/panel";
import { Button } from "@/components/ui/button";
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuLabel, ContextMenuTrigger } from "@/components/ui/context-menu";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";

export interface Action { icon: Icon; label: string; onSelect: () => void; destructive?: boolean }

/** The "⋯" menu of a row. ActionContext opens the same actions on right click. */
export function ActionMenu({ label, actions }: { label: string; actions: Action[] }) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild><Button variant="ghost" size="icon-xs" className="text-muted-foreground size-7" aria-label={`Actions for ${label}`}><MoreHorizontal className="size-4" /></Button></DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        {actions.map((a) => <DropdownMenuItem key={a.label} variant={a.destructive ? "destructive" : "default"} onSelect={a.onSelect}><a.icon /> {a.label}</DropdownMenuItem>)}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export function ActionContext({ label, actions, children }: { label: string; actions: Action[]; children: ReactElement }) {
  return (
    <ContextMenu>
      <ContextMenuTrigger asChild>{children}</ContextMenuTrigger>
      <ContextMenuContent>
        <ContextMenuLabel className="max-w-64 truncate">{label}</ContextMenuLabel>
        {actions.map((a) => <ContextMenuItem key={a.label} variant={a.destructive ? "destructive" : "default"} onSelect={a.onSelect}><a.icon /> {a.label}</ContextMenuItem>)}
      </ContextMenuContent>
    </ContextMenu>
  );
}

/** A single-icon button that is always visible in the row. */
export function IconAction({ icon: Icon, label, onClick, disabled }: { icon: Icon; label: string; onClick: () => void; disabled?: boolean }) {
  return <Button variant="ghost" size="icon-xs" className="text-muted-foreground hover:text-foreground size-7" aria-label={label} title={label} disabled={disabled} onClick={onClick}><Icon className="size-4" /></Button>;
}
