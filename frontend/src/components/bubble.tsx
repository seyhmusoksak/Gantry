import { createContext, useCallback, useContext, useEffect, useRef, useState, type ReactNode } from "react";
import { Popover, PopoverAnchor, PopoverContent } from "@/components/ui/popover";

type Render = (close: () => void) => ReactNode;
interface Bubble { label: string; render: Render; x: number; y: number; key: number }
type Open = (label: string, render: Render) => void;

const Context = createContext<Open | null>(null);

/** Shows small questions and choices next to the clicked spot instead of a dialog in the middle of the screen. */
export function BubbleProvider({ children }: { children: ReactNode }) {
  const pointer = useRef({ x: 0, y: 0 });
  const [shown, setShown] = useState<Bubble | null>(null);
  useEffect(() => {
    const onPointer = (e: PointerEvent) => { pointer.current = { x: e.clientX, y: e.clientY }; };
    // The pointer position means nothing when a key was pressed; the focused element is used instead.
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "Enter" && e.key !== " ") return;
      const box = document.activeElement?.getBoundingClientRect();
      if (box) pointer.current = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
    };
    window.addEventListener("pointerdown", onPointer, true);
    window.addEventListener("keydown", onKey, true);
    return () => { window.removeEventListener("pointerdown", onPointer, true); window.removeEventListener("keydown", onKey, true); };
  }, []);
  const open = useCallback<Open>((label, render) => {
    const at = pointer.current;
    const show = () => setShown({ label, render, ...at, key: Date.now() });
    // Waits until the menu that opened it is gone and has returned focus; otherwise focus escapes from the
    // bubble.
    const deadline = performance.now() + 400;
    const wait = () => (document.querySelector('[role="menu"], [role="dialog"]') && performance.now() < deadline ? requestAnimationFrame(wait) : setTimeout(show, 20));
    requestAnimationFrame(wait);
  }, []);
  const close = useCallback(() => setShown(null), []);
  return (
    <Context value={open}>
      {children}
      {shown && <Surface key={shown.key} bubble={shown} onClose={close} />}
    </Context>
  );
}

function Surface({ bubble: b, onClose }: { bubble: Bubble; onClose: () => void }) {
  const anchor = useRef({ getBoundingClientRect: () => new DOMRect(b.x, b.y, 0, 0) });
  return (
    <Popover open onOpenChange={(o) => !o && onClose()}>
      <PopoverAnchor virtualRef={anchor} />
      <PopoverContent role="dialog" aria-label={b.label} arrow sideOffset={10}>{b.render(onClose)}</PopoverContent>
    </Popover>
  );
}

export function useBubble() {
  const open = useContext(Context);
  if (!open) throw new Error("BubbleProvider is missing");
  return open;
}
