import { Switch as Primitive } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "@/lib/utils";

export function Switch({ className, ...props }: ComponentProps<typeof Primitive.Root>) {
  return (
    <Primitive.Root
      className={cn("bg-input data-[state=checked]:bg-primary focus-visible:ring-ring/50 inline-flex h-4 w-7 shrink-0 items-center rounded-[5px] p-0.5 transition-colors outline-none focus-visible:ring-[3px] disabled:opacity-45", className)}
      {...props}
    >
      <Primitive.Thumb className="bg-foreground data-[state=checked]:bg-primary-foreground block h-3 w-2.5 rounded-[3px] transition-transform data-[state=checked]:translate-x-3.5" />
    </Primitive.Root>
  );
}
