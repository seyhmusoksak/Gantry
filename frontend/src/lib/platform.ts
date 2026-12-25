import { Clipboard } from "@wailsio/runtime";

export const isMac = navigator.userAgent.includes("Mac OS X");

/** How the shortcut is written on this computer: ⌘K or Ctrl+K. */
export const shortcut = (key: string) => (isMac ? `⌘${key}` : `Ctrl+${key}`);

/** Was the shortcut pressed? On Linux Ctrl also belongs to the shell, so it is left to the shell while a terminal has focus. */
export function pressed(e: KeyboardEvent, key: string) {
  if (e.key.toLowerCase() !== key || e.shiftKey || e.altKey) return false;
  if (isMac) return e.metaKey && !e.ctrlKey;
  return e.ctrlKey && !e.metaKey && !(e.target as Element | null)?.closest?.(".xterm");
}

/** Clipboard; accessed through the system because WebKitGTK does not grant pages clipboard permission. */
export const copyText = (text: string) => Clipboard.SetText(text);
export const readClipboard = () => Clipboard.Text();
