import { useMutation } from "@tanstack/react-query";
import { ChevronDown, Copy, ExternalLink, KeyRound, SquareTerminal, type LucideIcon } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { api, type Tool } from "@/lib/api";
import { useTools } from "@/lib/queries";
import { copyText } from "@/lib/platform";

export const toolLabels: Record<Tool, string> = { freelens: "Open in Freelens", k9s: "Open in k9s", shell: "Open kubectl terminal" };
export const toolIcons: Record<Tool, LucideIcon> = { freelens: ExternalLink, k9s: SquareTerminal, shell: SquareTerminal };

function useOpenWith(clusterId: string) {
  return useMutation({
    mutationFn: (tool: Tool) => api.openWith(clusterId, tool),
    onError: (e) => toast.error("The application could not be opened", { description: e.message }),
  });
}

export function OpenWith({ clusterId }: { clusterId: string }) {
  const { data: tools = [] } = useTools();
  const open = useOpenWith(clusterId);
  const copy = useMutation({
    mutationFn: async () => {
      const path = await api.exportKubeconfig(clusterId);
      await copyText(path);
      return path;
    },
    onSuccess: (path) => toast.success("kubeconfig path copied", { description: path }),
    onError: (e) => toast.error("The kubeconfig could not be exported", { description: e.message }),
  });
  const [main, ...rest] = tools;

  return (
    <div className="flex">
      {main && (
        <Button size="sm" variant="secondary" className="rounded-r-none" disabled={open.isPending} onClick={() => open.mutate(main)}>
          <ExternalLink /> {open.isPending ? "Opening…" : toolLabels[main]}
        </Button>
      )}
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button size="sm" variant="secondary" className={main ? "rounded-l-none border-l-0 px-2" : ""} aria-label="More tools">
            {!main && <><KeyRound /> Kubernetes access</>} <ChevronDown />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          {rest.map((t) => (
            <DropdownMenuItem key={t} onSelect={() => open.mutate(t)}><SquareTerminal /> {toolLabels[t]}</DropdownMenuItem>
          ))}
          <DropdownMenuItem onSelect={() => copy.mutate()}><Copy /> Copy kubeconfig path</DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  );
}
