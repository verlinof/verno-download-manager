const VERNO_BASE_URL = "http://127.0.0.1:19876";
const CONTEXT_MENU_ID = "download-with-verno";
const REQUEST_TIMEOUT_MS = 2000;

const DEFAULT_SETTINGS = {
  autoIntercept: true,
  minSizeBytes: 1048576, // 1 MB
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

const IGNORED_URL_PREFIXES = ["blob:", "data:", "chrome:", "edge:"];

/**
 * Fetch wrapper with an AbortController timeout.
 */
async function fetchWithTimeout(url, options = {}, timeoutMs = REQUEST_TIMEOUT_MS) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    return await fetch(url, { ...options, signal: controller.signal });
  } finally {
    clearTimeout(timer);
  }
}

/**
 * Read extension settings from chrome.storage.local with defaults.
 */
async function getSettings() {
  const stored = await chrome.storage.local.get(Object.keys(DEFAULT_SETTINGS));
  return {
    autoIntercept:
      typeof stored.autoIntercept === "boolean"
        ? stored.autoIntercept
        : DEFAULT_SETTINGS.autoIntercept,
    minSizeBytes:
      typeof stored.minSizeBytes === "number" && stored.minSizeBytes >= 0
        ? stored.minSizeBytes
        : DEFAULT_SETTINGS.minSizeBytes,
    extensions: Array.isArray(stored.extensions)
      ? stored.extensions
      : DEFAULT_SETTINGS.extensions
  };
}

/**
 * Format all cookies for a given URL as a "name=value; ..." header string.
 */
async function getCookieHeader(url) {
  try {
    const cookies = await chrome.cookies.getAll({ url });
    if (!Array.isArray(cookies) || cookies.length === 0) {
      return "";
    }
    return cookies.map((c) => `${c.name}=${c.value}`).join("; ");
  } catch {
    return "";
  }
}

/**
 * Send a download request to the local Verno Download Manager server.
 * Returns true if the server accepted the request, false otherwise.
 */
async function sendToVerno(url, filename = "", referer = "", fromBrowser = true) {
  try {
    const cookie = await getCookieHeader(url);
    const response = await fetchWithTimeout(`${VERNO_BASE_URL}/download`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json"
      },
      body: JSON.stringify({
        url,
        filename,
        referer,
        cookie,
        userAgent: navigator.userAgent,
        autoStart: false,
        fromBrowser: Boolean(fromBrowser)
      })
    }, 5000);
    return response.ok;
  } catch {
    return false;
  }
}

/**
 * Check if Verno's local HTTP server is reachable.
 */
async function isVernoReachable() {
  try {
    const response = await fetchWithTimeout(`${VERNO_BASE_URL}/health`, {
      method: "GET"
    });
    return response.ok;
  } catch {
    return false;
  }
}

/**
 * Check if a URL is marked for bypass by Verno.
 */
async function isBypassedUrl(url) {
  try {
    const response = await fetchWithTimeout(
      `${VERNO_BASE_URL}/bypass?url=${encodeURIComponent(url)}`,
      { method: "GET" }
    );
    if (!response.ok) {
      return false;
    }
    const data = await response.json();
    return Boolean(data && data.bypass === true);
  } catch {
    return false;
  }
}

/**
 * Extract lowercase file extension (without leading dot) from filename or URL.
 */
function extractExtension(filename, url) {
  const extractFromPath = (path) => {
    if (!path) return "";
    const lastSegment = path.split(/[\\/]/).pop() || "";
    const dotIndex = lastSegment.lastIndexOf(".");
    if (dotIndex <= 0 || dotIndex === lastSegment.length - 1) {
      return "";
    }
    return lastSegment.slice(dotIndex + 1).toLowerCase();
  };

  const fromFilename = extractFromPath(filename);
  if (fromFilename) {
    return fromFilename;
  }

  try {
    const parsed = new URL(url);
    return extractFromPath(parsed.pathname);
  } catch {
    return "";
  }
}

/**
 * Extract just the base filename from a full path if provided.
 */
function extractBasename(filepath) {
  if (!filepath) return "";
  return filepath.split(/[\\/]/).pop() || "";
}

chrome.runtime.onInstalled.addListener(async () => {
  chrome.contextMenus.removeAll(() => {
    chrome.contextMenus.create(
      {
        id: CONTEXT_MENU_ID,
        title: "Download with Verno",
        contexts: ["link", "video", "audio", "image"]
      },
      () => {
        // Ignore duplicate creation warnings if any.
        void chrome.runtime.lastError;
      }
    );
  });

  const existing = await chrome.storage.local.get(Object.keys(DEFAULT_SETTINGS));
  const toSet = {};
  for (const [key, value] of Object.entries(DEFAULT_SETTINGS)) {
    if (existing[key] === undefined) {
      toSet[key] = value;
    }
  }
  if (Object.keys(toSet).length > 0) {
    await chrome.storage.local.set(toSet);
  }
});

chrome.contextMenus.onClicked.addListener(async (info, tab) => {
  if (info.menuItemId !== CONTEXT_MENU_ID) {
    return;
  }

  const targetUrl = info.linkUrl || info.srcUrl;
  if (!targetUrl) {
    return;
  }

  const referer = info.pageUrl || (tab && tab.url) || "";
  await sendToVerno(targetUrl, "", referer, true);
});

chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  if (!message || message.type !== "VERNO_DOWNLOAD_MEDIA") {
    return false;
  }
  const targetUrl = message.url || (sender && sender.tab && sender.tab.url) || "";
  if (!targetUrl) {
    sendResponse({ ok: false });
    return false;
  }
  sendToVerno(targetUrl, "", targetUrl, true)
    .then((ok) => sendResponse({ ok }))
    .catch(() => sendResponse({ ok: false }));
  return true;
});

chrome.downloads.onDeterminingFilename.addListener((item, suggest) => {
  handleDownload(item, suggest);
  return true;
});

async function handleDownload(item, suggest) {
  try {
    const settings = await getSettings();
    if (!settings.autoIntercept) {
      suggest();
      return;
    }

    const url = item.finalUrl || item.url;
    if (!url) {
      suggest();
      return;
    }

    const lowerUrl = url.toLowerCase();
    if (IGNORED_URL_PREFIXES.some((prefix) => lowerUrl.startsWith(prefix))) {
      suggest();
      return;
    }

    if (await isBypassedUrl(url)) {
      suggest();
      return;
    }

    const ext = extractExtension(item.filename, url);
    const normalizedExtensions = new Set(
      settings.extensions
        .map((e) => String(e).trim().replace(/^\./, "").toLowerCase())
        .filter(Boolean)
    );

    const matchesExtension = Boolean(ext && normalizedExtensions.has(ext));
    const matchesSize =
      typeof item.fileSize === "number" &&
      item.fileSize > 0 &&
      item.fileSize >= settings.minSizeBytes;

    if (!matchesExtension && !matchesSize) {
      suggest();
      return;
    }

    const reachable = await isVernoReachable();
    if (!reachable) {
      suggest();
      return;
    }

    try {
      await chrome.downloads.cancel(item.id);
      await chrome.downloads.erase({ id: item.id });
    } catch {
      // Download may have already completed or been removed.
    }

    const filename = extractBasename(item.filename);
    const referer = item.referrer || "";
    await sendToVerno(url, filename, referer, true);
  } catch {
    suggest();
  }
}
