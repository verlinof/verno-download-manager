import { useState } from "react";
import { formatBytes, statusMeta } from "../lib/format";
import type { DownloadItem } from "../types";

export interface DetailsModalProps {
  item: DownloadItem | null;
  onClose: () => void;
  onOpenFolder: (path: string) => void;
}

export function DetailsModal({ item, onClose, onOpenFolder }: DetailsModalProps) {
  const [copied, setCopied] = useState(false);

  if (!item) return null;

  const meta = statusMeta(item.status);
  const connCount = item.connections || 1;
  const sourceUrl = item.finalUrl || item.url || "";
  const sizeText =
    item.totalSize > 0
      ? `${formatBytes(item.downloaded)} / ${formatBytes(item.totalSize)}`
      : formatBytes(item.downloaded);

  async function handleCopyUrl() {
    if (!sourceUrl) return;
    try {
      await navigator.clipboard.writeText(sourceUrl);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      setCopied(false);
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4"
      style={{ background: "var(--modal-backdrop)" }}
      role="dialog"
      aria-modal="true"
      aria-labelledby="details-title"
    >
      <div className="w-full max-w-lg h-[460px] max-h-[85vh] flex flex-col rounded-md bg-[var(--bg-base)] border border-[var(--border-hairline)] overflow-hidden shadow-2xl">
        <div className="shrink-0 px-4 py-2.5 border-b border-[var(--border-hairline)] flex items-center justify-between bg-[var(--bg-mist)]">
          <h2 id="details-title" className="text-[13px] font-semibold text-[var(--text-primary)]">Download details</h2>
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

        <div className="flex-1 overflow-y-auto p-4 space-y-3 text-xs">
          <div className="grid grid-cols-[96px_minmax(0,1fr)] gap-y-2 gap-x-3 items-start">
            <span className="text-[var(--text-muted)]">File name</span>
            <span className="text-[var(--text-primary)] font-medium break-all select-text">{item.filename || item.url}</span>

            <span className="text-[var(--text-muted)]">Status</span>
            <span className={meta.textClass}>{meta.label}</span>

            <span className="text-[var(--text-muted)]">Size</span>
            <span className="text-[var(--text-secondary)] tabular-nums">{sizeText}</span>

            <span className="text-[var(--text-muted)]">Connections</span>
            <span className="text-[var(--text-secondary)] tabular-nums">
              {connCount} connection{connCount > 1 ? "s" : ""} · {item.acceptRanges ? "Resumable" : "Single stream"}
            </span>

            <span className="text-[var(--text-muted)]">Save path</span>
            <span className="text-[var(--text-secondary)] break-all select-text">{item.filePath || item.saveDir || "--"}</span>

            <span className="text-[var(--text-muted)]">Source URL</span>
            <div className="flex items-start gap-2 min-w-0">
              <span className="flex-1 text-[var(--text-muted)] break-all select-text">{sourceUrl}</span>
              <button
                type="button"
                onClick={() => void handleCopyUrl()}
                className="shrink-0 cursor-pointer px-2 py-0.5 rounded bg-[var(--bg-mist)] hover:bg-[var(--bg-elevated)] border border-[var(--border-hairline)] text-[11px] text-[var(--text-secondary)]"
              >
                {copied ? "Copied" : "Copy"}
              </button>
            </div>

            <span className="text-[var(--text-muted)]">Updated</span>
            <span className="text-[var(--text-muted)] tabular-nums">
              {item.updatedAt ? new Date(item.updatedAt).toLocaleString() : "--"}
            </span>
          </div>

          {item.status === "error" && item.error && (
            <div className="text-xs text-[var(--status-error-text)] bg-red-500/10 border border-red-500/30 rounded px-2.5 py-1.5 break-all">
              {item.error}
            </div>
          )}

          {Array.isArray(item.chunks) && item.chunks.length > 0 && (
            <div className="space-y-1.5 pt-1">
              <div className="text-[11px] font-medium text-[var(--text-muted)]">Segment progress</div>
              <div className="grid grid-cols-4 gap-1.5">
                {item.chunks.map((c) => {
                  const total = c.end >= c.start ? c.end - c.start + 1 : 0;
                  const pct = total > 0 ? Math.min(100, (c.downloaded / total) * 100) : 0;
                  return (
                    <div key={c.index} className="rounded bg-[var(--bg-mist)] border border-[var(--border-hairline)] px-2 py-1">
                      <div className="flex justify-between text-[10px] text-[var(--text-muted)] tabular-nums mb-1">
                        <span>#{c.index + 1}</span>
                        <span>{pct.toFixed(0)}%</span>
                      </div>
                      <div className="h-1 rounded-sm bg-[var(--bg-elevated)] overflow-hidden">
                        <div className="h-full bg-[var(--accent-aqua)]" style={{ width: `${pct.toFixed(1)}%` }} />
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          )}
        </div>

        <div className="shrink-0 px-4 py-3 border-t border-[var(--border-hairline)] flex items-center justify-end gap-2 bg-[var(--bg-mist)]">
          <button
            type="button"
            onClick={() => onOpenFolder(item.filePath || item.saveDir || "")}
            className="cursor-pointer px-3 py-1.5 rounded bg-[var(--bg-base)] hover:bg-[var(--bg-elevated)] border border-[var(--border-hairline)] text-xs font-medium text-[var(--text-secondary)] transition-colors duration-150"
          >
            Open folder
          </button>
          <button
            type="button"
            onClick={onClose}
            className="cursor-pointer px-3.5 py-1.5 rounded bg-[var(--accent-sky)] hover:bg-[var(--accent-sky-hover)] text-white font-medium text-xs transition-colors duration-150"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
}
