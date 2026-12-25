import { Plus } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { ClusterSources } from "./ClusterSources";

export function AddCluster({ compact }: { compact?: boolean }) {
  const [open, setOpen] = useState(false);
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        {compact ? (
          <Button variant="ghost" size="icon" className="size-6" aria-label="Add cluster"><Plus className="size-4" /></Button>
        ) : (
          <Button size="sm"><Plus /> Add cluster</Button>
        )}
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add cluster</DialogTitle>
          <DialogDescription>Credentials are stored on this device in a file that only your user account can read.</DialogDescription>
        </DialogHeader>
        <ClusterSources onAdded={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
