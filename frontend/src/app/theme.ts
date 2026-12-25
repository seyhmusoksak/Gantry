import { useEffect, useState } from "react";

const key = "theme";
const read = () => {
  try {
    return localStorage.getItem(key) !== "light";
  } catch {
    return true;
  }
};

export function useTheme() {
  const [dark, setDark] = useState(read);
  useEffect(() => {
    document.documentElement.classList.toggle("dark", dark);
    try {
      localStorage.setItem(key, dark ? "dark" : "light");
    } catch {
      // If the preference cannot be saved, it still applies for this session.
    }
  }, [dark]);
  return { dark, toggle: () => setDark((d) => !d) };
}
