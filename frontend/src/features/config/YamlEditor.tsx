import { yaml } from "@codemirror/lang-yaml";
import { oneDarkHighlightStyle } from "@codemirror/theme-one-dark";
import { defaultHighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { EditorState } from "@codemirror/state";
import { Decoration, MatchDecorator, ViewPlugin, type DecorationSet, type ViewUpdate } from "@codemirror/view";
import { basicSetup, EditorView } from "codemirror";
import { useEffect, useRef } from "react";

const look = EditorView.theme({
  "&": { height: "100%", fontSize: "12px", backgroundColor: "transparent" },
  "&.cm-focused": { outline: "none" },
  ".cm-scroller": { fontFamily: "var(--font-mono)" },
  ".cm-gutters": { backgroundColor: "transparent", border: "none", color: "var(--muted-foreground)" },
  ".cm-activeLine, .cm-activeLineGutter": { backgroundColor: "color-mix(in oklab, var(--muted) 50%, transparent)" },
  ".cm-cursor": { borderLeftColor: "var(--foreground)" },
  "&.cm-focused .cm-selectionBackground, .cm-selectionBackground": { backgroundColor: "color-mix(in oklab, var(--ring) 35%, transparent) !important" },
  ".cm-panels": { backgroundColor: "var(--card)", color: "var(--foreground)" },
});

// Keeps keys and passwords hidden while sharing the screen; data-secrets in index.css turns the blurring on and
// off.
const secretLines = new MatchDecorator({
  regexp: /^\s*(?:- )?(?:\w*(?:token|secret|password|key)|clusterid|auth)\s*:\s+(\S.*)$/gi,
  decorate: (add, _from, to, match) => add(to - (match[1]?.length ?? 0), to, Decoration.mark({ class: "cm-secret" })),
});
const secrets = ViewPlugin.fromClass(class {
  marks: DecorationSet;
  constructor(view: EditorView) { this.marks = secretLines.createDeco(view); }
  update(u: ViewUpdate) { this.marks = secretLines.updateDeco(u, this.marks); }
}, { decorations: (v) => v.marks });

/** `initial` is read only on mount; pass a new `key` to the component for new content. */
export function YamlEditor({ initial, onChange }: { initial: string; onChange: (text: string) => void }) {
  const host = useRef<HTMLDivElement>(null);
  const changed = useRef(onChange);
  changed.current = onChange;
  useEffect(() => {
    const dark = document.documentElement.classList.contains("dark");
    const view = new EditorView({
      parent: host.current!,
      state: EditorState.create({
        doc: initial,
        extensions: [
          // The theme colors must come before basicSetup so that they are used instead of its defaults.
          syntaxHighlighting(dark ? oneDarkHighlightStyle : defaultHighlightStyle),
          basicSetup, yaml(), look, secrets,
          EditorView.contentAttributes.of({ "aria-label": "Machine configuration" }),
          EditorView.updateListener.of((u) => u.docChanged && changed.current(u.state.doc.toString())),
        ],
      }),
    });
    return () => view.destroy();
  }, []); // eslint-disable-line
  return <div ref={host} className="h-full overflow-hidden" />;
}
