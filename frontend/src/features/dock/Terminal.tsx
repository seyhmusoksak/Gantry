import { Events } from "@wailsio/runtime";
import { FitAddon } from "@xterm/addon-fit";
import { Terminal as Xterm, type ITheme } from "@xterm/xterm";
import { RotateCw } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { TerminalData, TerminalEnded } from "../../../bindings/events";
import { Lamp } from "@/components/status";
import { Button } from "@/components/ui/button";
import { api, type TerminalRequest } from "@/lib/api";
import { copyText, isMac, readClipboard } from "@/lib/platform";

export function Terminal({ request, visible, onClose }: { request: TerminalRequest; visible: boolean; onClose: () => void }) {
  const host = useRef<HTMLDivElement>(null);
  const term = useRef<Xterm | null>(null);
  const [ended, setEnded] = useState<{ error: string } | null>(null);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const id = crypto.randomUUID();
    const x = new Xterm({ fontFamily: '"Sometype Mono Variable", ui-monospace, monospace', fontSize: 13, lineHeight: request.dashboard ? 1 : 1.25, cursorBlink: true, scrollback: 10_000, theme: readTheme(), allowTransparency: true, macOptionIsMeta: false });
    const fit = new FitAddon();
    x.loadAddon(fit);
    x.open(host.current!);
    fit.fit();
    term.current = x;
    setEnded(null);

    // Keys are sent in separate calls; to keep their order, each one waits for the previous call to finish.
    let queue = "";
    let sending = false;
    const flush = async () => {
      if (sending) return;
      sending = true;
      while (queue) {
        const data = queue;
        queue = "";
        await api.writeTerminal(id, data).catch(() => {});
      }
      sending = false;
    };
    // On Linux Ctrl+C goes to the shell; copy and paste use Shift, as in other terminals.
    x.attachCustomKeyEventHandler((e) => {
      if (isMac || !e.ctrlKey || !e.shiftKey || !["KeyC", "KeyV"].includes(e.code)) return true;
      e.preventDefault();
      if (e.type === "keydown" && e.code === "KeyC" && x.hasSelection()) void copyText(x.getSelection());
      if (e.type === "keydown" && e.code === "KeyV") void readClipboard().then((text) => x.paste(text));
      return false;
    });
    x.onData((d) => { queue += d; void flush(); });
    x.onResize(({ cols, rows }) => void api.resizeTerminal(id, cols, rows).catch(() => {}));

    const offData = Events.On(TerminalData, ({ data }) => { if (data.id === id) x.write(Uint8Array.from(atob(data.data), (c) => c.charCodeAt(0))); });
    const offEnded = Events.On(TerminalEnded, ({ data }) => { if (data.id === id) { x.options.cursorBlink = false; setEnded({ error: data.error }); } });
    api.openTerminal(id, request, x.cols, x.rows).catch((e: Error) => setEnded({ error: e.message }));

    const resize = new ResizeObserver(() => { if (host.current?.offsetHeight) fit.fit(); });
    resize.observe(host.current!);
    const themed = new MutationObserver(() => { x.options.theme = readTheme(); });
    themed.observe(document.documentElement, { attributeFilter: ["class"] });
    return () => {
      offData(); offEnded(); resize.disconnect(); themed.disconnect();
      void api.closeTerminal(id).catch(() => {});
      x.dispose();
      term.current = null;
    };
  }, [request, attempt]);

  useEffect(() => { if (visible) term.current?.focus(); }, [visible, attempt]);

  return (
    <div className="flex h-full flex-col">
      <div ref={host} className="min-h-0 flex-1" />
      {ended && (
        <div className="bg-card flex shrink-0 items-center gap-3 px-4 py-2 text-[13px]">
          <Lamp tone={ended.error ? "bad" : "idle"} />
          <span className="selectable min-w-0 flex-1 break-words">{ended.error || "Session ended"}</span>
          <Button size="sm" variant="ghost" onClick={onClose}>Close tab</Button>
          <Button size="sm" variant="secondary" onClick={() => setAttempt((a) => a + 1)}><RotateCw /> Reconnect</Button>
        </div>
      )}
    </div>
  );
}

/** xterm understands only rgb; theme colors are painted onto a pixel and read back. */
function readTheme(): ITheme {
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = 1;
  const pen = canvas.getContext("2d", { willReadFrequently: true })!;
  const style = getComputedStyle(document.documentElement);
  const color = (name: string, alpha = "") => {
    pen.clearRect(0, 0, 1, 1);
    pen.fillStyle = style.getPropertyValue(`--${name}`);
    pen.fillRect(0, 0, 1, 1);
    const [r, g, b] = pen.getImageData(0, 0, 1, 1).data;
    return `#${[r, g, b].map((v) => v.toString(16).padStart(2, "0")).join("")}${alpha}`;
  };
  const text = color("foreground");
  const dim = color("muted-foreground");
  return {
    background: "#00000000", foreground: text, cursor: color("brand"), cursorAccent: color("well"), selectionBackground: color("brand", "44"),
    black: color("secondary"), red: color("bad"), green: color("ok"), yellow: color("warn"), blue: color("info"), magenta: color("chart-2"), cyan: color("chart-1"), white: text,
    brightBlack: dim, brightRed: color("bad"), brightGreen: color("ok"), brightYellow: color("warn"), brightBlue: color("info"), brightMagenta: color("chart-2"), brightCyan: color("chart-1"), brightWhite: text,
  };
}
