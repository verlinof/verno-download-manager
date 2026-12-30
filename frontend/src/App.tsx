import { useEffect, useMemo, useState } from "react";
import { Toolbar } from "./components/Toolbar";
import { Sidebar } from "./components/Sidebar";
import { TransferTable } from "./components/TransferTable";
import { NewDownloadModal } from "./components/NewDownloadModal";
import { DetailsModal } from "./components/DetailsModal";
import { SettingsModal } from "./components/SettingsModal";
import { DeleteModal } from "./components/DeleteModal";
import { formatSpeed } from "./lib/format";
import { getApp, getRuntime } from "./lib/wails";
import type {
  AppConfig,
  BridgeNewDownloadPayload,
  DownloadItem,
  FilterKey,
  ThemeMode,
} from "./types";

interface NewDialogState {
  open: boolean;
  payload: BridgeNewDownloadPayload | null;
}

export default function App() {
  const [downloads, setDownloads] = useState<DownloadItem[]>([]);
  const [filter, setFilter] = useState<FilterKey>("all");
  const [search, setSearch] = useState("");
  const [config, setConfig] = useState<AppConfig | null>(null);

  const [theme, setTheme] = useState<ThemeMode>(() => {
    try {
      const saved = window.localStorage.getItem("verno-theme");
      return saved === "dark" ? "dark" : "light";
    } catch {
      return "light";
    }
  });

  useEffect(() => {
    document.documentElement.setAttribute("data-theme", theme);
    try {
      window.localStorage.setItem("verno-theme", theme);
    } catch {
      // ignore storage errors
    }
  }, [theme]);

  const [newDialog, setNewDialog] = useState<NewDialogState>({ open: false, payload: null });
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<DownloadItem | null>(null);
  const [detailsId, setDetailsId] = useState<string | null>(null);

  function upsertDownload(updated: DownloadItem) {
    if (!updated?.id) return;
    setDownloads((prev) => {
      const idx = prev.findIndex((d) => d.id === updated.id);
      if (idx >= 0) {
        const next = [...prev];
        next[idx] = updated;
        return next;
      }
      return [updated, ...prev];
    });
  }

  useEffect(() => {
    const app = getApp();
    const rt = getRuntime();

    if (app) {
      app.GetConfig().then(setConfig).catch(() => {});
      app
        .ListDownloads()
        .then((list) => {
          if (Array.isArray(list)) setDownloads(list);
        })
        .catch(() => {});
    }

    if (rt) {
      rt.EventsOn<DownloadItem>("download:progress", upsertDownload);
      rt.EventsOn<DownloadItem>("download:updated", upsertDownload);
      rt.EventsOn<BridgeNewDownloadPayload>("bridge:new-download", (payload) => {
        setNewDialog({ open: true, payload: payload || {} });
      });
      rt.EventsOn("ui:exit-compact", () => {
        setNewDialog((prev) =>
          prev.open && prev.payload?.compact
            ? { ...prev, payload: { ...prev.payload, compact: false } }
            : prev
        );
      });
    }
  }, []);

  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      if (e.key !== "Escape") return;
      if (newDialog.open) void closeNewDialog(false);
      setSettingsOpen(false);
      setDeleteTarget(null);
      setDetailsId(null);
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [newDialog.open, newDialog.payload]);

  async function closeNewDialog(showMain = false) {
    const wasCompact = Boolean(newDialog.payload?.compact);
    setNewDialog({ open: false, payload: null });
    const app = getApp();
    if (wasCompact && app?.FinishCompactDialog) {
      await app.FinishCompactDialog(Boolean(showMain));
    }
  }

  async function handleUseBrowser(rawURL: string) {
    await closeNewDialog(false);
    const app = getApp();
    if (app && rawURL) {
      await app.UseBrowser(rawURL);
    }
  }

  async function handleOpenSettings() {
    const app = getApp();
    if (app) {
      const cfg = await app.GetConfig().catch(() => null);
      if (cfg) setConfig(cfg);
    }
    setSettingsOpen(true);
  }

  async function handleDeleteConfirm(id: string, deleteFile: boolean) {
    setDeleteTarget(null);
    const app = getApp();
    if (!app) return;
    await app.Delete(id, deleteFile);
    setDownloads((prev) => prev.filter((d) => d.id !== id));
    if (detailsId === id) setDetailsId(null);
  }

  const counts = useMemo<Record<FilterKey, number>>(() => {
    const all = downloads.length;
    const downloading = downloads.filter((d) => d.status === "downloading" || d.status === "queued").length;
    const paused = downloads.filter((d) => d.status === "paused" || d.status === "error").length;
    const completed = downloads.filter((d) => d.status === "completed").length;
    return { all, downloading, paused, completed };
  }, [downloads]);

  const totalSpeed = useMemo(
    () => downloads.filter((d) => d.status === "downloading").reduce((sum, d) => sum + (d.speed || 0), 0),
    [downloads]
  );

  const filteredItems = useMemo(() => {
    const q = search.trim().toLowerCase();
    return downloads.filter((item) => {
      if (filter === "downloading" && item.status !== "downloading" && item.status !== "queued") return false;
      if (filter === "paused" && item.status !== "paused" && item.status !== "error") return false;
      if (filter === "completed" && item.status !== "completed") return false;
      if (q) {
        const name = (item.filename || "").toLowerCase();
        const url = (item.url || "").toLowerCase();
        if (!name.includes(q) && !url.includes(q)) return false;
      }
      return true;
    });
  }, [downloads, filter, search]);

  const detailsItem = useMemo(
    () => downloads.find((d) => d.id === detailsId) || null,
    [downloads, detailsId]
  );

  return (
    <div className="h-screen w-screen overflow-hidden bg-[var(--bg-base)] text-[var(--text-primary)] flex flex-col">
      <Toolbar
        search={search}
        onSearchChange={setSearch}
        onAddClick={() => setNewDialog({ open: true, payload: {} })}
        onPauseAll={() => void getApp()?.PauseAll()}
        onOpenSettings={() => void handleOpenSettings()}
        theme={theme}
        onToggleTheme={() => setTheme((prev) => (prev === "dark" ? "light" : "dark"))}
      />

      <div className="flex-1 flex min-h-0">
        <Sidebar filter={filter} counts={counts} onFilterChange={setFilter} />

        <TransferTable
          items={filteredItems}
          onSelect={(item) => setDetailsId(item.id)}
          onPause={(id) => void getApp()?.Pause(id)}
          onResume={(id) => void getApp()?.StartOrResume(id)}
          onOpenFolder={(path) => void getApp()?.OpenFolder(path)}
          onDelete={(item) => setDeleteTarget(item)}
          onAddClick={() => setNewDialog({ open: true, payload: {} })}
        />
      </div>

      <footer className="h-7 shrink-0 px-3 bg-[var(--bg-mist)] border-t border-[var(--border-hairline)] flex items-center justify-between text-[11px] text-[var(--text-muted)] tabular-nums">
        <div className="flex items-center gap-3">
          <span>
            {counts.downloading > 0
              ? `${counts.all} transfers (${counts.downloading} active)`
              : `${counts.all} transfers`}
          </span>
          <span className="text-[var(--border-strong)]">|</span>
          <span className="inline-flex items-center gap-1.5">
            <span className="w-1.5 h-1.5 rounded-full bg-[var(--accent-aqua)]" aria-hidden="true" />
            <span>Browser integration ready</span>
          </span>
        </div>
        <div>
          <span>Total rate: </span>
          <span className="text-[var(--text-primary)] font-medium">{formatSpeed(totalSpeed)}</span>
        </div>
      </footer>

      <NewDownloadModal
        open={newDialog.open}
        payload={newDialog.payload}
        defaultSaveDir={config?.defaultSaveDir}
        onClose={(showMain) => void closeNewDialog(showMain)}
        onAdded={upsertDownload}
        onUseBrowser={(rawURL) => void handleUseBrowser(rawURL)}
      />

      <DetailsModal
        item={detailsItem}
        onClose={() => setDetailsId(null)}
        onOpenFolder={(path) => void getApp()?.OpenFolder(path)}
      />

      <SettingsModal
        open={settingsOpen}
        config={config}
        onClose={() => setSettingsOpen(false)}
        onSaved={setConfig}
      />

      <DeleteModal
        item={deleteTarget}
        onCancel={() => setDeleteTarget(null)}
        onConfirm={(id, deleteFile) => void handleDeleteConfirm(id, deleteFile)}
      />
    </div>
  );
}
