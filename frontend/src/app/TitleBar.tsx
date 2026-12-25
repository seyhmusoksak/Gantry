import { Events } from "@wailsio/runtime";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { useEffect, useState } from "react";
import { Logo } from "@/components/logo";
import { Button } from "@/components/ui/button";
import { Tooltip } from "@/components/ui/tooltip";
import { isMac, pressed, shortcut } from "@/lib/platform";
import { useStored } from "@/lib/storage";

/** On macOS the window buttons sit on top of the content; in full screen they disappear and their space closes. */
function useFullscreen() {
  const [full, setFull] = useState(false);
  useEffect(() => {
    const offs = [
      Events.On(Events.Types.Common.WindowFullscreen, () => setFull(true)),
      Events.On(Events.Types.Common.WindowUnFullscreen, () => setFull(false)),
    ];
    return () => offs.forEach((off) => off());
  }, []);
  return full;
}

/** Whether the sidebar is open, and the space page headers leave on the left while it is closed (--lead). */
export function useSidebar() {
  const [open, change] = useStored("sidebar", true);
  const fullscreen = useFullscreen();
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!pressed(e, "b")) return;
      e.preventDefault();
      change((o) => !o);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [change]);
  const start = fullscreen || !isMac ? 14 : 90;
  return { open, toggle: () => change((o) => !o), start, lead: open ? 0 : start + 150 };
}

/** The fixed area to the right of the window buttons; it stays in place when the sidebar is closed. */
export function TitleBar({ sidebar }: { sidebar: ReturnType<typeof useSidebar> }) {
  const label = sidebar.open ? "Hide sidebar" : "Show sidebar";
  return (
    <div className="drag absolute top-0 left-0 z-40 flex h-13 items-center" style={{ paddingLeft: sidebar.start }}>
      <Tooltip side="bottom" content={<>{label} <kbd className="text-muted-foreground ml-1 font-sans">{shortcut("B")}</kbd></>}>
        <Button variant="ghost" size="icon-xs" className="text-muted-foreground size-7" onClick={sidebar.toggle} aria-label={label} aria-expanded={sidebar.open}>
          {sidebar.open ? <PanelLeftClose className="size-4" /> : <PanelLeftOpen className="size-4" />}
        </Button>
      </Tooltip>
      <Logo className="ml-2 size-4.5" /><span className="plate ml-1.5 text-[15px] leading-none whitespace-nowrap">Gantry</span>
      {!sidebar.open && <span aria-hidden className="bg-foreground/18 ml-3.5 h-4 w-px" />}
    </div>
  );
}
