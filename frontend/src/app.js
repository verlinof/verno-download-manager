(() => {
  const api = () => window.go?.app?.App || window.go?.main?.App;
  const rt = () => window.runtime;

  const state = {
    downloads: [],
    filter: "all",
    search: "",
    config: null,
    newDialog: {
      fromBrowser: false,
      compact: false,
      referer: "",
      cookie: "",
      userAgent: "",
      probeSeq: 0,
    },
    deleteId: null,
  };

  const searchInput = document.getElementById("search-input");
  const totalSpeedEl = document.getElementById("total-speed");
  const statusSummaryEl = document.getElementById("status-summary");
  const downloadListEl = document.getElementById("download-list");
  const emptyStateEl = document.getElementById("empty-state");
  const filterTabs = document.querySelectorAll(".filter-tab");

  const countAllEl = document.getElementById("count-all");
  const countDownloadingEl = document.getElementById("count-downloading");
  const countPausedEl = document.getElementById("count-paused");
  const countCompletedEl = document.getElementById("count-completed");

  const modalNewDl = document.getElementById("modal-new-download");
  const modalNewDlCard = document.getElementById("modal-new-download-card");
  const newDlHeader = document.getElementById("new-dl-header");
  const formNewDl = document.getElementById("form-new-download");
  const ndUrl = document.getElementById("nd-url");
  const ndFilename = document.getElementById("nd-filename");
  const ndSaveDir = document.getElementById("nd-savedir");
  const ndSizeBadge = document.getElementById("nd-size-badge");
  const ndResumeBadge = document.getElementById("nd-resume-badge");
  const ndProbeStatus = document.getElementById("nd-probe-status");
  const ndError = document.getElementById("nd-error");
  const btnNdUseBrowser = document.getElementById("btn-nd-use-browser");

  const modalSettings = document.getElementById("modal-settings");
  const formSettings = document.getElementById("form-settings");
  const cfgSaveDir = document.getElementById("cfg-savedir");
  const cfgMaxConcurrent = document.getElementById("cfg-max-concurrent");
  const cfgConnections = document.getElementById("cfg-connections");
  const cfgMinimizeTray = document.getElementById("cfg-minimize-tray");
  const cfgRunStartup = document.getElementById("cfg-run-startup");
  const cfgError = document.getElementById("cfg-error");

  const modalDelete = document.getElementById("modal-delete");
  const delFilenameEl = document.getElementById("del-filename");
  const delFileDisk = document.getElementById("del-file-disk");

  function formatBytes(bytes) {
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

  function formatSpeed(bps) {
    if (!bps || bps <= 0) return "0 B/s";
    return `${formatBytes(bps)}/s`;
  }

  function formatETA(item) {
    if (item.status !== "downloading" || !item.speed || item.speed <= 0 || !item.totalSize || item.totalSize <= 0) {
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

  function escapeHtml(str) {
    return String(str || "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function fileIconSvg(filename) {
    const ext = (filename || "").split(".").pop().toLowerCase();
    if (["zip", "rar", "7z", "tar", "gz"].includes(ext)) {
      return `<svg class="w-4 h-4 text-amber-400" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 8v13H3V8"/><path d="M1 3h22v5H1z"/><path d="M10 12h4"/></svg>`;
    }
    if (["mp4", "mkv", "avi", "mov", "webm"].includes(ext)) {
      return `<svg class="w-4 h-4 text-sky-400" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="2" y="4" width="20" height="16" rx="2"/><path d="m10 9 5 3-5 3z"/></svg>`;
    }
    if (["exe", "msi", "apk", "iso"].includes(ext)) {
      return `<svg class="w-4 h-4 text-[#60A5FA]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m12 3 8 4.5v9L12 21l-8-4.5v-9L12 3Z"/><path d="M12 12v9"/><path d="m20 7.5-8 4.5-8-4.5"/></svg>`;
    }
    return `<svg class="w-4 h-4 text-[#9CA3AF]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8Z"/><path d="M14 2v6h6"/></svg>`;
  }

  function statusLabel(status) {
    switch (status) {
      case "downloading":
        return `<span class="text-[#60A5FA]">Downloading</span>`;
      case "queued":
        return `<span class="text-[#9CA3AF]">Queued</span>`;
      case "paused":
        return `<span class="text-amber-400">Paused</span>`;
      case "completed":
        return `<span class="text-emerald-400">Completed</span>`;
      case "error":
        return `<span class="text-red-400">Failed</span>`;
      default:
        return `<span class="text-[#9CA3AF]">${escapeHtml(status)}</span>`;
    }
  }

  function progressBarClass(status) {
    switch (status) {
      case "downloading":
        return "bg-[#3B82F6]";
      case "paused":
        return "bg-amber-400";
      case "error":
        return "bg-red-500";
      case "completed":
        return "bg-emerald-500";
      default:
        return "bg-[#6B7280]";
    }
  }

  function updateSummary() {
    const all = state.downloads.length;
    const active = state.downloads.filter((d) => d.status === "downloading" || d.status === "queued").length;
    const paused = state.downloads.filter((d) => d.status === "paused" || d.status === "error").length;
    const completed = state.downloads.filter((d) => d.status === "completed").length;

    countAllEl.textContent = String(all);
    countDownloadingEl.textContent = String(active);
    countPausedEl.textContent = String(paused);
    countCompletedEl.textContent = String(completed);

    const aggSpeed = state.downloads
      .filter((d) => d.status === "downloading")
      .reduce((sum, d) => sum + (d.speed || 0), 0);
    totalSpeedEl.textContent = formatSpeed(aggSpeed);
    statusSummaryEl.textContent = active > 0
      ? `${all} transfers (${active} active)`
      : `${all} transfers`;
  }

  function filteredDownloads() {
    return state.downloads.filter((item) => {
      if (state.filter === "downloading" && item.status !== "downloading" && item.status !== "queued") {
        return false;
      }
      if (state.filter === "paused" && item.status !== "paused" && item.status !== "error") {
        return false;
      }
      if (state.filter === "completed" && item.status !== "completed") {
        return false;
      }
      if (state.search) {
        const q = state.search.toLowerCase();
        const name = (item.filename || "").toLowerCase();
        const url = (item.url || "").toLowerCase();
        if (!name.includes(q) && !url.includes(q)) return false;
      }
      return true;
    });
  }

  function renderDownloads() {
    updateSummary();
    const items = filteredDownloads();
    if (items.length === 0) {
      downloadListEl.innerHTML = "";
      emptyStateEl.classList.remove("hidden");
      return;
    }

    emptyStateEl.classList.add("hidden");
    downloadListEl.innerHTML = items
      .map((item) => {
        const pct = item.totalSize > 0
          ? Math.min(100, Math.max(0, (item.downloaded / item.totalSize) * 100))
          : (item.status === "completed" ? 100 : 0);
        const pctText = item.totalSize > 0 || item.status === "completed" ? `${pct.toFixed(1)}%` : "--";
        const sizeText = item.totalSize > 0
          ? `${formatBytes(item.downloaded)} / ${formatBytes(item.totalSize)}`
          : `${formatBytes(item.downloaded)}`;

        const isRunning = item.status === "downloading" || item.status === "queued";
        const canResume = item.status === "paused" || item.status === "error";

        const primaryBtn = isRunning
          ? `<button type="button" data-action="pause" data-id="${escapeHtml(item.id)}" aria-label="Pause" title="Pause"
               class="cursor-pointer p-1 rounded hover:bg-[#2A2D33] text-[#9CA3AF] hover:text-amber-400 transition-colors duration-150">
               <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="6" y="4" width="4" height="16" rx="1"/><rect x="14" y="4" width="4" height="16" rx="1"/></svg>
             </button>`
          : canResume
            ? `<button type="button" data-action="resume" data-id="${escapeHtml(item.id)}" aria-label="${item.status === "error" ? "Retry" : "Resume"}" title="${item.status === "error" ? "Retry" : "Resume"}"
                 class="cursor-pointer p-1 rounded hover:bg-[#2A2D33] text-[#9CA3AF] hover:text-[#60A5FA] transition-colors duration-150">
                 <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polygon points="6 4 20 12 6 20 6 4"/></svg>
               </button>`
            : "";

        const subText = item.status === "error" && item.error
          ? `<span class="text-red-400 truncate" title="${escapeHtml(item.error)}">${escapeHtml(item.error)}</span>`
          : `${statusLabel(item.status)} <span class="text-[#4B5563]">/</span> <span class="text-[#6B7280] truncate" title="${escapeHtml(item.filePath || item.saveDir)}">${escapeHtml(item.saveDir || "")}</span>`;

        return `
          <div class="grid grid-cols-[minmax(0,1fr)_96px_170px_88px_64px_92px] gap-3 items-center px-4 py-2.5 hover:bg-[#18191C] transition-colors duration-100">
            <div class="flex items-center gap-2.5 min-w-0">
              <div class="w-7 h-7 rounded bg-[#18191C] border border-[#26292E] flex items-center justify-center shrink-0">
                ${fileIconSvg(item.filename)}
              </div>
              <div class="min-w-0">
                <div class="text-xs font-medium text-[#F3F4F6] truncate" title="${escapeHtml(item.filename)}">${escapeHtml(item.filename || item.url)}</div>
                <div class="text-[11px] flex items-center gap-1.5 truncate mt-0.5">${subText}</div>
              </div>
            </div>

            <div class="text-right text-[11px] text-[#9CA3AF] tabular-nums truncate" title="${escapeHtml(sizeText)}">${sizeText}</div>

            <div class="flex items-center gap-2">
              <div class="flex-1 h-1.5 rounded-sm bg-[#22252A] overflow-hidden">
                <div class="h-full transition-all duration-150 ${progressBarClass(item.status)}" style="width: ${pct.toFixed(2)}%"></div>
              </div>
              <span class="w-10 text-right text-[11px] text-[#D1D5DB] tabular-nums">${pctText}</span>
            </div>

            <div class="text-right text-[11px] text-[#D1D5DB] tabular-nums">${item.status === "downloading" ? formatSpeed(item.speed) : "--"}</div>

            <div class="text-right text-[11px] text-[#9CA3AF] tabular-nums">${formatETA(item)}</div>

            <div class="flex items-center justify-end gap-0.5">
              ${primaryBtn}
              <button type="button" data-action="folder" data-id="${escapeHtml(item.id)}" aria-label="Open folder" title="Open folder"
                class="cursor-pointer p-1 rounded hover:bg-[#2A2D33] text-[#9CA3AF] hover:text-[#F3F4F6] transition-colors duration-150">
                <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>
              </button>
              <button type="button" data-action="delete" data-id="${escapeHtml(item.id)}" aria-label="Delete" title="Delete"
                class="cursor-pointer p-1 rounded hover:bg-[#2A2D33] text-[#9CA3AF] hover:text-red-400 transition-colors duration-150">
                <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/></svg>
              </button>
            </div>
          </div>
        `;
      })
      .join("");
  }

  function upsertItem(updated) {
    if (!updated || !updated.id) return;
    const idx = state.downloads.findIndex((d) => d.id === updated.id);
    if (idx >= 0) {
      state.downloads[idx] = updated;
    } else {
      state.downloads.unshift(updated);
    }
    renderDownloads();
  }

  async function refreshDownloads() {
    if (!api()) return;
    try {
      const list = await api().ListDownloads();
      state.downloads = Array.isArray(list) ? list : [];
      renderDownloads();
    } catch (err) {
      console.error("ListDownloads failed:", err);
    }
  }

  async function loadConfig() {
    if (!api()) return null;
    try {
      state.config = await api().GetConfig();
      return state.config;
    } catch (err) {
      console.error("GetConfig failed:", err);
      return null;
    }
  }

  function applyProbeToDialog(probe) {
    if (!probe) return;
    if (probe.filename && !ndFilename.dataset.edited) {
      ndFilename.value = probe.filename;
    }
    ndSizeBadge.textContent = probe.totalSize > 0
      ? `Size: ${formatBytes(probe.totalSize)}`
      : "Size: Unknown";
    ndResumeBadge.textContent = probe.acceptRanges ? "Resume support: Yes" : "Resume support: No";
  }

  async function runProbe(rawURL) {
    if (!api() || !rawURL || !/^https?:\/\/.+/i.test(rawURL.trim())) {
      return;
    }
    const seq = ++state.newDialog.probeSeq;
    ndProbeStatus.textContent = "Checking file...";
    try {
      const res = await api().ProbeURL(rawURL.trim(), {
        referer: state.newDialog.referer,
        cookie: state.newDialog.cookie,
        userAgent: state.newDialog.userAgent,
      });
      if (seq !== state.newDialog.probeSeq) return;
      applyProbeToDialog(res);
      ndProbeStatus.textContent = "";
    } catch {
      if (seq !== state.newDialog.probeSeq) return;
      ndProbeStatus.textContent = "Check failed";
    }
  }

  function setCompactDialogClasses(isCompact) {
    if (isCompact) {
      modalNewDl.className = "fixed inset-0 z-50 bg-[#18191C] flex";
      modalNewDlCard.className = "w-full h-full bg-[#18191C] flex flex-col overflow-y-auto";
      newDlHeader.classList.add("hidden");
      formNewDl.className = "p-4 space-y-3 flex-1 flex flex-col justify-between";
    } else {
      modalNewDl.className = "fixed inset-0 z-50 bg-black/65 flex items-center justify-center p-4";
      modalNewDlCard.className = "w-full max-w-lg rounded-md bg-[#18191C] border border-[#2E3239] overflow-hidden shadow-2xl";
      newDlHeader.classList.remove("hidden");
      formNewDl.className = "p-4 space-y-3";
    }
  }

  async function openNewDownloadDialog(opts = {}) {
    const cfg = state.config || (await loadConfig()) || {};
    const req = opts.request || {};
    const probe = opts.probe || null;

    state.newDialog.fromBrowser = Boolean(req.fromBrowser);
    state.newDialog.compact = Boolean(opts.compact);
    state.newDialog.referer = req.referer || "";
    state.newDialog.cookie = req.cookie || "";
    state.newDialog.userAgent = req.userAgent || "";
    state.newDialog.probeSeq++;

    setCompactDialogClasses(state.newDialog.compact);

    ndUrl.value = req.url || "";
    ndFilename.value = req.filename || (probe && probe.filename) || "";
    delete ndFilename.dataset.edited;
    ndSaveDir.value = req.saveDir || cfg.defaultSaveDir || "";
    ndSizeBadge.textContent = "Size: Unknown";
    ndResumeBadge.textContent = "Resume support: Unknown";
    ndProbeStatus.textContent = "";
    ndError.classList.add("hidden");
    ndError.textContent = "";

    if (probe && (probe.filename || probe.totalSize > 0 || probe.acceptRanges)) {
      applyProbeToDialog(probe);
    } else if (ndUrl.value) {
      runProbe(ndUrl.value);
    }

    if (state.newDialog.fromBrowser) {
      btnNdUseBrowser.classList.remove("hidden");
    } else {
      btnNdUseBrowser.classList.add("hidden");
    }

    modalNewDl.classList.remove("hidden");
    setTimeout(() => (ndUrl.value ? ndFilename.focus() : ndUrl.focus()), 20);
  }

  async function closeNewDownloadDialog(showMain = false) {
    const wasCompact = state.newDialog.compact;
    state.newDialog.compact = false;
    setCompactDialogClasses(false);
    modalNewDl.classList.add("hidden");
    if (wasCompact && api() && api().FinishCompactDialog) {
      await api().FinishCompactDialog(Boolean(showMain));
    }
  }

  async function submitNewDownload(autoStart) {
    if (!api()) return;
    const rawURL = ndUrl.value.trim();
    if (!rawURL) {
      ndError.textContent = "Please enter a valid download URL.";
      ndError.classList.remove("hidden");
      return;
    }

    ndError.classList.add("hidden");
    try {
      const item = await api().AddDownload({
        url: rawURL,
        filename: ndFilename.value.trim(),
        saveDir: ndSaveDir.value.trim(),
        referer: state.newDialog.referer,
        cookie: state.newDialog.cookie,
        userAgent: state.newDialog.userAgent,
        autoStart,
        fromBrowser: false,
      });
      upsertItem(item);
      closeNewDownloadDialog();
    } catch (err) {
      ndError.textContent = String(err || "Failed to add download.");
      ndError.classList.remove("hidden");
    }
  }

  async function openSettingsModal() {
    const cfg = (await loadConfig()) || {};
    cfgSaveDir.value = cfg.defaultSaveDir || "";
    cfgMaxConcurrent.value = cfg.maxConcurrent || 3;
    cfgConnections.value = cfg.connectionsPerFile || 8;
    cfgMinimizeTray.checked = cfg.minimizeToTray !== false;
    cfgRunStartup.checked = Boolean(cfg.runOnStartup);
    cfgError.classList.add("hidden");
    modalSettings.classList.remove("hidden");
  }

  function closeSettingsModal() {
    modalSettings.classList.add("hidden");
  }

  function openDeleteModal(item) {
    state.deleteId = item.id;
    delFilenameEl.textContent = item.filename || item.url;
    delFileDisk.checked = false;
    modalDelete.classList.remove("hidden");
  }

  function closeDeleteModal() {
    state.deleteId = null;
    modalDelete.classList.add("hidden");
  }

  filterTabs.forEach((tab) => {
    tab.addEventListener("click", () => {
      state.filter = tab.dataset.filter || "all";
      filterTabs.forEach((t) => {
        const active = t === tab;
        t.classList.toggle("bg-[#22252A]", active);
        t.classList.toggle("text-[#F3F4F6]", active);
        t.classList.toggle("text-[#9CA3AF]", !active);
      });
      renderDownloads();
    });
  });

  searchInput.addEventListener("input", () => {
    state.search = searchInput.value.trim();
    renderDownloads();
  });

  document.getElementById("btn-add-url").addEventListener("click", () => openNewDownloadDialog());
  document.getElementById("btn-empty-add").addEventListener("click", () => openNewDownloadDialog());
  document.getElementById("btn-pause-all").addEventListener("click", async () => {
    if (api()) await api().PauseAll();
  });
  document.getElementById("btn-settings").addEventListener("click", openSettingsModal);

  downloadListEl.addEventListener("click", async (e) => {
    const btn = e.target.closest("button[data-action]");
    if (!btn || !api()) return;
    const id = btn.dataset.id;
    const action = btn.dataset.action;
    const item = state.downloads.find((d) => d.id === id);

    try {
      if (action === "pause") {
        await api().Pause(id);
      } else if (action === "resume") {
        await api().StartOrResume(id);
      } else if (action === "folder" && item) {
        await api().OpenFolder(item.filePath || item.saveDir || "");
      } else if (action === "delete" && item) {
        openDeleteModal(item);
      }
    } catch (err) {
      console.error(`Action ${action} failed:`, err);
    }
  });

  let probeTimer = null;
  ndUrl.addEventListener("input", () => {
    clearTimeout(probeTimer);
    probeTimer = setTimeout(() => runProbe(ndUrl.value), 450);
  });
  ndFilename.addEventListener("input", () => {
    ndFilename.dataset.edited = "1";
  });

  document.getElementById("btn-nd-browse").addEventListener("click", async () => {
    if (!api()) return;
    const dir = await api().SelectSaveDir();
    if (dir) ndSaveDir.value = dir;
  });
  document.getElementById("btn-close-new-dl").addEventListener("click", closeNewDownloadDialog);
  document.getElementById("btn-nd-cancel").addEventListener("click", closeNewDownloadDialog);
  document.getElementById("btn-nd-later").addEventListener("click", () => submitNewDownload(false));
  formNewDl.addEventListener("submit", (e) => {
    e.preventDefault();
    submitNewDownload(true);
  });
  btnNdUseBrowser.addEventListener("click", async () => {
    const rawURL = ndUrl.value.trim();
    closeNewDownloadDialog();
    if (api() && rawURL) {
      await api().UseBrowser(rawURL);
    }
  });

  document.getElementById("btn-cfg-browse").addEventListener("click", async () => {
    if (!api()) return;
    const dir = await api().SelectSaveDir();
    if (dir) cfgSaveDir.value = dir;
  });
  document.getElementById("btn-close-settings").addEventListener("click", closeSettingsModal);
  document.getElementById("btn-cfg-cancel").addEventListener("click", closeSettingsModal);
  formSettings.addEventListener("submit", async (e) => {
    e.preventDefault();
    if (!api()) return;
    try {
      const current = state.config || {};
      const updated = {
        ...current,
        defaultSaveDir: cfgSaveDir.value.trim(),
        maxConcurrent: Number(cfgMaxConcurrent.value) || 3,
        connectionsPerFile: Number(cfgConnections.value) || 8,
        bridgePort: current.bridgePort || 19876,
        minimizeToTray: cfgMinimizeTray.checked,
        runOnStartup: cfgRunStartup.checked,
      };
      await api().SaveConfig(updated);
      state.config = updated;
      closeSettingsModal();
    } catch (err) {
      cfgError.textContent = String(err || "Failed to save settings.");
      cfgError.classList.remove("hidden");
    }
  });

  document.getElementById("btn-close-delete").addEventListener("click", closeDeleteModal);
  document.getElementById("btn-del-cancel").addEventListener("click", closeDeleteModal);
  document.getElementById("btn-del-confirm").addEventListener("click", async () => {
    if (!api() || !state.deleteId) return;
    const id = state.deleteId;
    const deleteFile = delFileDisk.checked;
    closeDeleteModal();
    try {
      await api().Delete(id, deleteFile);
      state.downloads = state.downloads.filter((d) => d.id !== id);
      renderDownloads();
    } catch (err) {
      console.error("Delete failed:", err);
    }
  });

  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      closeNewDownloadDialog();
      closeSettingsModal();
      closeDeleteModal();
    }
  });

  function initEvents() {
    if (!rt()) return;
    rt().EventsOn("download:progress", (payload) => upsertItem(payload));
    rt().EventsOn("download:updated", (payload) => upsertItem(payload));
    rt().EventsOn("bridge:new-download", (payload) => {
      openNewDownloadDialog(payload || {});
    });
    rt().EventsOn("ui:exit-compact", () => {
      state.newDialog.compact = false;
      setCompactDialogClasses(false);
    });
  }

  window.addEventListener("DOMContentLoaded", async () => {
    initEvents();
    await loadConfig();
    await refreshDownloads();
  });
})();
