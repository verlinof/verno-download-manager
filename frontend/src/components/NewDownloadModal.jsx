import { useEffect, useRef, useState } from "react";
import { formatBytes } from "../lib/format";
import { getApp } from "../lib/wails";

export function NewDownloadModal({ open, payload, defaultSaveDir, onClose, onAdded, onUseBrowser }) {
  const [url, setUrl] = useState("");
  const [filename, setFilename] = useState("");
  const [saveDir, setSaveDir] = useState("");
  const [sizeText, setSizeText] = useState("Size: Unknown");
  const [resumeText, setResumeText] = useState("Resume support: Unknown");
  const [probeStatus, setProbeStatus] = useState("");
  const [error, setError] = useState("");

  const editedFilenameRef = useRef(false);
  const probeSeqRef = useRef(0);
  const urlInputRef = useRef(null);
  const filenameInputRef = useRef(null);

  const req = payload?.request || {};
  const isCompact = Boolean(payload?.compact);
  const fromBrowser = Boolean(req.fromBrowser);

  function applyProbe(probe) {
    if (!probe) return;
    if (probe.filename && !editedFilenameRef.current) {
      setFilename(probe.filename);
    }
    setSizeText(probe.totalSize > 0 ? `Size: ${formatBytes(probe.totalSize)}` : "Size: Unknown");
    setResumeText(probe.acceptRanges ? "Resume support: Yes" : "Resume support: No");
  }

  async function runProbe(rawURL, headers) {
    const app = getApp();
    if (!app || !rawURL || !/^https?:\/\/.+/i.test(rawURL.trim())) return;
    const seq = ++probeSeqRef.current;
    setProbeStatus("Checking file...");
    try {
      const res = await app.ProbeURL(rawURL.trim(), headers);
      if (seq !== probeSeqRef.current) return;
      applyProbe(res);
      setProbeStatus("");
    } catch {
      if (seq !== probeSeqRef.current) return;
      setProbeStatus("Check failed");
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
    setError("");

    if (probe && (probe.filename || probe.totalSize > 0 || probe.acceptRanges)) {
      applyProbe(probe);
    } else if (initUrl) {
      runProbe(initUrl, {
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
      runProbe(url, {
        referer: req.referer || "",
        cookie: req.cookie || "",
        userAgent: req.userAgent || "",
      });
    }, 450);
    return () => clearTimeout(timer);
  }, [url]);

  if (!open) return null;

  async function handleSubmit(autoStart) {
    const app = getApp();
    if (!app) return;
    const trimmedUrl = url.trim();
    if (!trimmedUrl) {
      setError("Please enter a valid download URL.");
      return;
    }

    setError("");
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
          ? "fixed inset-0 z-50 bg-[#18191C] flex"
          : "fixed inset-0 z-50 bg-black/65 flex items-center justify-center p-4"
      }
      role="dialog"
      aria-modal="true"
      aria-labelledby="new-dl-title"
    >
      <div
        className={
          isCompact
            ? "w-full h-full bg-[#18191C] flex flex-col overflow-y-auto"
            : "w-full max-w-lg rounded-md bg-[#18191C] border border-[#2E3239] overflow-hidden shadow-2xl"
        }
      >
        {!isCompact && (
          <div className="px-4 py-2.5 border-b border-[#26292E] flex items-center justify-between bg-[#141518]">
            <h2 id="new-dl-title" className="text-[13px] font-semibold text-[#F3F4F6]">
              New download
            </h2>
            <button
              type="button"
              onClick={() => onClose(false)}
              aria-label="Close"
              className="cursor-pointer p-1 rounded text-[#9CA3AF] hover:text-[#F3F4F6] hover:bg-[#22252A] transition-colors duration-150"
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
            handleSubmit(true);
          }}
          className={isCompact ? "p-4 space-y-3 flex-1 flex flex-col justify-between" : "p-4 space-y-3"}
        >
          <div className="space-y-3">
            <div>
              <label htmlFor="nd-url" className="block text-xs font-medium text-[#D1D5DB] mb-1">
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
                className="w-full px-2.5 py-1.5 text-xs rounded bg-[#111214] border border-[#2E3239] text-[#F3F4F6] placeholder-[#6B7280] focus:outline-none focus:border-[#3B82F6]"
              />
            </div>

            <div className="flex items-center gap-3 text-[11px] text-[#9CA3AF] bg-[#141518] border border-[#23262B] rounded px-2.5 py-1.5 tabular-nums">
              <span>{sizeText}</span>
              <span className="text-[#374151]">|</span>
              <span>{resumeText}</span>
              {probeStatus && <span className="ml-auto text-[#60A5FA]">{probeStatus}</span>}
            </div>

            <div>
              <label htmlFor="nd-filename" className="block text-xs font-medium text-[#D1D5DB] mb-1">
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
                className="w-full px-2.5 py-1.5 text-xs rounded bg-[#111214] border border-[#2E3239] text-[#F3F4F6] placeholder-[#6B7280] focus:outline-none focus:border-[#3B82F6]"
              />
            </div>

            <div>
              <label htmlFor="nd-savedir" className="block text-xs font-medium text-[#D1D5DB] mb-1">
                Save to
              </label>
              <div className="flex gap-2">
                <input
                  id="nd-savedir"
                  type="text"
                  value={saveDir}
                  onChange={(e) => setSaveDir(e.target.value)}
                  placeholder="Default downloads folder"
                  className="flex-1 min-w-0 px-2.5 py-1.5 text-xs rounded bg-[#111214] border border-[#2E3239] text-[#F3F4F6] placeholder-[#6B7280] focus:outline-none focus:border-[#3B82F6]"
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

            {error && (
              <p className="text-xs text-red-400 bg-red-500/10 border border-red-500/30 rounded px-2.5 py-1.5">
                {error}
              </p>
            )}
          </div>

          <div className="pt-3 border-t border-[#26292E] flex items-center gap-2">
            {fromBrowser && (
              <button
                type="button"
                onClick={() => onUseBrowser(url.trim())}
                className="cursor-pointer px-2.5 py-1.5 rounded bg-transparent hover:bg-[#22252A] border border-[#2F333A] text-xs font-medium text-[#D1D5DB] transition-colors duration-150"
              >
                Use browser
              </button>
            )}
            <div className="flex-1" />
            <button
              type="button"
              onClick={() => onClose(false)}
              className="cursor-pointer px-3 py-1.5 rounded hover:bg-[#22252A] text-xs font-medium text-[#9CA3AF] hover:text-[#F3F4F6] transition-colors duration-150"
            >
              Cancel
            </button>
            <button
              type="button"
              onClick={() => handleSubmit(false)}
              className="cursor-pointer px-3 py-1.5 rounded bg-[#22252A] hover:bg-[#2B2F36] border border-[#2F333A] text-xs font-medium text-[#E5E7EB] transition-colors duration-150"
            >
              Download later
            </button>
            <button
              type="submit"
              className="cursor-pointer px-3.5 py-1.5 rounded bg-[#3B82F6] hover:bg-[#2563EB] text-white font-medium text-xs transition-colors duration-150"
            >
              Start download
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
