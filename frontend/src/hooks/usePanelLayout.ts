import { useCallback, useState } from "react";

const STORAGE_KEY = "mobagpdm-panel-layout-v1";

export const SIDEBAR_WIDTH_MIN = 180;
export const SIDEBAR_WIDTH_MAX = 520;
export const SIDEBAR_WIDTH_DEFAULT = 248;

export const FILE_PANEL_WIDTH_MIN = 200;
export const FILE_PANEL_WIDTH_MAX = 640;
export const FILE_PANEL_WIDTH_DEFAULT = 280;

type PanelLayout = {
  sidebarWidth: number;
  filePanelWidth: number;
  sidebarCollapsed: boolean;
  filePanelCollapsed: boolean;
};

function clamp(n: number, min: number, max: number) {
  return Math.min(max, Math.max(min, n));
}

function readStored(): PanelLayout {
  const fallback: PanelLayout = {
    sidebarWidth: SIDEBAR_WIDTH_DEFAULT,
    filePanelWidth: FILE_PANEL_WIDTH_DEFAULT,
    sidebarCollapsed: false,
    filePanelCollapsed: false,
  };
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return fallback;
    const parsed = JSON.parse(raw) as Partial<PanelLayout>;
    return {
      sidebarWidth: clamp(Number(parsed.sidebarWidth) || SIDEBAR_WIDTH_DEFAULT, SIDEBAR_WIDTH_MIN, SIDEBAR_WIDTH_MAX),
      filePanelWidth: clamp(
        Number(parsed.filePanelWidth) || FILE_PANEL_WIDTH_DEFAULT,
        FILE_PANEL_WIDTH_MIN,
        FILE_PANEL_WIDTH_MAX,
      ),
      sidebarCollapsed: Boolean(parsed.sidebarCollapsed),
      filePanelCollapsed: Boolean(parsed.filePanelCollapsed),
    };
  } catch {
    return fallback;
  }
}

export function usePanelLayout() {
  const [layout, setLayout] = useState<PanelLayout>(() => readStored());

  const persist = useCallback((next: PanelLayout) => {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
    } catch {
      /* ignore quota / private mode */
    }
  }, []);

  const patch = useCallback(
    (partial: Partial<PanelLayout>) => {
      setLayout((prev) => {
        const next = { ...prev, ...partial };
        if (partial.sidebarWidth != null) {
          next.sidebarWidth = clamp(partial.sidebarWidth, SIDEBAR_WIDTH_MIN, SIDEBAR_WIDTH_MAX);
        }
        if (partial.filePanelWidth != null) {
          next.filePanelWidth = clamp(partial.filePanelWidth, FILE_PANEL_WIDTH_MIN, FILE_PANEL_WIDTH_MAX);
        }
        persist(next);
        return next;
      });
    },
    [persist],
  );

  const nudgeSidebarWidth = useCallback(
    (deltaX: number) => {
      setLayout((prev) => {
        const next = {
          ...prev,
          sidebarWidth: clamp(prev.sidebarWidth + deltaX, SIDEBAR_WIDTH_MIN, SIDEBAR_WIDTH_MAX),
        };
        return next;
      });
    },
    [],
  );

  const nudgeFilePanelWidth = useCallback((deltaX: number) => {
    setLayout((prev) => ({
      ...prev,
      filePanelWidth: clamp(prev.filePanelWidth - deltaX, FILE_PANEL_WIDTH_MIN, FILE_PANEL_WIDTH_MAX),
    }));
  }, []);

  const flushWidths = useCallback(() => {
    setLayout((prev) => {
      persist(prev);
      return prev;
    });
  }, [persist]);

  return {
    ...layout,
    patch,
    nudgeSidebarWidth,
    nudgeFilePanelWidth,
    flushWidths,
  };
}