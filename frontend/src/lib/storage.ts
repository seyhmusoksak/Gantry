import { useCallback, useState } from "react";

function read<T>(key: string, initial: T): T {
  try {
    return (JSON.parse(localStorage.getItem(key) ?? "null") as T | null) ?? initial;
  } catch {
    return initial;
  }
}

/** Works like useState and remembers the value after the application quits. */
export function useStored<T>(key: string, initial: T) {
  const [value, setValue] = useState(() => read(key, initial));
  const store = useCallback((change: (old: T) => T) => {
    setValue((old) => {
      const next = change(old);
      try {
        localStorage.setItem(key, JSON.stringify(next));
      } catch {
        // If the preference cannot be saved, it still applies for this session.
      }
      return next;
    });
  }, [key]);
  return [value, store] as const;
}
