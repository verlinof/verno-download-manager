export function formatBytes(bytes) {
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

export function formatSpeed(bps) {
  if (!bps || bps <= 0) return "0 B/s";
  return `${formatBytes(bps)}/s`;
}

export function formatETA(item) {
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

export function statusMeta(status) {
  switch (status) {
    case "downloading":
      return { label: "Downloading", textClass: "text-[#60A5FA]", barClass: "bg-[#3B82F6]" };
    case "queued":
      return { label: "Queued", textClass: "text-[#9CA3AF]", barClass: "bg-[#6B7280]" };
    case "paused":
      return { label: "Paused", textClass: "text-amber-400", barClass: "bg-amber-400" };
    case "completed":
      return { label: "Completed", textClass: "text-emerald-400", barClass: "bg-emerald-500" };
    case "error":
      return { label: "Failed", textClass: "text-red-400", barClass: "bg-red-500" };
    default:
      return { label: status || "Unknown", textClass: "text-[#9CA3AF]", barClass: "bg-[#6B7280]" };
  }
}
