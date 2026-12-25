import type { ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Notice } from "./notice";

/** For actions with a large effect or that need an explanation; small ones are confirmed in place with useConfirm. */
export function ConfirmDialog({ title, description, button, destructive, disabled, error, children, onConfirm, onClose }: {
  title: ReactNode; description: ReactNode; button: string; destructive?: boolean; disabled?: boolean; error?: Error | null; children?: ReactNode; onConfirm: () => void; onClose: () => void;
}) {
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent role="alertdialog" showCloseButton={false}>
        <DialogHeader><DialogTitle className="break-words">{title}</DialogTitle><DialogDescription>{description}</DialogDescription></DialogHeader>
        {children}
        {error && <Notice tone="bad">{error.message}</Notice>}
        <DialogFooter>
          <Button variant="secondary" onClick={onClose}>Cancel</Button>
          <Button variant={destructive ? "destructive" : "default"} disabled={disabled} onClick={onConfirm}>{button}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
