import { HoverCard as Primitive } from "radix-ui";
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";
import { surface } from "./overlay";

/** Shows details on hover; meant for extra information that does not need a click. */
export function HoverCard({ content, children, className, side = "bottom" }: { content: ReactNode; children: ReactNode; className?: string; side?: "top" | "bottom" | "left" | "right" }) {
  return (
    <Primitive.Root openDelay={250} closeDelay={80}>
      <Primitive.Trigger asChild>{children}</Primitive.Trigger>
      <Primitive.Portal>
        <Primitive.Content side={side} align="start" sideOffset={6} collisionPadding={12} className={cn(surface, "max-w-96 p-3 text-[13px]", className)}>{content}</Primitive.Content>
      </Primitive.Portal>
    </Primitive.Root>
  );
}
