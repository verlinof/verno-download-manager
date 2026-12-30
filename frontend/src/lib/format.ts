import type { DownloadItem, DownloadStatus } from "../types";

export interface StatusMeta {
  label: string;
  textClass: string;
  barClass: string;
}

export function formatBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let i = 0;
  let val = bytes;
  while (val >= 1024 && i < units.length - 1) {
    val /= 1024;
    i++;
  }
  return `${val >= 10 || i === 0 ? val.toFixed(0) : val.toFixed(1)} ${units[i]}`;
}

export function formatSpeed(bps: number): string {
  if (!bps || bps <= 0) return "0 B/s";
  return `${formatBytes(bps)}/s`;
}

export function formatETA(item: Pick<DownloadItem, "status" | "speed" | "totalSize" | "downloaded">): string {
  if (
    item.status !== "downloading" ||
    !item.speed ||
    item.speed <= 0 ||
    !item.totalSize ||
    item.totalSize <= 0
  ) {
    return "--";
  }
  const remaining = Math.max(0, item.totalSize - item.downloaded);
  const secs = Math.ceil(remaining / item.speed);
  if (secs < 60) return `${secs}s`;
  const mins = Math.floor(secs / 60);
  const remSecs = secs % 60;
  if (mins < 60) return `${mins}m ${remSecs}s`;
  const hrs = Math.floor(mins / 60);
  return `${hrs}h ${mins % 60}m`;
}

export function statusMeta(status: DownloadStatus | string): StatusMeta {
  switch (status) {
    case "downloading":
      return {
        label: "Downloading",
        textClass: "text-[var(--status-downloading-text)]",
        barClass: "bg-[var(--status-downloading-bar)]",
      };
    case "queued":
      return {
        label: "Queued",
        textClass: "text-[var(--status-queued-text)]",
        barClass: "bg-[var(--status-queued-bar)]",
      };
    case "paused":
      return {
        label: "Paused",
        textClass: "text-[var(--status-paused-text)]",
        barClass: "bg-[var(--status-paused-bar)]",
      };
    case "completed":
      return {
        label: "Completed",
        textClass: "text-[var(--status-completed-text)]",
        barClass: "bg-[var(--status-completed-bar)]",
      };
    case "error":
      return {
        label: "Failed",
        textClass: "text-[var(--status-error-text)]",
        barClass: "bg-[var(--status-error-bar)]",
      };
    default:
      return {
        label: status || "Unknown",
        textClass: "text-[var(--status-queued-text)]",
        barClass: "bg-[var(--status-queued-bar)]",
      };
  }
}
