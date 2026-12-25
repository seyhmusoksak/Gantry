import { Lamp, type Tone } from "@/components/status";
import type { Check } from "@/lib/api";

const tones: Record<string, Tone> = { ok: "ok", warning: "info", confirm: "warn", blocker: "bad" };

/** The checks made before a job starts, and their results. */
export function Checks({ checks }: { checks: Check[] }) {
  return (
    <ul className="grid gap-2.5">
      {checks.map((c) => (
        <li key={c.title} className="flex items-start gap-3 text-[13px]">
          <Lamp tone={tones[c.level] ?? "idle"} className="mt-0.5" />
          <span className="min-w-0"><span className="block font-medium">{c.title}</span>{c.detail && <span className="text-muted-foreground selectable block text-pretty break-words">{c.detail}</span>}</span>
        </li>
      ))}
    </ul>
  );
}
