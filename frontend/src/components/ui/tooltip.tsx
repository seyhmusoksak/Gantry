import { Tooltip as Primitive } from "radix-ui";
import type { ReactElement, ReactNode } from "react";
import { cn } from "@/lib/utils";
import { surface } from "./overlay";

export const TooltipProvider = Primitive.Provider;

export function Tooltip({ content, side = "top", children }: { content: ReactNode; side?: "top" | "bottom" | "left" | "right"; children: ReactElement }) {
  return (
    <Primitive.Root>
      <Primitive.Trigger asChild>{children}</Primitive.Trigger>
      <Primitive.Portal><Primitive.Content side={side} sideOffset={6} collisionPadding={8} className={cn(surface, "max-w-72 rounded-md px-2.5 py-1.5 text-xs")}>{content}</Primitive.Content></Primitive.Portal>
    </Primitive.Root>
  );
}
