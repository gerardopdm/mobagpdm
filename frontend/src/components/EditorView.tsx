import { useCallback, useEffect, useRef, useState } from "react";
import Editor, { type OnMount } from "@monaco-editor/react";
import { formatAppError } from "../types";

type MonacoStandaloneEditor = {
  getValue: () => string;
  focus: () => void;
  addCommand: (keybinding: number, handler: () => void) => void;
};

type SavePhase = "idle" | "saving" | "ok" | "error";

export function EditorView({
  path,
  value,
  active = false,
  onChange,
  onSave,
}: {
  path: string;
  value: string;
  active?: boolean;
  onChange: (v: string) => void;
  onSave: (content: string) => void | Promise<void>;
}) {
  const editorRef = useRef<MonacoStandaloneEditor | null>(null);
  const onSaveRef = useRef(onSave);
  onSaveRef.current = onSave;
  const [phase, setPhase] = useState<SavePhase>("idle");
  const [errorMsg, setErrorMsg] = useState("");

  const runSave = useCallback(async () => {
    const text = editorRef.current?.getValue() ?? value;
    setPhase("saving");
    setErrorMsg("");
    try {
      await onSaveRef.current(text);
      setPhase("ok");
      window.setTimeout(() => setPhase((p) => (p === "ok" ? "idle" : p)), 2500);
    } catch (e) {
      setPhase("error");
      setErrorMsg(formatAppError(e));
    }
  }, [value]);

  const onMount: OnMount = useCallback((editor, monaco) => {
    editorRef.current = editor;
    editor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyS, () => {
      void runSave();
    });
  }, [runSave]);

  useEffect(() => {
    if (!active) return;
    editorRef.current?.focus();
  }, [active]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") {
        e.preventDefault();
        void runSave();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [runSave]);

  let statusLabel = "";
  if (phase === "saving") statusLabel = "Guardando…";
  else if (phase === "ok") statusLabel = "Guardado";
  else if (phase === "error") statusLabel = errorMsg || "Error al guardar";

  return (
    <div className="editor-pane">
      <div className="editor-toolbar">
        <code>{path}</code>
        <div className="editor-toolbar-actions">
          {statusLabel ? (
            <span className={`editor-save-status editor-save-status--${phase}`}>{statusLabel}</span>
          ) : null}
          <button
            type="button"
            className="primary"
            disabled={phase === "saving"}
            onClick={() => void runSave()}
          >
            {phase === "saving" ? "Guardando…" : "Guardar (Ctrl+S)"}
          </button>
        </div>
      </div>
      <Editor
        height="100%"
        theme="vs-dark"
        defaultLanguage="plaintext"
        value={value}
        onChange={(v) => onChange(v ?? "")}
        onMount={onMount}
        options={{ fontSize: 14, minimap: { enabled: false } }}
      />
    </div>
  );
}