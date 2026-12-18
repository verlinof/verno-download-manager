import { useEffect, useState } from "react";
import { getApp } from "../lib/wails";

export function SettingsModal({ open, config, onClose, onSaved }) {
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

  async function handleSubmit(e) {
    e.preventDefault();
    const app = getApp();
    if (!app) return;
    setError("");
    try {
      const updated = {
        ...(config || {}),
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
    <div className="fixed inset-0 z-50 bg-black/65 flex items-center justify-center p-4" role="dialog" aria-modal="true" aria-labelledby="settings-title">
      <div className="w-full max-w-md rounded-md bg-[#18191C] border border-[#2E3239] overflow-hidden shadow-2xl">
        <div className="px-4 py-2.5 border-b border-[#26292E] flex items-center justify-between bg-[#141518]">
          <h2 id="settings-title" className="text-[13px] font-semibold text-[#F3F4F6]">Settings</h2>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            className="cursor-pointer p-1 rounded text-[#9CA3AF] hover:text-[#F3F4F6] hover:bg-[#22252A] transition-colors duration-150"
          >
            <svg className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M18 6 6 18M6 6l12 12" />
            </svg>
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-4 space-y-3">
          <div>
            <label htmlFor="cfg-savedir" className="block text-xs font-medium text-[#D1D5DB] mb-1">Default save folder</label>
            <div className="flex gap-2">
              <input
                id="cfg-savedir"
                type="text"
                required
                value={saveDir}
                onChange={(e) => setSaveDir(e.target.value)}
                className="flex-1 min-w-0 px-2.5 py-1.5 text-xs rounded bg-[#111214] border border-[#2E3239] text-[#F3F4F6] focus:outline-none focus:border-[#3B82F6]"
              />
              <button
                type="button"
                onClick={handleBrowse}
                className="cursor-pointer px-3 py-1.5 rounded bg-[#22252A] hover:bg-[#2B2F36] border border-[#2F333A] text-xs font-medium text-[#E5E7EB] transition-colors duration-150"
              >
                Browse...
              </button>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label htmlFor="cfg-max-concurrent" className="block text-xs font-medium text-[#D1D5DB] mb-1">Max concurrent</label>
              <input
                id="cfg-max-concurrent"
                type="number"
                min="1"
                max="10"
                required
                value={maxConcurrent}
                onChange={(e) => setMaxConcurrent(e.target.value)}
                className="w-full px-2.5 py-1.5 text-xs rounded bg-[#111214] border border-[#2E3239] text-[#F3F4F6] tabular-nums focus:outline-none focus:border-[#3B82F6]"
              />
            </div>
            <div>
              <label htmlFor="cfg-connections" className="block text-xs font-medium text-[#D1D5DB] mb-1">Connections per file (1–16)</label>
              <input
                id="cfg-connections"
                type="number"
                min="1"
                max="16"
                required
                value={connections}
                onChange={(e) => setConnections(e.target.value)}
                className="w-full px-2.5 py-1.5 text-xs rounded bg-[#111214] border border-[#2E3239] text-[#F3F4F6] tabular-nums focus:outline-none focus:border-[#3B82F6]"
              />
            </div>
          </div>

          <label className="flex items-center gap-2 pt-1 cursor-pointer text-xs text-[#D1D5DB]">
            <input
              type="checkbox"
              checked={minimizeToTray}
              onChange={(e) => setMinimizeToTray(e.target.checked)}
              className="rounded border-[#2E3239] bg-[#111214] text-[#3B82F6] focus:ring-[#3B82F6]"
            />
            <span>Minimize to system tray when closing window</span>
          </label>

          <label className="flex items-center gap-2 cursor-pointer text-xs text-[#D1D5DB]">
            <input
              type="checkbox"
              checked={runOnStartup}
              onChange={(e) => setRunOnStartup(e.target.checked)}
              className="rounded border-[#2E3239] bg-[#111214] text-[#3B82F6] focus:ring-[#3B82F6]"
            />
            <span>Run automatically on Windows startup (minimized to tray)</span>
          </label>

          {error && (
            <p className="text-xs text-red-400 bg-red-500/10 border border-red-500/30 rounded px-2.5 py-1.5">
              {error}
            </p>
          )}

          <div className="pt-3 border-t border-[#26292E] flex justify-end gap-2">
            <button
              type="button"
              onClick={onClose}
              className="cursor-pointer px-3 py-1.5 rounded hover:bg-[#22252A] text-xs font-medium text-[#9CA3AF] hover:text-[#F3F4F6] transition-colors duration-150"
            >
              Cancel
            </button>
            <button
              type="submit"
              className="cursor-pointer px-3.5 py-1.5 rounded bg-[#3B82F6] hover:bg-[#2563EB] text-white font-medium text-xs transition-colors duration-150"
            >
              Save changes
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
