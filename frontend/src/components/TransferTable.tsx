import { FileIcon } from "./FileIcon";
import { formatBytes, formatETA, formatSpeed, statusMeta } from "../lib/format";
import type { DownloadItem } from "../types";

export interface TransferTableProps {
  items: DownloadItem[];
  onSelect: (item: DownloadItem) => void;
  onPause: (id: string) => void;
  onResume: (id: string) => void;
  onOpenFolder: (path: string) => void;
  onDelete: (item: DownloadItem) => void;
  onAddClick: () => void;
}

export function TransferTable({
  items,
  onSelect,
  onPause,
  onResume,
  onOpenFolder,
  onDelete,
  onAddClick,
}: TransferTableProps) {
  return (
    <main className="flex-1 flex flex-col min-w-0 bg-[var(--bg-base)]">
      <div className="grid grid-cols-[minmax(0,1fr)_88px_145px_78px_56px_84px] gap-3 px-4 py-2 border-b border-[var(--border-hairline)] bg-[var(--bg-mist)]/70 text-[11px] font-medium text-[var(--text-muted)] shrink-0">
        <div>File</div>
        <div className="text-right">Size</div>
        <div>Progress</div>
        <div className="text-right">Speed</div>
        <div className="text-right">ETA</div>
        <div className="text-right">Actions</div>
      </div>

      <div className="flex-1 overflow-y-auto">
        {items.length === 0 ? (
          <div
            className="h-full min-h-[280px] flex flex-col items-center justify-center text-center px-6"
            style={{ background: "var(--empty-bg)" }}
          >
            <img src="./icon.png" alt="Verno" className="w-11 h-11 mb-3 opacity-90 drop-shadow-sm" />
            <p className="text-sm font-semibold text-[var(--text-primary)]">No transfers in this view</p>
            <p className="text-xs text-[var(--text-muted)] mt-1 max-w-xs">
              Click Add download to paste a link, or start a download in your browser with the Verno extension enabled.
            </p>
            <button
              type="button"
              onClick={onAddClick}
              className="mt-4 cursor-pointer px-3.5 py-1.5 rounded bg-[var(--accent-sky)] hover:bg-[var(--accent-sky-hover)] text-white text-xs font-medium transition-colors duration-150"
            >
              Add download
            </button>
          </div>
        ) : (
          <div className="divide-y divide-[var(--border-hairline)]">
            {items.map((item) => {
              const pct =
                item.totalSize > 0
                  ? Math.min(100, Math.max(0, (item.downloaded / item.totalSize) * 100))
                  : item.status === "completed"
                    ? 100
                    : 0;
              const pctText = item.totalSize > 0 || item.status === "completed" ? `${pct.toFixed(1)}%` : "--";
              const sizeText =
                item.totalSize > 0
                  ? `${formatBytes(item.downloaded)} / ${formatBytes(item.totalSize)}`
                  : formatBytes(item.downloaded);
              const meta = statusMeta(item.status);
              const isRunning = item.status === "downloading" || item.status === "queued";
              const canResume = item.status === "paused" || item.status === "error";
              const fullPath = item.filePath || item.saveDir || "";

              return (
                <div
                  key={item.id}
                  onClick={() => onSelect(item)}
                  className="cursor-pointer grid grid-cols-[minmax(0,1fr)_88px_145px_78px_56px_84px] gap-3 items-center px-4 py-2.5 hover:bg-[var(--bg-mist)] transition-colors duration-100"
                >
                  <div className="flex items-start gap-2.5 min-w-0">
                    <div className="w-7 h-7 mt-0.5 rounded bg-[var(--bg-mist)] border border-[var(--border-hairline)] flex items-center justify-center shrink-0">
                      <FileIcon filename={item.filename} />
                    </div>
                    <div className="min-w-0">
                      <div className="text-xs font-medium text-[var(--text-primary)] break-all">
                        {item.filename || item.url}
                      </div>
                      <div className="text-[11px] leading-snug mt-0.5">
                        {item.status === "error" && item.error ? (
                          <span className="text-[var(--status-error-text)] break-all">{item.error}</span>
                        ) : (
                          <>
                            <span className={meta.textClass}>{meta.label}</span>{" "}
                            <span className="text-[var(--border-strong)]">/</span>{" "}
                            <span className="text-[var(--text-muted)] break-all">{fullPath}</span>
                          </>
                        )}
                      </div>
                    </div>
                  </div>

                  <div className="text-right text-[11px] text-[var(--text-muted)] tabular-nums truncate" title={sizeText}>
                    {sizeText}
                  </div>

                  <div className="flex items-center gap-2">
                    <div className="flex-1 h-1.5 rounded-sm bg-[var(--bg-elevated)] overflow-hidden">
                      <div className={`h-full transition-all duration-150 ${meta.barClass}`} style={{ width: `${pct.toFixed(2)}%` }} />
                    </div>
                    <span className="w-10 text-right text-[11px] text-[var(--text-secondary)] tabular-nums">{pctText}</span>
                  </div>

                  <div className="text-right text-[11px] text-[var(--text-secondary)] tabular-nums">
                    {item.status === "downloading" ? formatSpeed(item.speed) : "--"}
                  </div>

                  <div className="text-right text-[11px] text-[var(--text-muted)] tabular-nums">
                    {formatETA(item)}
                  </div>

                  <div
                    className="flex items-center justify-end gap-0.5"
                    onClick={(e) => e.stopPropagation()}
                  >
                    {isRunning && (
                      <button
                        type="button"
                        onClick={() => onPause(item.id)}
                        aria-label="Pause"
                        title="Pause"
                        className="cursor-pointer p-1 rounded hover:bg-[var(--bg-elevated)] text-[var(--text-muted)] hover:text-[var(--status-paused-text)] transition-colors duration-150"
                      >
                        <svg className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                          <rect x="6" y="4" width="4" height="16" rx="1" />
                          <rect x="14" y="4" width="4" height="16" rx="1" />
                        </svg>
                      </button>
                    )}

                    {canResume && (
                      <button
                        type="button"
                        onClick={() => onResume(item.id)}
                        aria-label={item.status === "error" ? "Retry" : "Resume"}
                        title={item.status === "error" ? "Retry" : "Resume"}
                        className="cursor-pointer p-1 rounded hover:bg-[var(--bg-elevated)] text-[var(--text-muted)] hover:text-[var(--accent-sky)] transition-colors duration-150"
                      >
                        <svg className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                          <polygon points="6 4 20 12 6 20 6 4" />
                        </svg>
                      </button>
                    )}

                    <button
                      type="button"
                      onClick={() => onOpenFolder(item.filePath || item.saveDir || "")}
                      aria-label="Open folder"
                      title="Open folder"
                      className="cursor-pointer p-1 rounded hover:bg-[var(--bg-elevated)] text-[var(--text-muted)] hover:text-[var(--text-primary)] transition-colors duration-150"
                    >
                      <svg className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                        <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z" />
                      </svg>
                    </button>

                    <button
                      type="button"
                      onClick={() => onDelete(item)}
                      aria-label="Delete"
                      title="Delete"
                      className="cursor-pointer p-1 rounded hover:bg-[var(--bg-elevated)] text-[var(--text-muted)] hover:text-[var(--status-error-text)] transition-colors duration-150"
                    >
                      <svg className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                        <path d="M3 6h18" />
                        <path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6" />
                        <path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2" />
                      </svg>
                    </button>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </main>
  );
}
