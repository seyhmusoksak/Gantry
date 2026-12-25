import { X } from "lucide-react";
import { Dialog as Primitive } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "@/lib/utils";

export const Dialog = Primitive.Root;
export const DialogTrigger = Primitive.Trigger;

/** A sheet that slides down from the top edge of the window, like the native macOS sheets. */
export function DialogContent({ className, children, showCloseButton = true, ...props }: ComponentProps<typeof Primitive.Content> & { showCloseButton?: boolean }) {
  return (
    <Primitive.Portal>
      <Primitive.Overlay className="data-[state=open]:animate-in data-[state=open]:fade-in-0 data-[state=closed]:animate-out data-[state=closed]:fade-out-0 fixed inset-0 z-50 bg-[oklch(0.12_0.015_216/0.6)]" />
      <Primitive.Content
        className={cn(
          "bg-popover data-[state=open]:animate-in data-[state=open]:slide-in-from-top-16 data-[state=open]:fade-in-0 data-[state=closed]:animate-out data-[state=closed]:slide-out-to-top-10 data-[state=closed]:fade-out-0 fixed top-0 left-1/2 z-50 grid max-h-[92vh] w-full max-w-[calc(100%-3rem)] -translate-x-1/2 gap-5 overflow-y-auto rounded-b-2xl p-6 pt-7 shadow-[0_24px_64px_-12px_rgb(0_0_0/0.55)] duration-200 outline-none sm:max-w-lg",
          className,
        )}
        {...props}
      >
        {children}
        {showCloseButton && (
          <Primitive.Close className="text-muted-foreground hover:bg-accent hover:text-foreground focus-visible:ring-ring/60 absolute top-5 right-5 grid size-7 place-items-center rounded-md outline-none focus-visible:ring-2">
            <X className="size-4" /><span className="sr-only">Close</span>
          </Primitive.Close>
        )}
      </Primitive.Content>
    </Primitive.Portal>
  );
}

export function DialogHeader({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("grid gap-1.5 pr-8", className)} {...props} />;
}

export function DialogFooter({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("flex justify-end gap-2 pt-1", className)} {...props} />;
}

export function DialogTitle({ className, ...props }: ComponentProps<typeof Primitive.Title>) {
  return <Primitive.Title className={cn("plate text-lg leading-snug", className)} {...props} />;
}

export function DialogDescription({ className, ...props }: ComponentProps<typeof Primitive.Description>) {
  return <Primitive.Description className={cn("text-muted-foreground text-[13px] text-pretty", className)} {...props} />;
}
