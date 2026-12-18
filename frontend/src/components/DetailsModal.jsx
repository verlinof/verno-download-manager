import { useState } from "react";
import { formatBytes, statusMeta } from "../lib/format";

export function DetailsModal({ item, onClose, onOpenFolder }) {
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
    <div className="fixed inset-0 z-50 bg-black/65 flex items-center justify-center p-4" role="dialog" aria-modal="true" aria-labelledby="details-title">
      <div className="w-full max-w-lg h-[460px] max-h-[85vh] flex flex-col rounded-md bg-[#18191C] border border-[#2E3239] overflow-hidden shadow-2xl">
        <div className="shrink-0 px-4 py-2.5 border-b border-[#26292E] flex items-center justify-between bg-[#141518]">
          <h2 id="details-title" className="text-[13px] font-semibold text-[#F3F4F6]">Download details</h2>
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

        <div className="flex-1 overflow-y-auto p-4 space-y-3 text-xs">
          <div className="grid grid-cols-[96px_minmax(0,1fr)] gap-y-2 gap-x-3 items-start">
            <span className="text-[#9CA3AF]">File name</span>
            <span className="text-[#F3F4F6] font-medium break-all select-text">{item.filename || item.url}</span>

            <span className="text-[#9CA3AF]">Status</span>
            <span className={meta.textClass}>{meta.label}</span>

            <span className="text-[#9CA3AF]">Size</span>
            <span className="text-[#D1D5DB] tabular-nums">{sizeText}</span>

            <span className="text-[#9CA3AF]">Connections</span>
            <span className="text-[#D1D5DB] tabular-nums">
              {connCount} connection{connCount > 1 ? "s" : ""} · {item.acceptRanges ? "Resumable" : "Single stream"}
            </span>

            <span className="text-[#9CA3AF]">Save path</span>
            <span className="text-[#D1D5DB] break-all select-text">{item.filePath || item.saveDir || "--"}</span>

            <span className="text-[#9CA3AF]">Source URL</span>
            <div className="flex items-start gap-2 min-w-0">
              <span className="flex-1 text-[#9CA3AF] break-all select-text">{sourceUrl}</span>
              <button
                type="button"
                onClick={handleCopyUrl}
                className="shrink-0 cursor-pointer px-2 py-0.5 rounded bg-[#22252A] hover:bg-[#2B2F36] border border-[#2F333A] text-[11px] text-[#D1D5DB]"
              >
                {copied ? "Copied" : "Copy"}
              </button>
            </div>

            <span className="text-[#9CA3AF]">Updated</span>
            <span className="text-[#9CA3AF] tabular-nums">
              {item.updatedAt ? new Date(item.updatedAt).toLocaleString() : "--"}
            </span>
          </div>

          {item.status === "error" && item.error && (
            <div className="text-xs text-red-400 bg-red-500/10 border border-red-500/30 rounded px-2.5 py-1.5 break-all">
              {item.error}
            </div>
          )}

          {Array.isArray(item.chunks) && item.chunks.length > 0 && (
            <div className="space-y-1.5 pt-1">
              <div className="text-[11px] font-medium text-[#9CA3AF]">Segment progress</div>
              <div className="grid grid-cols-4 gap-1.5">
                {item.chunks.map((c) => {
                  const total = c.end >= c.start ? c.end - c.start + 1 : 0;
                  const pct = total > 0 ? Math.min(100, (c.downloaded / total) * 100) : 0;
                  return (
                    <div key={c.index} className="rounded bg-[#111214] border border-[#26292E] px-2 py-1">
                      <div className="flex justify-between text-[10px] text-[#9CA3AF] tabular-nums mb-1">
                        <span>#{c.index + 1}</span>
                        <span>{pct.toFixed(0)}%</span>
                      </div>
                      <div className="h-1 rounded-sm bg-[#22252A] overflow-hidden">
                        <div className="h-full bg-[#3B82F6]" style={{ width: `${pct.toFixed(1)}%` }} />
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          )}

        </div>

        <div className="shrink-0 px-4 py-3 border-t border-[#26292E] flex items-center justify-end gap-2 bg-[#18191C]">
          <button
            type="button"
            onClick={() => onOpenFolder(item.filePath || item.saveDir || "")}
            className="cursor-pointer px-3 py-1.5 rounded bg-[#22252A] hover:bg-[#2B2F36] border border-[#2F333A] text-xs font-medium text-[#E5E7EB] transition-colors duration-150"
          >
            Open folder
          </button>
          <button
            type="button"
            onClick={onClose}
            className="cursor-pointer px-3.5 py-1.5 rounded bg-[#3B82F6] hover:bg-[#2563EB] text-white font-medium text-xs transition-colors duration-150"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
}
