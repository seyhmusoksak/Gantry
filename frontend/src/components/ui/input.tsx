import * as React from "react"
import { cn } from "cn"

function Input({ className, type, ...props }: React.ComponentProps<"input">) {
  return (
    <input
      type={type}
      data-slot="input"
      className={cn(
        "bg-well h-7.5 w-full min-w-0 rounded-[6px] px-2.5 text-[13px] shadow-[inset_0_0_0_1px_var(--input)] transition-shadow outline-none placeholder:text-muted-foreground selection:bg-primary selection:text-primary-foreground disabled:opacity-50",
        "focus-visible:shadow-[inset_0_0_0_1.5px_var(--ring)]",
        "aria-invalid:border-destructive aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40",
        className
      )}
      {...props}
    />
  )
}

export { Input }
