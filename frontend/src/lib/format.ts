/** Date and number format: English, 24-hour clock. */
export const locale = "en-GB";

const units = ["B", "KB", "MB", "GB", "TB"];

export function bytes(n: number): string {
  let i = 0;
  while (n >= 1024 && i < units.length - 1) {
    n /= 1024;
    i++;
  }
  return `${n.toLocaleString(locale, { maximumFractionDigits: n >= 100 || i === 0 ? 0 : 1 })} ${units[i]}`;
}

export const percent = (used: number, total: number) => (total > 0 ? (used / total) * 100 : 0);

export function duration(seconds: number): string {
  const d = Math.floor(seconds / 86400);
  const h = Math.floor((seconds % 86400) / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  if (d) return `${d}d ${h}h`;
  return h ? `${h}h ${m}m` : `${m}m`;
}

/** Writes a number with its noun: 1 pod, 2 pods. */
export const plural = (n: number, one: string) => `${n.toLocaleString(locale)} ${one}${n === 1 ? "" : "s"}`;

export const nodeName = (n: { hostname: string; address: string }) => n.hostname || n.address;

/** The distinct versions in the list; a single value if they are all the same. */
export const versions = (values: string[]) => [...new Set(values.filter(Boolean))].sort();

export const dateTime = (iso: string) => new Date(iso).toLocaleString(locale, { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" });

/** The time between two moments; counts up to now if there is no end. */
export function elapsed(start: string, end: string | null | undefined, now: number): string {
  const s = Math.max(0, Math.floor(((end ? Date.parse(end) : now) - Date.parse(start)) / 1000));
  const m = Math.floor(s / 60);
  if (m >= 60) return `${Math.floor(m / 60)}h ${m % 60}m`;
  return m ? `${m}m ${s % 60}s` : `${s}s`;
}

/** CPU percentage of a single core; a dash until the second sample arrives. */
export const share = (v: number | null) => (v === null ? "–" : `${v.toLocaleString(locale, { maximumFractionDigits: 1 })}%`);
