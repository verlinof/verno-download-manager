import { useEffect, useRef, useState } from "react";
import { formatBytes } from "../lib/format";
import { getApp, getRuntime } from "../lib/wails";
import type {
  BridgeNewDownloadPayload,
  DownloadItem,
  MediaFormat,
  ProbeResult,
  RequestHeaders,
} from "../types";

export interface NewDownloadModalProps {
  open: boolean;
  payload: BridgeNewDownloadPayload | null;
  defaultSaveDir?: string;
  onClose: (showMain: boolean) => void;
  onAdded: (item: DownloadItem) => void;
  onUseBrowser: (rawURL: string) => void;
}

export function NewDownloadModal({
  open,
  payload,
  defaultSaveDir,
  onClose,
  onAdded,
  onUseBrowser,
}: NewDownloadModalProps) {
  const [url, setUrl] = useState("");
  const [filename, setFilename] = useState("");
  const [saveDir, setSaveDir] = useState("");
  const [sizeText, setSizeText] = useState("Size: Unknown");
  const [resumeText, setResumeText] = useState("Resume support: Unknown");
  const [probeStatus, setProbeStatus] = useState("");
  const [isMedia, setIsMedia] = useState(false);
  const [formats, setFormats] = useState<MediaFormat[]>([]);
  const [selectedFormatId, setSelectedFormatId] = useState("");
  const [error, setError] = useState("");

  const editedFilenameRef = useRef(false);
  const probeSeqRef = useRef(0);
  const urlInputRef = useRef<HTMLInputElement | null>(null);
  const filenameInputRef = useRef<HTMLInputElement | null>(null);

  const req = payload?.request ?? {};
  const isCompact = Boolean(payload?.compact);
  const fromBrowser = Boolean(req.fromBrowser);
  const isChecking =
    probeStatus.startsWith("Checking") || probeStatus.startsWith("First-time setup");

  useEffect(() => {
    if (!open) return;
    const rt = getRuntime();
    if (!rt?.EventsOn) return;
    const off = rt.EventsOn<string>("media:tool-status", (msg) => {
      if (typeof msg === "string" && msg) {
        setProbeStatus(msg);
      }
    });
    return () => {
      if (typeof off === "function") off();
      else if (rt.EventsOff) rt.EventsOff("media:tool-status");
    };
  }, [open]);

  function applyProbe(probe: ProbeResult | null | undefined) {
    if (!probe) return;
    if (probe.filename && !editedFilenameRef.current) {
      setFilename(probe.filename);
    }
    setSizeText(probe.totalSize > 0 ? `Size: ${formatBytes(probe.totalSize)}` : "Size: Unknown");
    setResumeText(probe.acceptRanges ? "Resume support: Yes" : "Resume support: No");
    if (probe.isMedia && Array.isArray(probe.formats) && probe.formats.length > 0) {
      setIsMedia(true);
      setFormats(probe.formats);
      const first = probe.formats[0];
      setSelectedFormatId(first.id);
      setSizeText(first.size && first.size > 0 ? `Est. size: ${formatBytes(first.size)}` : "Est. size: Unknown");
      setResumeText(probe.extractor ? `Source: ${probe.extractor}` : "Source: Media");
    } else {
      setIsMedia(false);
      setFormats([]);
      setSelectedFormatId("");
    }
  }

  function handleFormatChange(nextFormatId: string) {
    setSelectedFormatId(nextFormatId);
    const fmt = formats.find((f) => f.id === nextFormatId);
    if (!fmt) return;
    setSizeText(fmt.size && fmt.size > 0 ? `Est. size: ${formatBytes(fmt.size)}` : "Est. size: Unknown");
    if (filename && fmt.ext) {
      setFilename((prev) => {
        const dot = prev.lastIndexOf(".");
        const base = dot > 0 ? prev.slice(0, dot) : prev;
        return `${base}.${fmt.ext}`;
      });
    }
  }

  async function runProbe(rawURL: string, headers: RequestHeaders) {
    const app = getApp();
    if (!app || !rawURL || !/^https?:\/\/.+/i.test(rawURL.trim())) return;
    const seq = ++probeSeqRef.current;
    const looksLikeMedia = /(?:youtube\.com\/(?:watch|shorts|live|embed)|youtu\.be\/|music\.youtube\.com\/watch)/i.test(rawURL);
    setProbeStatus(looksLikeMedia ? "Checking video (yt-dlp)..." : "Checking file...");
    try {
      const res = await app.ProbeURL(rawURL.trim(), headers);
      if (seq !== probeSeqRef.current) return;
      applyProbe(res);
      setProbeStatus("");
    } catch (err) {
      if (seq !== probeSeqRef.current) return;
      const msg = String(err || "").trim();
      setProbeStatus("Check failed");
      if (msg) setError(msg);
    }
  }

  useEffect(() => {
    if (!open) return;
    const initUrl = req.url || "";
    const probe = payload?.probe || null;

    editedFilenameRef.current = false;
    probeSeqRef.current += 1;

    setUrl(initUrl);
    setFilename(req.filename || probe?.filename || "");
    setSaveDir(req.saveDir || defaultSaveDir || "");
    setSizeText("Size: Unknown");
    setResumeText("Resume support: Unknown");
    setProbeStatus("");
    setIsMedia(false);
    setFormats([]);
    setSelectedFormatId("");
    setError("");

    if (probe && (probe.filename || probe.totalSize > 0 || probe.acceptRanges)) {
      applyProbe(probe);
    } else if (initUrl) {
      void runProbe(initUrl, {
        referer: req.referer || "",
        cookie: req.cookie || "",
        userAgent: req.userAgent || "",
      });
    }

    const timer = setTimeout(() => {
      if (initUrl) filenameInputRef.current?.focus();
      else urlInputRef.current?.focus();
    }, 20);
    return () => clearTimeout(timer);
  }, [open, payload, defaultSaveDir]);

  useEffect(() => {
    if (!open || !url || fromBrowser) return;
    const timer = setTimeout(() => {
      void runProbe(url, {
        referer: req.referer || "",
        cookie: req.cookie || "",
        userAgent: req.userAgent || "",
      });
    }, 450);
    return () => clearTimeout(timer);
  }, [url]);

  if (!open) return null;

  async function handleSubmit(autoStart: boolean) {
    if (isChecking) return;
    const app = getApp();
    if (!app) return;
    const trimmedUrl = url.trim();
    if (!trimmedUrl) {
      setError("Please enter a valid download URL.");
      return;
    }

    setError("");
    const chosenFmt = isMedia ? formats.find((f) => f.id === selectedFormatId) : undefined;
    try {
      const item = await app.AddDownload({
        url: trimmedUrl,
        filename: filename.trim(),
        saveDir: saveDir.trim(),
        referer: req.referer || "",
        cookie: req.cookie || "",
        userAgent: req.userAgent || "",
        autoStart,
        fromBrowser: false,
        isMedia,
        formatId: chosenFmt ? chosenFmt.id : "",
        formatLabel: chosenFmt ? chosenFmt.label : "",
      });
      onAdded(item);
      onClose(false);
    } catch (err) {
      setError(String(err || "Failed to add download."));
    }
  }

  async function handleBrowse() {
    const app = getApp();
    if (!app) return;
    const dir = await app.SelectSaveDir();
    if (dir) setSaveDir(dir);
  }

  return (
    <div
      className={
        isCompact
          ? "fixed inset-0 z-50 bg-[var(--bg-base)] flex"
          : "fixed inset-0 z-50 flex items-center justify-center p-4"
      }
      style={isCompact ? undefined : { background: "var(--modal-backdrop)" }}
      role="dialog"
      aria-modal="true"
      aria-labelledby="new-dl-title"
    >
      <div
        className={
          isCompact
            ? "w-full h-full bg-[var(--bg-base)] flex flex-col overflow-y-auto"
            : "w-full max-w-lg rounded-md bg-[var(--bg-base)] border border-[var(--border-hairline)] overflow-hidden shadow-2xl"
        }
      >
        {!isCompact && (
          <div className="px-4 py-2.5 border-b border-[var(--border-hairline)] flex items-center justify-between bg-[var(--bg-mist)]">
            <h2 id="new-dl-title" className="text-[13px] font-semibold text-[var(--text-primary)]">
              New download
            </h2>
            <button
              type="button"
              onClick={() => onClose(false)}
              aria-label="Close"
              className="cursor-pointer p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] transition-colors duration-150"
            >
              <svg className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                <path d="M18 6 6 18M6 6l12 12" />
              </svg>
            </button>
          </div>
        )}

        <form
          onSubmit={(e) => {
            e.preventDefault();
            void handleSubmit(true);
          }}
          className={isCompact ? "p-4 space-y-3 flex-1 flex flex-col justify-between" : "p-4 space-y-3"}
        >
          <div className="space-y-3">
            <div>
              <label htmlFor="nd-url" className="block text-xs font-medium text-[var(--text-secondary)] mb-1">
                URL
              </label>
              <input
                ref={urlInputRef}
                id="nd-url"
                type="url"
                required
                value={url}
                onChange={(e) => setUrl(e.target.value)}
                placeholder="https://example.com/archive.zip"
                autoComplete="off"
                className="w-full px-2.5 py-1.5 text-xs rounded bg-[var(--bg-base)] border border-[var(--border-hairline)] text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:outline-none focus:border-[var(--accent-sky)]"
              />
            </div>

            <div className="flex items-center gap-3 text-[11px] text-[var(--text-muted)] bg-[var(--bg-sand)] border border-[var(--border-hairline)] rounded px-2.5 py-1.5 tabular-nums">
              <span>{sizeText}</span>
              <span className="text-[var(--border-strong)]">|</span>
              <span>{resumeText}</span>
              {probeStatus && <span className="ml-auto text-[var(--accent-sky)] font-medium">{probeStatus}</span>}
            </div>

            {isMedia && formats.length > 0 && (
              <div>
                <label htmlFor="nd-format" className="block text-xs font-medium text-[var(--text-secondary)] mb-1">
                  Quality / Format
                </label>
                <select
                  id="nd-format"
                  value={selectedFormatId}
                  onChange={(e) => handleFormatChange(e.target.value)}
                  className="w-full px-2.5 py-1.5 text-xs rounded bg-[var(--bg-base)] border border-[var(--border-hairline)] text-[var(--text-primary)] focus:outline-none focus:border-[var(--accent-sky)]"
                >
                  {formats.map((fmt) => (
                    <option key={fmt.id} value={fmt.id}>
                      {fmt.label}{fmt.size && fmt.size > 0 ? ` (~${formatBytes(fmt.size)})` : ""}
                    </option>
                  ))}
                </select>
              </div>
            )}

            <div>
              <label htmlFor="nd-filename" className="block text-xs font-medium text-[var(--text-secondary)] mb-1">
                File name
              </label>
              <input
                ref={filenameInputRef}
                id="nd-filename"
                type="text"
                value={filename}
                onChange={(e) => {
                  editedFilenameRef.current = true;
                  setFilename(e.target.value);
                }}
                placeholder="Auto-detected from URL"
                autoComplete="off"
                className="w-full px-2.5 py-1.5 text-xs rounded bg-[var(--bg-base)] border border-[var(--border-hairline)] text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:outline-none focus:border-[var(--accent-sky)]"
              />
            </div>

            <div>
              <label htmlFor="nd-savedir" className="block text-xs font-medium text-[var(--text-secondary)] mb-1">
                Save to
              </label>
              <div className="flex gap-2">
                <input
                  id="nd-savedir"
                  type="text"
                  value={saveDir}
                  onChange={(e) => setSaveDir(e.target.value)}
                  placeholder="Default downloads folder"
                  className="flex-1 min-w-0 px-2.5 py-1.5 text-xs rounded bg-[var(--bg-base)] border border-[var(--border-hairline)] text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:outline-none focus:border-[var(--accent-sky)]"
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

            {error && (
              <p className="text-xs text-[var(--status-error-text)] bg-red-500/10 border border-red-500/30 rounded px-2.5 py-1.5">
                {error}
              </p>
            )}
          </div>

          <div className="pt-3 border-t border-[var(--border-hairline)] flex items-center gap-2">
            {fromBrowser && (
              <button
                type="button"
                onClick={() => onUseBrowser(url.trim())}
                className="cursor-pointer px-2.5 py-1.5 rounded bg-transparent hover:bg-[var(--bg-elevated)] border border-[var(--border-hairline)] text-xs font-medium text-[var(--text-secondary)] transition-colors duration-150"
              >
                Use browser
              </button>
            )}
            <div className="flex-1" />
            <button
              type="button"
              onClick={() => onClose(false)}
              className="cursor-pointer px-3 py-1.5 rounded hover:bg-[var(--bg-elevated)] text-xs font-medium text-[var(--text-muted)] hover:text-[var(--text-primary)] transition-colors duration-150"
            >
              Cancel
            </button>
            <button
              type="button"
              disabled={isChecking}
              onClick={() => void handleSubmit(false)}
              className="cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed px-3 py-1.5 rounded bg-[var(--bg-mist)] hover:bg-[var(--bg-elevated)] border border-[var(--border-hairline)] text-xs font-medium text-[var(--text-secondary)] transition-colors duration-150"
            >
              Download later
            </button>
            <button
              type="submit"
              disabled={isChecking}
              className="cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed px-3.5 py-1.5 rounded bg-[var(--accent-sky)] hover:bg-[var(--accent-sky-hover)] text-white font-medium text-xs transition-colors duration-150"
            >
              {isChecking
                ? probeStatus.startsWith("First-time setup")
                  ? "Preparing yt-dlp..."
                  : "Checking..."
                : "Start download"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
