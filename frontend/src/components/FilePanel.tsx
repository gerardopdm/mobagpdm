import { useEffect, useRef, useState, type MouseEvent, type PointerEvent as ReactPointerEvent } from "react";
import { OnFileDrop, OnFileDropOff } from "../../wailsjs/runtime/runtime";
import type { FileEntry } from "../types";

const DRAG_THRESHOLD_PX = 6;

export function FilePanel({
  path,
  entries,
  onNavigate,
  onOpenFile,
  onUpload,
  onUploadPaths,
  onDownload,
  onDownloadMany,
  onNativeDrag,
  onRefresh,
  onCollapse,
}: {
  path: string;
  entries: FileEntry[];
  onNavigate: (path: string) => void;
  onOpenFile: (path: string) => void;
  onUpload: () => void;
  onUploadPaths: (localPaths: string[], destDir: string) => void;
  onDownload: (path: string) => void;
  onDownloadMany: (paths: string[]) => void;
  onNativeDrag: (entries: FileEntry[]) => void;
  onRefresh: () => void;
  onCollapse: () => void;
}) {
  const parent = path === "/" ? "/" : path.replace(/\/[^/]+$/, "") || "/";
  const [pathDraft, setPathDraft] = useState(path);
  const [selected, setSelected] = useState<string[]>([]);
  const selectedRef = useRef(selected);
  selectedRef.current = selected;
  const lastClickedRef = useRef<string | null>(null);
  const pathRef = useRef(path);
  pathRef.current = path;
  const entriesRef = useRef(entries);
  entriesRef.current = entries;
  const uploadRef = useRef(onUploadPaths);
  uploadRef.current = onUploadPaths;
  const nativeDragRef = useRef(onNativeDrag);
  nativeDragRef.current = onNativeDrag;
  const pendingDragRef = useRef<{ x: number; y: number; entry: FileEntry } | null>(null);
  const didDragRef = useRef(false);

  useEffect(() => {
    setSelected([]);
    lastClickedRef.current = null;
  }, [path]);

  useEffect(() => {
    setPathDraft(path);
  }, [path]);

  const commitPathDraft = () => {
    let next = pathDraft.trim();
    if (!next) next = "/";
    else if (!next.startsWith("/")) next = `/${next}`;
    setPathDraft(next);
    if (next !== path) onNavigate(next);
  };

  useEffect(() => {
    OnFileDrop((x, y, paths) => {
      const files = (paths ?? []).filter(Boolean);
      if (!files.length) return;
      const el = document.elementFromPoint(x, y);
      const folderEl = (el as HTMLElement | null)?.closest("[data-dir-path]") as HTMLElement | null;
      const dest = folderEl?.dataset.dirPath || pathRef.current;
      uploadRef.current(files, dest);
    }, true);
    return () => OnFileDropOff();
  }, []);

  useEffect(() => {
    const onMove = (e: PointerEvent) => {
      const pending = pendingDragRef.current;
      if (!pending) return;
      if (Math.hypot(e.clientX - pending.x, e.clientY - pending.y) < DRAG_THRESHOLD_PX) return;
      pendingDragRef.current = null;
      didDragRef.current = true;
      const sel = selectedRef.current;
      const items = sel.includes(pending.entry.path)
        ? entriesRef.current.filter((item) => sel.includes(item.path))
        : [pending.entry];
      if (!sel.includes(pending.entry.path)) {
        setSelected([pending.entry.path]);
        lastClickedRef.current = pending.entry.path;
      }
      nativeDragRef.current(items);
    };
    const onUp = () => {
      pendingDragRef.current = null;
    };
    window.addEventListener("pointermove", onMove);
    window.addEventListener("pointerup", onUp);
    window.addEventListener("pointercancel", onUp);
    return () => {
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerup", onUp);
      window.removeEventListener("pointercancel", onUp);
    };
  }, []);

  const selectEntry = (entry: FileEntry, e: MouseEvent) => {
    if (e.shiftKey && lastClickedRef.current) {
      const ids = entries.map((x) => x.path);
      const a = ids.indexOf(lastClickedRef.current);
      const b = ids.indexOf(entry.path);
      if (a >= 0 && b >= 0) {
        const from = Math.min(a, b);
        const to = Math.max(a, b);
        setSelected(ids.slice(from, to + 1));
        return;
      }
    }
    if (e.ctrlKey || e.metaKey) {
      setSelected((prev) => (prev.includes(entry.path) ? prev.filter((p) => p !== entry.path) : [...prev, entry.path]));
      lastClickedRef.current = entry.path;
      return;
    }
    setSelected([entry.path]);
    lastClickedRef.current = entry.path;
  };

  const onItemPointerDown = (e: ReactPointerEvent, entry: FileEntry) => {
    if (e.button !== 0) return;
    if ((e.target as HTMLElement).closest(".icon-btn")) return;
    didDragRef.current = false;
    pendingDragRef.current = { x: e.clientX, y: e.clientY, entry };
  };

  return (
    <aside
      className="file-panel"
      title="Arrastra archivos aquí para subirlos. Arrastra al Explorador para descargarlos."
    >
      <div className="file-toolbar">
        <button
          type="button"
          className="panel-collapse-btn"
          onClick={onCollapse}
          title="Ocultar panel SFTP"
          aria-label="Ocultar panel SFTP"
        >
          »
        </button>
        <button type="button" onClick={() => onNavigate(parent)} disabled={path === "/"}>
          ↑
        </button>
        <input
          type="text"
          className="file-path"
          value={pathDraft}
          onChange={(e) => setPathDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              commitPathDraft();
              e.currentTarget.blur();
            } else if (e.key === "Escape") {
              setPathDraft(path);
              e.currentTarget.blur();
            }
          }}
          onBlur={() => setPathDraft(path)}
          spellCheck={false}
          aria-label="Ruta del directorio remoto"
          title="Escribe la ruta completa y pulsa Enter"
        />
        <button type="button" onClick={onRefresh} title="Actualizar">
          ↻
        </button>
        <button type="button" onClick={onUpload} title="Seleccionar uno o varios archivos">
          Subir
        </button>
        {selected.length > 0 && (
          <button
            type="button"
            title={selected.length > 1 ? `Descargar ${selected.length} elementos` : "Descargar"}
            onClick={() => {
              const only = entries.find((item) => item.path === selected[0]);
              if (selected.length === 1 && only && !only.isDir) onDownload(selected[0]);
              else onDownloadMany(selected);
            }}
          >
            ↓{selected.length > 1 ? selected.length : ""}
          </button>
        )}
      </div>
      {selected.length > 1 && (
        <div className="file-selection-hint">
          {selected.length} seleccionados · Ctrl+clic o Mayús+clic
        </div>
      )}
      <ul className="file-list" onClick={() => setSelected([])}>
        {entries.map((e) => {
          const isSelected = selected.includes(e.path);
          return (
            <li
              key={e.path}
              className={isSelected ? "selected" : undefined}
              data-dir-path={e.isDir ? e.path : undefined}
              onPointerDown={(ev) => onItemPointerDown(ev, e)}
              onClick={(ev) => {
                ev.stopPropagation();
                if (didDragRef.current) {
                  didDragRef.current = false;
                  return;
                }
                selectEntry(e, ev);
              }}
            >
              {e.isDir ? (
                <button
                  type="button"
                  className={`file-entry${isSelected ? " selected" : ""}`}
                  onDoubleClick={() => onNavigate(e.path)}
                >
                  📁 {e.name}
                </button>
              ) : (
                <div className={`file-entry-row${isSelected ? " selected" : ""}`}>
                  <button
                    type="button"
                    className={`file-entry${isSelected ? " selected" : ""}`}
                    onDoubleClick={() => onOpenFile(e.path)}
                  >
                    📄 {e.name}
                  </button>
                  <button
                    type="button"
                    className="icon-btn"
                    title="Descargar"
                    onClick={(ev) => {
                      ev.stopPropagation();
                      const paths = selected.includes(e.path) && selected.length > 1 ? selected : [e.path];
                      if (paths.length > 1) onDownloadMany(paths);
                      else onDownload(e.path);
                    }}
                  >
                    ↓
                  </button>
                </div>
              )}
            </li>
          );
        })}
      </ul>
    </aside>
  );
}
