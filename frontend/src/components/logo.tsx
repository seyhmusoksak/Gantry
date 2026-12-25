import { cn } from "@/lib/utils";

/** Gantry: a "G" that wraps its load like a gantry crane; the block in the middle is the container being carried. Source: assets/icon.svg */
export function Logo({ className }: { className?: string }) {
  return (
    <svg viewBox="6 6 52 52" aria-hidden className={cn("shrink-0", className)}>
      <path fill="none" stroke="currentColor" strokeWidth="10" d="M58 13H18a7 7 0 0 0-7 7v24a7 7 0 0 0 7 7h28a7 7 0 0 0 7-7v-2.5" />
      <rect className="fill-brand" x="30" y="26.5" width="28" height="10" rx="1.5" />
    </svg>
  );
}
