import type { TabState } from "../types";

export function TabBar({
  tabs,
  activeId,
  onSelect,
  onClose,
}: {
  tabs: TabState[];
  activeId: string | null;
  onSelect: (id: string) => void;
  onClose: (id: string) => void;
}) {
  const sessionTabs = tabs.filter((t) => t.kind !== "agent-hub");
  const agentTab = tabs.find((t) => t.kind === "agent-hub");
  if (sessionTabs.length === 0 && !agentTab) return null;

  let terminalIndex = 0;
  const renderTab = (t: TabState) => {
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
    return (
      <button
        key={t.id}
        type="button"
        className={t.id === activeId ? `tab active${t.kind === "agent-hub" ? " agent-tab" : ""}` : `tab${t.kind === "agent-hub" ? " agent-tab" : ""}`}
        onClick={() => onSelect(t.id)}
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
      {sessionTabs.map(renderTab)}
      {agentTab ? (
        <>
          <span className="tab-bar-sep" aria-hidden />
          {renderTab(agentTab)}
        </>
      ) : null}
    </div>
  );
}