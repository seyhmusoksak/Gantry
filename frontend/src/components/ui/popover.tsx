import { Popover as Primitive } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "@/lib/utils";
import { surface } from "./overlay";

export const Popover = Primitive.Root;
export const PopoverTrigger = Primitive.Trigger;
export const PopoverAnchor = Primitive.Anchor;

export function PopoverContent({ className, sideOffset = 7, children, arrow, ...props }: ComponentProps<typeof Primitive.Content> & { arrow?: boolean }) {
  return (
    <Primitive.Portal>
      <Primitive.Content sideOffset={sideOffset} collisionPadding={12} className={cn(surface, "w-80 p-4", className)} {...props}>
        {children}
        {arrow && <Primitive.Arrow width={14} height={7} className="fill-popover" />}
      </Primitive.Content>
    </Primitive.Portal>
  );
}
