import { useEffect, useState, type FormEvent } from "react";
import { getApp } from "../lib/wails";
import type { AppConfig } from "../types";

export interface SettingsModalProps {
  open: boolean;
  config: AppConfig | null;
  onClose: () => void;
  onSaved: (config: AppConfig) => void;
}

export function SettingsModal({ open, config, onClose, onSaved }: SettingsModalProps) {
  const [saveDir, setSaveDir] = useState("");
  const [maxConcurrent, setMaxConcurrent] = useState(3);
  const [connections, setConnections] = useState(8);
  const [minimizeToTray, setMinimizeToTray] = useState(true);
  const [runOnStartup, setRunOnStartup] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!open) return;
    setSaveDir(config?.defaultSaveDir || "");
    setMaxConcurrent(config?.maxConcurrent || 3);
    setConnections(config?.connectionsPerFile || 8);
    setMinimizeToTray(config?.minimizeToTray !== false);
    setRunOnStartup(Boolean(config?.runOnStartup));
    setError("");
  }, [open, config]);

  if (!open) return null;

  async function handleBrowse() {
    const app = getApp();
    if (!app) return;
    const dir = await app.SelectSaveDir();
    if (dir) setSaveDir(dir);
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const app = getApp();
    if (!app) return;
    setError("");
    try {
      const updated: AppConfig = {
        ...(config ?? {
          defaultSaveDir: "",
          maxConcurrent: 3,
          connectionsPerFile: 8,
          bridgePort: 19876,
          minimizeToTray: true,
          runOnStartup: false,
        }),
        defaultSaveDir: saveDir.trim(),
        maxConcurrent: Number(maxConcurrent) || 3,
        connectionsPerFile: Number(connections) || 8,
        bridgePort: config?.bridgePort || 19876,
        minimizeToTray,
        runOnStartup,
      };
      await app.SaveConfig(updated);
      onSaved(updated);
      onClose();
    } catch (err) {
      setError(String(err || "Failed to save settings."));
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4"
      style={{ background: "var(--modal-backdrop)" }}
      role="dialog"
      aria-modal="true"
      aria-labelledby="settings-title"
    >
      <div className="w-full max-w-md rounded-md bg-[var(--bg-base)] border border-[var(--border-hairline)] overflow-hidden shadow-2xl">
        <div className="px-4 py-2.5 border-b border-[var(--border-hairline)] flex items-center justify-between bg-[var(--bg-mist)]">
          <h2 id="settings-title" className="text-[13px] font-semibold text-[var(--text-primary)]">Settings</h2>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            className="cursor-pointer p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] transition-colors duration-150"
          >
            <svg className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M18 6 6 18M6 6l12 12" />
            </svg>
          </button>
        </div>

        <form onSubmit={(e) => void handleSubmit(e)} className="p-4 space-y-3">
          <div>
            <label htmlFor="cfg-savedir" className="block text-xs font-medium text-[var(--text-secondary)] mb-1">Default save folder</label>
            <div className="flex gap-2">
              <input
                id="cfg-savedir"
                type="text"
                required
                value={saveDir}
                onChange={(e) => setSaveDir(e.target.value)}
                className="flex-1 min-w-0 px-2.5 py-1.5 text-xs rounded bg-[var(--bg-base)] border border-[var(--border-hairline)] text-[var(--text-primary)] focus:outline-none focus:border-[var(--accent-sky)]"
              />
              <button
                type="button"
                onClick={() => void handleBrowse()}
                className="cursor-pointer px-3 py-1.5 rounded bg-[var(--bg-mist)] hover:bg-[var(--bg-elevated)] border border-[var(--border-hairline)] text-xs font-medium text-[var(--text-secondary)] transition-colors duration-150"
              >
                Browse...
              </button>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label htmlFor="cfg-max-concurrent" className="block text-xs font-medium text-[var(--text-secondary)] mb-1">Max concurrent</label>
              <input
                id="cfg-max-concurrent"
                type="number"
                min="1"
                max="10"
                required
                value={maxConcurrent}
                onChange={(e) => setMaxConcurrent(Number(e.target.value))}
                className="w-full px-2.5 py-1.5 text-xs rounded bg-[var(--bg-base)] border border-[var(--border-hairline)] text-[var(--text-primary)] tabular-nums focus:outline-none focus:border-[var(--accent-sky)]"
              />
            </div>
            <div>
              <label htmlFor="cfg-connections" className="block text-xs font-medium text-[var(--text-secondary)] mb-1">Connections per file (1–16)</label>
              <input
                id="cfg-connections"
                type="number"
                min="1"
                max="16"
                required
                value={connections}
                onChange={(e) => setConnections(Number(e.target.value))}
                className="w-full px-2.5 py-1.5 text-xs rounded bg-[var(--bg-base)] border border-[var(--border-hairline)] text-[var(--text-primary)] tabular-nums focus:outline-none focus:border-[var(--accent-sky)]"
              />
            </div>
          </div>

          <label className="flex items-center gap-2 pt-1 cursor-pointer text-xs text-[var(--text-secondary)]">
            <input
              type="checkbox"
              checked={minimizeToTray}
              onChange={(e) => setMinimizeToTray(e.target.checked)}
              className="rounded border-[var(--border-hairline)] accent-[var(--accent-sky)]"
            />
            <span>Minimize to system tray when closing window</span>
          </label>

          <label className="flex items-center gap-2 cursor-pointer text-xs text-[var(--text-secondary)]">
            <input
              type="checkbox"
              checked={runOnStartup}
              onChange={(e) => setRunOnStartup(e.target.checked)}
              className="rounded border-[var(--border-hairline)] accent-[var(--accent-sky)]"
            />
            <span>Run automatically on Windows startup (minimized to tray)</span>
          </label>

          {error && (
            <p className="text-xs text-[var(--status-error-text)] bg-red-500/10 border border-red-500/30 rounded px-2.5 py-1.5">
              {error}
            </p>
          )}

          <div className="pt-3 border-t border-[var(--border-hairline)] flex justify-end gap-2">
            <button
              type="button"
              onClick={onClose}
              className="cursor-pointer px-3 py-1.5 rounded hover:bg-[var(--bg-elevated)] text-xs font-medium text-[var(--text-muted)] hover:text-[var(--text-primary)] transition-colors duration-150"
            >
              Cancel
            </button>
            <button
              type="submit"
              className="cursor-pointer px-3.5 py-1.5 rounded bg-[var(--accent-sky)] hover:bg-[var(--accent-sky-hover)] text-white font-medium text-xs transition-colors duration-150"
            >
              Save changes
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
