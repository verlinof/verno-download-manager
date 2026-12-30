(function () {
  const PANEL_ID = "verno-yt-floating-panel";
  let dismissedUrl = "";

  function isWatchPage() {
    const p = window.location.pathname;
    return p.startsWith("/watch") || p.startsWith("/shorts/");
  }

  function isShorts() {
    return window.location.pathname.startsWith("/shorts/");
  }

  function findPlayerContainer() {
    if (isShorts()) {
      return (
        document.querySelector("ytd-reel-video-renderer[is-active] #player-container") ||
        document.querySelector("ytd-reel-video-renderer[is-active] .html5-video-player") ||
        document.querySelector("#shorts-player")
      );
    }
    return (
      document.querySelector("#movie_player") ||
      document.querySelector("ytd-player .html5-video-player") ||
      document.querySelector("#player-container-inner")
    );
  }

  function createFloatingPanel() {
    const wrap = document.createElement("div");
    wrap.id = PANEL_ID;
    wrap.style.cssText = [
      "position: absolute",
      "top: 12px",
      "right: 12px",
      "z-index: 9999",
      "display: inline-flex",
      "align-items: stretch",
      "border-radius: 6px",
      "overflow: hidden",
      "background: rgba(11, 45, 62, 0.90)",
      "backdrop-filter: blur(8px)",
      "-webkit-backdrop-filter: blur(8px)",
      "border: 1px solid rgba(56, 189, 248, 0.45)",
      "box-shadow: 0 4px 16px rgba(0, 0, 0, 0.35)",
      'font-family: "Segoe UI", "Roboto", Arial, sans-serif',
      "font-size: 12px",
      "font-weight: 600",
      "color: #f0f9fc",
      "opacity: 0.72",
      "transition: opacity 150ms ease, transform 150ms ease",
      "user-select: none",
      "pointer-events: auto"
    ].join(";");

    const btn = document.createElement("button");
    btn.type = "button";
    btn.title = "Download this video with Verno Download Manager";
    btn.setAttribute("aria-label", "Download this video with Verno");
    btn.style.cssText = [
      "display: inline-flex",
      "align-items: center",
      "gap: 6px",
      "padding: 6px 10px",
      "border: none",
      "background: transparent",
      "color: inherit",
      "font: inherit",
      "cursor: pointer",
      "white-space: nowrap",
      "line-height: 1.2"
    ].join(";");

    btn.innerHTML =
      '<span style="display:inline-flex;align-items:center;justify-content:center;width:18px;height:18px;border-radius:4px;background:linear-gradient(135deg,#0284c7,#0d9488);color:#fff;flex-shrink:0;">' +
      '<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
      '<path d="M12 3v12"/>' +
      '<path d="m7 10 5 5 5-5"/>' +
      '<path d="M5 21h14"/>' +
      "</svg>" +
      "</span>" +
      '<span class="verno-label">Download this video</span>';

    const closeBtn = document.createElement("button");
    closeBtn.type = "button";
    closeBtn.title = "Hide for this video";
    closeBtn.setAttribute("aria-label", "Hide Verno download button");
    closeBtn.style.cssText = [
      "display: inline-flex",
      "align-items: center",
      "justify-content: center",
      "width: 22px",
      "border: none",
      "border-left: 1px solid rgba(255, 255, 255, 0.16)",
      "background: transparent",
      "color: rgba(240, 249, 252, 0.72)",
      "font-size: 13px",
      "line-height: 1",
      "cursor: pointer",
      "padding: 0"
    ].join(";");
    closeBtn.textContent = "×";

    wrap.addEventListener("mouseenter", () => {
      wrap.style.opacity = "1";
      wrap.style.transform = "translateY(-1px)";
    });
    wrap.addEventListener("mouseleave", () => {
      wrap.style.opacity = "0.72";
      wrap.style.transform = "none";
    });

    closeBtn.addEventListener("mouseenter", () => {
      closeBtn.style.background = "rgba(255, 255, 255, 0.14)";
      closeBtn.style.color = "#fff";
    });
    closeBtn.addEventListener("mouseleave", () => {
      closeBtn.style.background = "transparent";
      closeBtn.style.color = "rgba(240, 249, 252, 0.72)";
    });
    closeBtn.addEventListener("click", (e) => {
      e.preventDefault();
      e.stopPropagation();
      dismissedUrl = window.location.href;
      wrap.remove();
    });

    btn.addEventListener("click", (e) => {
      e.preventDefault();
      e.stopPropagation();

      const label = btn.querySelector(".verno-label");
      const originalText = label ? label.textContent : "Download this video";
      btn.disabled = true;
      wrap.style.opacity = "1";
      if (label) label.textContent = "Sending...";

      chrome.runtime.sendMessage(
        {
          type: "VERNO_DOWNLOAD_MEDIA",
          url: window.location.href
        },
        (resp) => {
          const ok = Boolean(resp && resp.ok && !chrome.runtime.lastError);
          if (label) {
            label.textContent = ok ? "Sent to Verno" : "Verno not running";
          }
          setTimeout(() => {
            btn.disabled = false;
            if (label) label.textContent = originalText;
            wrap.style.opacity = "0.72";
          }, 1800);
        }
      );
    });

    wrap.appendChild(btn);
    wrap.appendChild(closeBtn);
    return wrap;
  }

  function removeLegacyButton() {
    const legacy = document.getElementById("verno-yt-download-btn");
    if (legacy) legacy.remove();
  }

  function syncPanel() {
    removeLegacyButton();
    const existing = document.getElementById(PANEL_ID);

    if (
      !isWatchPage() ||
      document.fullscreenElement ||
      dismissedUrl === window.location.href
    ) {
      if (existing) existing.remove();
      return;
    }

    const player = findPlayerContainer();
    if (!player) return;

    const computedPos = window.getComputedStyle(player).position;
    if (computedPos === "static") {
      player.style.position = "relative";
    }

    if (existing) {
      if (existing.parentElement !== player) {
        player.appendChild(existing);
      }
      return;
    }

    player.appendChild(createFloatingPanel());
  }

  syncPanel();
  window.addEventListener("yt-navigate-finish", () => {
    dismissedUrl = "";
    setTimeout(syncPanel, 250);
  });
  document.addEventListener("fullscreenchange", syncPanel);

  const observer = new MutationObserver(() => {
    if (isWatchPage() && !document.fullscreenElement && dismissedUrl !== window.location.href) {
      const existing = document.getElementById(PANEL_ID);
      if (!existing || (isShorts() && existing.parentElement !== findPlayerContainer())) {
        syncPanel();
      }
    }
  });
  observer.observe(document.documentElement, { childList: true, subtree: true });
})();
