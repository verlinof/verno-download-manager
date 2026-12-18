const VERNO_HEALTH_URL = "http://127.0.0.1:19876/health";
const BYTES_PER_MB = 1024 * 1024;

const DEFAULT_SETTINGS = {
  autoIntercept: true,
  minSizeBytes: BYTES_PER_MB,
  extensions: [
    "zip",
    "rar",
    "7z",
    "tar",
    "gz",
    "exe",
    "msi",
    "iso",
    "mp4",
    "mkv",
    "avi",
    "mov",
    "mp3",
    "flac",
    "pdf",
    "apk"
  ]
};

const statusBadge = document.getElementById("status-badge");
const statusText = document.getElementById("status-text");
const autoInterceptInput = document.getElementById("auto-intercept");
const minSizeMbInput = document.getElementById("min-size-mb");
const extensionsInput = document.getElementById("extensions");
const saveBtn = document.getElementById("save-btn");
const saveFeedback = document.getElementById("save-feedback");

let feedbackTimer = null;

function showFeedback(message) {
  saveFeedback.textContent = message;
  if (feedbackTimer) {
    clearTimeout(feedbackTimer);
  }
  feedbackTimer = setTimeout(() => {
    saveFeedback.textContent = "";
  }, 2000);
}

async function checkConnection() {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 1500);

  try {
    const response = await fetch(VERNO_HEALTH_URL, {
      method: "GET",
      signal: controller.signal
    });
    if (response.ok) {
      statusBadge.className = "status-badge status-connected";
      statusText.textContent = "Connected";
      return;
    }
  } catch {
    // Verno is unreachable.
  } finally {
    clearTimeout(timer);
  }

  statusBadge.className = "status-badge status-disconnected";
  statusText.textContent = "Verno not running";
}

function parseExtensions(raw) {
  const seen = new Set();
  for (const part of raw.split(/[\s,]+/)) {
    const cleaned = part.trim().replace(/^\./, "").toLowerCase();
    if (cleaned) {
      seen.add(cleaned);
    }
  }
  return Array.from(seen);
}

async function loadSettings() {
  const stored = await chrome.storage.local.get(Object.keys(DEFAULT_SETTINGS));

  const autoIntercept =
    typeof stored.autoIntercept === "boolean"
      ? stored.autoIntercept
      : DEFAULT_SETTINGS.autoIntercept;

  const minSizeBytes =
    typeof stored.minSizeBytes === "number" && stored.minSizeBytes >= 0
      ? stored.minSizeBytes
      : DEFAULT_SETTINGS.minSizeBytes;

  const extensions = Array.isArray(stored.extensions)
    ? stored.extensions
    : DEFAULT_SETTINGS.extensions;

  autoInterceptInput.checked = autoIntercept;
  minSizeMbInput.value = Number((minSizeBytes / BYTES_PER_MB).toFixed(2)).toString();
  extensionsInput.value = extensions.join(", ");
}

async function saveSettings() {
  const parsedMb = Number.parseFloat(minSizeMbInput.value);
  const minSizeBytes =
    Number.isFinite(parsedMb) && parsedMb >= 0
      ? Math.round(parsedMb * BYTES_PER_MB)
      : DEFAULT_SETTINGS.minSizeBytes;

  const extensions = parseExtensions(extensionsInput.value);

  await chrome.storage.local.set({
    autoIntercept: autoInterceptInput.checked,
    minSizeBytes,
    extensions
  });

  minSizeMbInput.value = Number((minSizeBytes / BYTES_PER_MB).toFixed(2)).toString();
  extensionsInput.value = extensions.join(", ");
  showFeedback("Saved");
}

autoInterceptInput.addEventListener("change", async () => {
  await chrome.storage.local.set({ autoIntercept: autoInterceptInput.checked });
  showFeedback("Saved");
});

saveBtn.addEventListener("click", saveSettings);

document.addEventListener("DOMContentLoaded", () => {
  checkConnection();
  loadSettings();
});
