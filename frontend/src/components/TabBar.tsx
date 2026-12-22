import { useCallback, useEffect, useRef, useState } from "react";
import type { TabState } from "../types";

type DropHint = { id: string; place: "before" | "after" };

export function TabBar({
  tabs,
  activeId,
  onSelect,
  onClose,
  onReorder,
}: {
  tabs: TabState[];
  activeId: string | null;
  onSelect: (id: string) => void;
  onClose: (id: string) => void;
  onReorder?: (fromId: string, targetId: string, place: "before" | "after") => void;
}) {
  const [draggingId, setDraggingId] = useState<string | null>(null);
  const [dropHint, setDropHint] = useState<DropHint | null>(null);
  const activeTabRef = useRef<HTMLButtonElement | null>(null);

  useEffect(() => {
    activeTabRef.current?.scrollIntoView({ inline: "nearest", block: "nearest" });
  }, [activeId]);

  const sessionTabs = tabs.filter((t) => t.kind !== "agent-hub");
  const agentTab = tabs.find((t) => t.kind === "agent-hub");
  const canReorder = Boolean(onReorder) && sessionTabs.length > 1;

  const clearDrag = useCallback(() => {
    setDraggingId(null);
    setDropHint(null);
  }, []);

  const updateDropHint = useCallback((tabId: string, clientX: number, el: HTMLElement) => {
    const rect = el.getBoundingClientRect();
    const place: DropHint["place"] = clientX < rect.left + rect.width / 2 ? "before" : "after";
    setDropHint((prev) => (prev?.id === tabId && prev.place === place ? prev : { id: tabId, place }));
  }, []);

  if (sessionTabs.length === 0 && !agentTab) return null;

  let terminalIndex = 0;
  const renderTab = (t: TabState, { draggable }: { draggable: boolean }) => {
    let label = t.title;
    let icon = "▶";
    if (t.kind === "terminal") {
      terminalIndex += 1;
      label = `${terminalIndex} ${t.title}`;
    } else if (t.kind === "editor") {
      icon = "📝";
    } else if (t.kind === "agent-hub") {
      icon = "🤖";
    }

    const dropBefore = dropHint?.id === t.id && dropHint.place === "before";
    const dropAfter = dropHint?.id === t.id && dropHint.place === "after";

    return (
      <button
        key={t.id}
        type="button"
        ref={t.id === activeId ? activeTabRef : undefined}
        title={t.kind === "agent-hub" ? t.title : `${t.title} (Ctrl+← / Ctrl+→)`}
        className={[
          "tab",
          t.id === activeId ? "active" : "",
          t.kind === "agent-hub" ? "agent-tab" : "",
          draggable && draggingId === t.id ? "tab-dragging" : "",
          dropBefore ? "tab-drop-before" : "",
          dropAfter ? "tab-drop-after" : "",
        ]
          .filter(Boolean)
          .join(" ")}
        draggable={draggable && canReorder}
        onClick={() => onSelect(t.id)}
        onDragStart={(e) => {
          if (!draggable || !canReorder) return;
          if ((e.target as HTMLElement).closest(".tab-close")) {
            e.preventDefault();
            return;
          }
          setDraggingId(t.id);
          e.dataTransfer.effectAllowed = "move";
          e.dataTransfer.setData("text/plain", t.id);
        }}
        onDragOver={(e) => {
          if (!draggable || !canReorder || !draggingId || draggingId === t.id) return;
          e.preventDefault();
          e.dataTransfer.dropEffect = "move";
          updateDropHint(t.id, e.clientX, e.currentTarget);
        }}
        onDrop={(e) => {
          if (!draggable || !canReorder || !draggingId || !onReorder) return;
          e.preventDefault();
          const fromId = draggingId;
          const rect = e.currentTarget.getBoundingClientRect();
          const place: DropHint["place"] = e.clientX < rect.left + rect.width / 2 ? "before" : "after";
          if (fromId !== t.id) onReorder(fromId, t.id, place);
          clearDrag();
        }}
        onDragEnd={clearDrag}
      >
        <span className="tab-icon">{icon}</span>
        <span className="tab-title">{label}</span>
        <span
          className="tab-close"
          role="button"
          tabIndex={-1}
          onClick={(e) => {
            e.stopPropagation();
            onClose(t.id);
          }}
        >
          ×
        </span>
      </button>
    );
  };

  return (
    <div className="tab-bar moba-tabs">
      {sessionTabs.map((t) => renderTab(t, { draggable: true }))}
      {agentTab ? (
        <>
          <span className="tab-bar-sep" aria-hidden />
          {renderTab(agentTab, { draggable: false })}
        </>
      ) : null}
    </div>
  );
}