export interface FileIconProps {
  filename?: string;
}

export function FileIcon({ filename }: FileIconProps) {
  const ext = (filename || "").split(".").pop()?.toLowerCase() ?? "";

  if (["zip", "rar", "7z", "tar", "gz"].includes(ext)) {
    return (
      <svg className="w-4 h-4 text-amber-500" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M21 8v13H3V8" />
        <path d="M1 3h22v5H1z" />
        <path d="M10 12h4" />
      </svg>
    );
  }

  if (["mp4", "mkv", "avi", "mov", "webm"].includes(ext)) {
    return (
      <svg className="w-4 h-4 text-[var(--accent-aqua)]" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <rect x="2" y="4" width="20" height="16" rx="2" />
        <path d="m10 9 5 3-5 3z" />
      </svg>
    );
  }

  if (["exe", "msi", "apk", "iso"].includes(ext)) {
    return (
      <svg className="w-4 h-4 text-[var(--accent-sky)]" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="m12 3 8 4.5v9L12 21l-8-4.5v-9L12 3Z" />
        <path d="M12 12v9" />
        <path d="m20 7.5-8 4.5-8-4.5" />
      </svg>
    );
  }

  return (
    <svg className="w-4 h-4 text-[var(--text-muted)]" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8Z" />
      <path d="M14 2v6h6" />
    </svg>
  );
}
