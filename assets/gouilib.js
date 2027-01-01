/* GoUILib Minimal Progressive-Enhancement Runtime (Zero Dependencies) */
(function () {
  "use strict";

  const root = document.documentElement;
  const DARK_THEMES = new Set(["dark", "high-contrast", "nord", "dracula", "forest", "dusk", "terminal"]);

  function setCookie(name, value) {
    document.cookie = name + "=" + encodeURIComponent(value) + ";path=/;max-age=31536000;SameSite=Lax";
  }

  function spawnRipple(el, event) {
    if (!el || el.disabled || el.getAttribute("aria-disabled") === "true") return;
    if (window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const rect = el.getBoundingClientRect();
    const size = Math.max(rect.width, rect.height) * 2.1;
    const x = event.clientX ? event.clientX - rect.left - size / 2 : rect.width / 2 - size / 2;
    const y = event.clientY ? event.clientY - rect.top - size / 2 : rect.height / 2 - size / 2;
    const dot = document.createElement("span");
    dot.className = "ui-ripple";
    dot.style.width = size + "px";
    dot.style.height = size + "px";
    dot.style.left = x + "px";
    dot.style.top = y + "px";
    el.appendChild(dot);
    dot.addEventListener("animationend", function () { dot.remove(); }, { once: true });
    setTimeout(function () { if (dot.parentNode) dot.remove(); }, 700);
  }

  function pulseConfirm(el) {
    if (!el) return;
    el.classList.remove("ui-confirm-pulse");
    void el.offsetWidth;
    el.classList.add("ui-confirm-pulse");
    el.addEventListener("animationend", function () {
      el.classList.remove("ui-confirm-pulse");
    }, { once: true });
  }

  function blurSwap(el) {
    if (!el) return;
    el.classList.remove("ui-icon-swap");
    void el.offsetWidth;
    el.classList.add("ui-icon-swap");
    el.addEventListener("animationend", function () {
      el.classList.remove("ui-icon-swap");
    }, { once: true });
  }

  function bounceEdge(el, dir) {
    if (!el || (window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches)) return;
    const cls = "ui-edge-bounce-" + dir;
    if (el.classList.contains(cls)) return;
    el.classList.add(cls);
    setTimeout(function () { el.classList.remove(cls); }, 360);
  }

  function stageFocusInside(container) {
    if (!container) return;
    // Auto-focus first editable input/search box on fine-pointer desktops (stages focus without forcing mobile keyboard)
    if (window.matchMedia && !window.matchMedia("(pointer: fine)").matches) return;
    const target = container.querySelector('input[type="search"], input:not([type="hidden"]):not([disabled]), textarea:not([disabled]), select:not([disabled])');
    if (target) {
      setTimeout(function () { try { target.focus({ preventScroll: true }); } catch (_) { target.focus(); } }, 40);
    }
  }

  function pulseSelect(el) {
    if (!el) return;
    el.classList.remove("ui-just-selected");
    void el.offsetWidth;
    el.classList.add("ui-just-selected");
    el.addEventListener("animationend", function () {
      el.classList.remove("ui-just-selected");
    }, { once: true });
  }

  let lastFocusedBeforeModal = null;
  const FOCUSABLE_SEL = 'a[href], button:not([disabled]), input:not([type="hidden"]):not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

  function announce(msg) {
    if (!msg) return;
    let region = document.getElementById("ui-sr-announcer");
    if (!region) {
      region = document.createElement("div");
      region.id = "ui-sr-announcer";
      region.className = "ui-sr-only";
      region.setAttribute("aria-live", "polite");
      region.setAttribute("aria-atomic", "true");
      document.body.appendChild(region);
    }
    region.textContent = "";
    setTimeout(function () { region.textContent = msg; }, 20);
  }

  function updateThemeColorMeta() {
    const meta = document.querySelector('meta[name="theme-color"]');
    if (!meta) return;
    const bg = getComputedStyle(root).getPropertyValue("--ui-bg-surface").trim();
    if (bg) meta.setAttribute("content", bg);
  }

  function applyDensity(mode) {
    if (mode !== "compact" && mode !== "comfortable" && mode !== "spacious") return;
    if (mode === "comfortable") {
      root.removeAttribute("data-density");
    } else {
      root.setAttribute("data-density", mode);
    }
    try { localStorage.setItem("gouilib_density", mode); } catch (_) {}
    setCookie("gouilib_density", mode);
    document.querySelectorAll("[data-ui-set-density]").forEach(function (btn) {
      const on = btn.getAttribute("data-ui-set-density") === mode;
      btn.classList.toggle("is-active", on);
      if (btn.hasAttribute("aria-checked")) btn.setAttribute("aria-checked", String(on));
    });
    announce("Density: " + mode);
  }

  function resolveAutoTheme() {
    return (window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches) ? "dark" : "light";
  }

  function applyTheme(id, fromAuto) {
    if (!id) return;
    let effective = id;
    if (id === "auto") {
      root.setAttribute("data-theme-mode", "auto");
      effective = resolveAutoTheme();
      try { localStorage.setItem("gouilib_theme", "auto"); } catch (_) {}
      setCookie("gouilib_theme", "auto");
    } else if (!fromAuto) {
      root.removeAttribute("data-theme-mode");
      try { localStorage.setItem("gouilib_theme", id); } catch (_) {}
      setCookie("gouilib_theme", id);
    }

    // Dynamically update data-theme-polarity from card/option metadata or fallback set
    let pol = DARK_THEMES.has(effective) ? "dark" : "light";
    const metaCard = document.querySelector('[data-ui-set-theme="' + effective + '"][data-theme-polarity]');
    if (metaCard) {
      pol = metaCard.getAttribute("data-theme-polarity");
    } else {
      const metaOpt = document.querySelector('[data-ui-theme-select] option[value="' + effective + '"][data-theme-polarity]');
      if (metaOpt) pol = metaOpt.getAttribute("data-theme-polarity");
    }
    // Apply theme tokens synchronously for crisp, instant 1-frame repaint (no text/bg mismatch)
    root.setAttribute("data-theme", effective);
    root.setAttribute("data-theme-polarity", pol);
    updateThemeColorMeta();

    const activeAttr = root.getAttribute("data-theme-mode") === "auto" ? "auto" : effective;
    document.querySelectorAll("[data-ui-theme-select]").forEach(function (sel) {
      sel.value = effective;
    });
    document.querySelectorAll("[data-ui-set-theme]").forEach(function (btn) {
      const match = btn.getAttribute("data-ui-set-theme") === activeAttr;
      btn.classList.toggle("is-active", match);
      if (btn.hasAttribute("aria-pressed")) btn.setAttribute("aria-pressed", String(match));
      if (btn.hasAttribute("aria-checked")) btn.setAttribute("aria-checked", String(match));
      if (match) pulseSelect(btn);
    });
    if (window.goui && typeof window.goui.onThemeChange === "function") {
      window.goui.onThemeChange(activeAttr);
    }
  }

  function filterThemes() {
    const qEl = document.querySelector("[data-ui-theme-filter]");
    const q = qEl ? qEl.value.trim().toLowerCase() : "";
    const activePill = document.querySelector(".ui-theme-filters .ui-genre-pill.is-active");
    const wantGenre = activePill ? activePill.getAttribute("data-ui-genre-filter") : "all";
    document.querySelectorAll(".ui-theme-grid .ui-theme-card").forEach(function (card) {
      const g = card.getAttribute("data-theme-genre") || "";
      const hay = (card.getAttribute("data-theme-search") || "").toLowerCase();
      const showGenre = wantGenre === "all" || g === wantGenre;
      const showQuery = !q || hay.includes(q);
      card.hidden = !(showGenre && showQuery);
    });
  }

  function filterIcons() {
    const qEl = document.querySelector("[data-ui-icon-filter]");
    const q = qEl ? qEl.value.trim().toLowerCase() : "";
    const activeCat = document.querySelector(".ui-icon-cats .ui-genre-pill.is-active");
    const wantCat = activeCat ? activeCat.getAttribute("data-ui-icon-cat") : "all";
    let visible = 0;
    document.querySelectorAll("#ui-icon-grid .ui-icon-tile").forEach(function (tile) {
      const hay = (tile.getAttribute("data-icon-search") || "").toLowerCase();
      const cat = tile.getAttribute("data-icon-cat") || "";
      const show = (!q || hay.includes(q)) && (wantCat === "all" || cat === wantCat);
      tile.hidden = !show;
      if (show) visible++;
    });
    const countEl = document.getElementById("ui-icon-count");
    if (countEl) {
      const unit = countEl.getAttribute("data-icon-unit") || "icons";
      countEl.textContent = visible + " " + unit;
    }
  }

  function showToast(message, tone, actionLabel, actionURL) {
    let region = document.getElementById("ui-toast-region");
    if (!region) {
      region = document.createElement("div");
      region.id = "ui-toast-region";
      region.className = "ui-toast-region";
      region.setAttribute("aria-live", "polite");
      document.body.appendChild(region);
    }
    const toast = document.createElement("div");
    toast.className = "ui-toast ui-tone-" + (tone || "info");
    toast.setAttribute("role", "status");
    const msgSpan = document.createElement("span");
    msgSpan.textContent = message;
    toast.appendChild(msgSpan);
    if (actionLabel && actionURL) {
      const act = document.createElement("a");
      act.className = "ui-toast-action";
      act.href = actionURL;
      act.textContent = actionLabel;
      toast.appendChild(act);
    }
    region.appendChild(toast);
    setTimeout(function () {
      toast.style.opacity = "0";
      toast.style.transition = "opacity 0.25s ease";
      setTimeout(function () { toast.remove(); }, 260);
    }, actionLabel ? 5200 : 3200);
  }

  function setLang(code) {
    setCookie("gouilib_lang", code);
    const url = new URL(window.location.href);
    url.searchParams.set("lang", code);
    window.location.href = url.toString();
  }

  function toggleDigits() {
    const url = new URL(window.location.href);
    const cur = document.cookie.match(/(?:^|;\s*)gouilib_digits=([^;]*)/);
    const isOn = cur ? cur[1] === "1" : url.searchParams.get("digits") === "1";
    const next = isOn ? "0" : "1";
    setCookie("gouilib_digits", next);
    url.searchParams.set("digits", next);
    window.location.href = url.toString();
  }

  function syncModalLock() {
    let anyOpen = false;
    document.querySelectorAll("[data-ui-modal]").forEach(function (m) {
      if (!m.hidden) anyOpen = true;
    });
    document.documentElement.style.overflow = anyOpen ? "hidden" : "";
  }

  function closeAllMenus() {
    document.querySelectorAll(".ui-menu-panel").forEach(function (m) {
      m.hidden = true;
    });
    document.querySelectorAll("[data-ui-dropdown-btn]").forEach(function (b) {
      b.setAttribute("aria-expanded", "false");
    });
  }

  function copyText(text, btn) {
    const done = function () {
      const lbl = btn.getAttribute("data-ui-copied-label") || "Copied!";
      showToast(lbl + " (" + text.slice(0, 32) + (text.length > 32 ? "..." : "") + ")", "success");
      const span = btn.querySelector(".ui-btn-label");
      if (span) {
        const prev = span.textContent;
        span.textContent = lbl;
        setTimeout(function () { span.textContent = prev; }, 1600);
      }
    };
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(done).catch(function () { fallbackCopy(text, done); });
    } else {
      fallbackCopy(text, done);
    }
  }

  function fallbackCopy(text, done) {
    const ta = document.createElement("textarea");
    ta.value = text;
    ta.style.position = "fixed";
    ta.style.opacity = "0";
    document.body.appendChild(ta);
    ta.select();
    try { document.execCommand("copy"); } catch (_) {}
    ta.remove();
    done();
  }

  // Restore saved theme & density on load, and track OS color-scheme when in "auto" mode
  try {
    const saved = localStorage.getItem("gouilib_theme");
    if (root.getAttribute("data-theme-mode") === "auto") {
      applyTheme("auto", true);
    } else if (saved && !document.cookie.includes("gouilib_theme=")) {
      applyTheme(saved);
    }
    const savedDensity = localStorage.getItem("gouilib_density");
    if (savedDensity && !document.cookie.includes("gouilib_density=")) {
      applyDensity(savedDensity);
    } else if (root.getAttribute("data-density")) {
      const d = root.getAttribute("data-density");
      document.querySelectorAll("[data-ui-set-density]").forEach(function (btn) {
        const on = btn.getAttribute("data-ui-set-density") === d;
        btn.classList.toggle("is-active", on);
        if (btn.hasAttribute("aria-checked")) btn.setAttribute("aria-checked", String(on));
      });
    }
  } catch (_) {}

  if (window.matchMedia) {
    const mqDark = window.matchMedia("(prefers-color-scheme: dark)");
    const onSystemScheme = function () {
      if (root.getAttribute("data-theme-mode") === "auto") {
        applyTheme("auto", true);
      }
    };
    if (mqDark.addEventListener) mqDark.addEventListener("change", onSystemScheme);
  }

  function filterCommandPalette(id, query) {
    const palette = document.getElementById(id);
    if (!palette) return;
    const q = (query || "").trim().toLowerCase();
    let visibleCount = 0;
    let firstVisible = null;
    palette.querySelectorAll("[data-ui-cmd-item]").forEach(function (item) {
      const hay = (item.getAttribute("data-cmd-search") || "").toLowerCase();
      const show = !q || hay.includes(q);
      item.hidden = !show;
      item.classList.remove("is-selected");
      item.setAttribute("aria-selected", "false");
      if (show) {
        visibleCount++;
        if (!firstVisible) firstVisible = item;
      }
    });
    palette.querySelectorAll("[data-ui-cmd-group]").forEach(function (grp) {
      const any = grp.querySelector("[data-ui-cmd-item]:not([hidden])");
      grp.hidden = !any;
    });
    const emptyEl = palette.querySelector("[data-ui-cmd-empty]");
    if (emptyEl) emptyEl.hidden = visibleCount > 0;
    if (firstVisible) {
      firstVisible.classList.add("is-selected");
      firstVisible.setAttribute("aria-selected", "true");
    }
  }

  function moveCmdSelection(palette, delta) {
    const items = Array.from(palette.querySelectorAll("[data-ui-cmd-item]:not([hidden])"));
    if (!items.length) return;
    const curIdx = items.findIndex(function (el) { return el.classList.contains("is-selected"); });
    const nextIdx = (curIdx + delta + items.length) % items.length;
    items.forEach(function (el, i) {
      const on = i === nextIdx;
      el.classList.toggle("is-selected", on);
      el.setAttribute("aria-selected", String(on));
    });
    items[nextIdx].scrollIntoView({ block: "nearest" });
  }

  function openModalEl(modal, opener) {
    if (!modal) return;
    if (document.activeElement && document.activeElement !== document.body) {
      lastFocusedBeforeModal = opener || document.activeElement;
    } else if (opener) {
      lastFocusedBeforeModal = opener;
    }
    closeAllMenus();
    modal.hidden = false;
    if (opener && opener.hasAttribute("aria-expanded")) {
      opener.setAttribute("aria-expanded", "true");
    }
    syncModalLock();
    if (modal.hasAttribute("data-ui-cmd-palette")) {
      const inp = modal.querySelector("[data-ui-cmd-filter]");
      if (inp) {
        inp.value = "";
        filterCommandPalette(modal.id, "");
        setTimeout(function () { try { inp.focus({ preventScroll: true }); } catch (_) { inp.focus(); } }, 25);
      }
    } else {
      stageFocusInside(modal);
    }
    window.dispatchEvent(new CustomEvent("ui:modal-opened", { detail: { id: modal.id, el: modal } }));
  }

  function closeModalEl(modal) {
    if (!modal) return;
    modal.hidden = true;
    document.querySelectorAll('[data-ui-modal-open="' + modal.id + '"]').forEach(function (t) {
      if (t.hasAttribute("aria-expanded")) t.setAttribute("aria-expanded", "false");
    });
    syncModalLock();
    if (lastFocusedBeforeModal && document.body.contains(lastFocusedBeforeModal)) {
      const restore = lastFocusedBeforeModal;
      lastFocusedBeforeModal = null;
      setTimeout(function () { try { restore.focus({ preventScroll: true }); } catch (_) { restore.focus(); } }, 10);
    }
  }

  document.addEventListener("change", function (e) {
    const t = e.target;
    if (t.matches("[data-ui-theme-select]")) {
      applyTheme(t.value);
    } else if (t.matches("[data-ui-lang-select]")) {
      setLang(t.value);
    } else if (t.matches(".ui-color-native")) {
      const hex = t.closest(".ui-color-picker")?.querySelector(".ui-color-hex");
      if (hex) hex.textContent = t.value;
    }
  });

  document.addEventListener("input", function (e) {
    const t = e.target;
    if (t.matches("[data-ui-output]")) {
      const out = document.getElementById(t.getAttribute("data-ui-output"));
      if (out) out.textContent = t.value;
    } else if (t.matches("[data-ui-theme-filter]")) {
      filterThemes();
    } else if (t.matches("[data-ui-theme-menu-filter]")) {
      const menuId = t.getAttribute("data-ui-theme-menu-filter");
      const q = t.value.trim().toLowerCase();
      const menu = document.getElementById(menuId);
      if (menu) {
        menu.querySelectorAll(".ui-tmenu-row").forEach(function (row) {
          const hay = (row.getAttribute("data-tmenu-search") || "").toLowerCase();
          row.hidden = q !== "" && !hay.includes(q);
        });
      }
    } else if (t.matches("[data-ui-icon-filter]")) {
      filterIcons();
    } else if (t.matches("[data-ui-cmd-filter]")) {
      filterCommandPalette(t.getAttribute("data-ui-cmd-filter"), t.value);
    } else if (t.matches("[data-ui-otp]")) {
      if (t.value.length === 1) {
        const next = t.nextElementSibling;
        if (next && next.matches("[data-ui-otp]")) next.focus();
      }
    }
  });

  document.addEventListener("click", function (e) {
    // Emit tactile click ripple on interactive controls
    const rippleTarget = e.target.closest(
      ".ui-btn, .ui-fab, .ui-chip, .ui-segment-item, .ui-theme-card, .ui-icon-tile, .ui-tab, .ui-page-btn, .ui-page-num, .ui-menu-item, .ui-cmd-trigger, .ui-stepper-btn"
    );
    if (rippleTarget) {
      spawnRipple(rippleTarget, e);
    }

    const genreBtn = e.target.closest("[data-ui-genre-filter]");
    if (genreBtn) {
      const bar = genreBtn.closest(".ui-theme-filters");
      if (bar) {
        bar.querySelectorAll("[data-ui-genre-filter]").forEach(function (b) {
          const on = b === genreBtn;
          b.classList.toggle("is-active", on);
          b.setAttribute("aria-pressed", String(on));
        });
      }
      filterThemes();
      pulseSelect(genreBtn);
      return;
    }

    const iconCatBtn = e.target.closest("[data-ui-icon-cat]");
    if (iconCatBtn) {
      const bar = iconCatBtn.closest(".ui-icon-cats");
      if (bar) {
        bar.querySelectorAll("[data-ui-icon-cat]").forEach(function (b) {
          const on = b === iconCatBtn;
          b.classList.toggle("is-active", on);
          b.setAttribute("aria-pressed", String(on));
        });
      }
      filterIcons();
      pulseSelect(iconCatBtn);
      return;
    }

    const densityBtn = e.target.closest("[data-ui-set-density]");
    if (densityBtn) {
      applyDensity(densityBtn.getAttribute("data-ui-set-density"));
      pulseSelect(densityBtn);
      return;
    }
    const readAllBtn = e.target.closest("[data-ui-notif-read-all]");
    if (readAllBtn) {
      const nid = readAllBtn.getAttribute("data-ui-notif-read-all");
      const panel = document.getElementById(nid);
      if (panel) {
        panel.querySelectorAll(".ui-notif-item.is-unread").forEach(function (it) { it.classList.remove("is-unread"); });
        panel.querySelectorAll(".ui-notif-dot").forEach(function (d) { d.remove(); });
      }
      document.querySelectorAll('[data-ui-notif-count="' + nid + '"]').forEach(function (b) { b.remove(); });
      document.querySelectorAll('[data-ui-dropdown-btn="' + nid + '"][data-notif-base-label]').forEach(function (trig) {
        trig.setAttribute("aria-label", trig.getAttribute("data-notif-base-label"));
      });
      readAllBtn.remove();
      announce("All notifications marked as read");
      showToast("All notifications marked as read", "success");
      return;
    }
    const setThemeBtn = e.target.closest("[data-ui-set-theme]");
    if (setThemeBtn) {
      applyTheme(setThemeBtn.getAttribute("data-ui-set-theme"));
      if (setThemeBtn.closest(".ui-menu-panel")) {
        closeAllMenus();
      }
      return;
    }
    if (e.target.closest("[data-ui-theme-toggle]")) {
      const pol = root.getAttribute("data-theme-polarity");
      const cur = root.getAttribute("data-theme") || "light";
      const isDark = pol ? pol === "dark" : DARK_THEMES.has(cur);
      applyTheme(isDark ? "light" : "dark");
      return;
    }
    const langBtn = e.target.closest("[data-ui-set-lang]");
    if (langBtn) {
      setLang(langBtn.getAttribute("data-ui-set-lang"));
      return;
    }
    if (e.target.closest("[data-ui-digits-toggle]")) {
      toggleDigits();
      return;
    }
    const copyBtn = e.target.closest("[data-ui-copy]");
    if (copyBtn) {
      pulseSelect(copyBtn);
      copyText(copyBtn.getAttribute("data-ui-copy"), copyBtn);
      return;
    }
    const toggleBtn = e.target.closest("[data-ui-toggle]");
    if (toggleBtn) {
      const next = toggleBtn.getAttribute("aria-pressed") !== "true";
      toggleBtn.setAttribute("aria-pressed", String(next));
      toggleBtn.classList.toggle("is-active", next);
      pulseSelect(toggleBtn);
      return;
    }
    const segBtn = e.target.closest(".ui-segmented .ui-segment-item");
    if (segBtn && !segBtn.hasAttribute("data-ui-set-lang")) {
      const grp = segBtn.closest(".ui-segmented");
      grp.querySelectorAll(".ui-segment-item").forEach(function (b) {
        b.classList.remove("is-active");
        if (b.hasAttribute("aria-checked")) b.setAttribute("aria-checked", "false");
      });
      segBtn.classList.add("is-active");
      if (segBtn.hasAttribute("aria-checked")) segBtn.setAttribute("aria-checked", "true");
      pulseSelect(segBtn);
      return;
    }
    const tabBtn = e.target.closest("[data-ui-tab]");
    if (tabBtn) {
      const grp = tabBtn.getAttribute("data-ui-tab");
      const targetId = tabBtn.getAttribute("data-ui-target");
      document.querySelectorAll('[data-ui-tab="' + grp + '"]').forEach(function (b) {
        const active = b === tabBtn;
        b.classList.toggle("is-active", active);
        b.setAttribute("aria-selected", String(active));
        if (active) pulseSelect(b);
      });
      document.querySelectorAll('[data-tab-group="' + grp + '"]').forEach(function (p) {
        p.hidden = p.id !== targetId;
      });
      return;
    }
    const ddBtn = e.target.closest("[data-ui-dropdown-btn]");
    if (ddBtn) {
      const id = ddBtn.getAttribute("data-ui-dropdown-btn");
      const menu = document.getElementById(id);
      const willOpen = menu && menu.hidden;
      closeAllMenus();
      if (menu && willOpen) {
        menu.hidden = false;
        ddBtn.setAttribute("aria-expanded", "true");
        stageFocusInside(menu);
      }
      return;
    }
    if (!e.target.closest(".ui-menu-panel")) {
      closeAllMenus();
    }
    const openModalBtn = e.target.closest("[data-ui-modal-open]");
    if (openModalBtn) {
      const id = openModalBtn.getAttribute("data-ui-modal-open");
      const modal = document.getElementById(id);
      if (modal) {
        openModalEl(modal, openModalBtn);
      }
      return;
    }
    const closeModalTarget = e.target.closest("[data-ui-modal-close]");
    if (closeModalTarget) {
      if (closeModalTarget.hasAttribute("data-ui-modal") && e.target !== closeModalTarget) {
        return;
      }
      const cid = closeModalTarget.getAttribute("data-ui-modal-close");
      const modal = document.getElementById(cid);
      if (modal) {
        closeModalEl(modal);
      }
      return;
    }
    const toastBtn = e.target.closest("[data-ui-toast]");
    if (toastBtn) {
      showToast(
        toastBtn.getAttribute("data-ui-toast"),
        toastBtn.getAttribute("data-toast-tone"),
        toastBtn.getAttribute("data-toast-action-label"),
        toastBtn.getAttribute("data-toast-action-url")
      );
      return;
    }
    const dismissBtn = e.target.closest("[data-ui-dismiss='parent']");
    if (dismissBtn) {
      const box = dismissBtn.closest(".ui-alert, .ui-tag");
      if (box) {
        box.classList.add("ui-dismissing");
        setTimeout(function () { box.remove(); }, 210);
      }
      return;
    }
    const pwBtn = e.target.closest("[data-ui-toggle-pw]");
    if (pwBtn) {
      const inp = document.getElementById(pwBtn.getAttribute("data-ui-toggle-pw"));
      if (!inp) return;
      const show = inp.type === "password";
      inp.type = show ? "text" : "password";
      pwBtn.setAttribute("aria-pressed", String(show));
      pwBtn.setAttribute("aria-label", show ? pwBtn.getAttribute("data-label-hide") : pwBtn.getAttribute("data-label-show"));
      const sIcon = pwBtn.querySelector(".pw-show");
      const hIcon = pwBtn.querySelector(".pw-hide");
      if (sIcon) { sIcon.hidden = show; if (!show) blurSwap(sIcon); }
      if (hIcon) { hIcon.hidden = !show; if (show) blurSwap(hIcon); }
      return;
    }
    const clearBtn = e.target.closest("[data-ui-clear]");
    if (clearBtn) {
      const inp = document.getElementById(clearBtn.getAttribute("data-ui-clear"));
      if (inp) { inp.value = ""; inp.focus(); inp.dispatchEvent(new Event("input", { bubbles: true })); }
      return;
    }
    const stepBtn = e.target.closest(".ui-stepper-btn");
    if (stepBtn) {
      const inp = stepBtn.closest(".ui-number-input")?.querySelector("input");
      if (inp) {
        const delta = parseFloat(stepBtn.getAttribute("data-step") || "1") * parseFloat(inp.step || "1");
        const next = (parseFloat(inp.value || "0") || 0) + delta;
        const min = inp.min !== "" ? parseFloat(inp.min) : -Infinity;
        const max = inp.max !== "" ? parseFloat(inp.max) : Infinity;
        inp.value = String(Math.max(min, Math.min(max, next)));
      }
      return;
    }
    const rateBtn = e.target.closest("[data-ui-rate]");
    if (rateBtn) {
      const val = parseInt(rateBtn.getAttribute("data-value") || "0", 10);
      const grp = rateBtn.closest("[data-rating-group]");
      if (grp) {
        grp.querySelectorAll("[data-ui-rate]").forEach(function (s) {
          const n = parseInt(s.getAttribute("data-value") || "0", 10);
          s.classList.toggle("is-filled", n <= val);
          s.setAttribute("aria-pressed", String(n <= val));
          if (n <= val) {
            setTimeout(function () { pulseSelect(s); }, (n - 1) * 40);
          }
        });
      }
      return;
    }
    const navToggle = e.target.closest("[data-ui-nav-toggle]");
    if (navToggle) {
      const id = navToggle.getAttribute("data-ui-nav-toggle");
      const drawer = document.getElementById(id);
      if (drawer) {
        const willOpen = drawer.hidden;
        closeAllMenus();
        drawer.hidden = !willOpen;
        navToggle.setAttribute("aria-expanded", String(willOpen));
        navToggle.setAttribute("aria-label", willOpen ? navToggle.getAttribute("data-label-close") : navToggle.getAttribute("data-label-open"));
        const oIcon = navToggle.querySelector(".ui-nav-icon-open");
        const cIcon = navToggle.querySelector(".ui-nav-icon-close");
        if (oIcon) oIcon.hidden = willOpen;
        if (cIcon) cIcon.hidden = !willOpen;
      }
      return;
    }
    if (e.target.closest("[data-ui-nav-close]")) {
      const drawer = document.getElementById("ui-navbar-drawer");
      const btn = document.querySelector("[data-ui-nav-toggle='ui-navbar-drawer']");
      if (drawer) drawer.hidden = true;
      if (btn) {
        btn.setAttribute("aria-expanded", "false");
        btn.setAttribute("aria-label", btn.getAttribute("data-label-open") || "Open menu");
        const oIcon = btn.querySelector(".ui-nav-icon-open");
        const cIcon = btn.querySelector(".ui-nav-icon-close");
        if (oIcon) oIcon.hidden = false;
        if (cIcon) cIcon.hidden = true;
      }
    }

    // Pulse-to-confirm interactive buttons (Doherty < 400ms instant confirmation)
    const confirmBtn = e.target.closest("[data-ui-confirm]");
    if (confirmBtn) {
      pulseConfirm(confirmBtn);
      confirmBtn.classList.add("is-confirmed");
      const msg = confirmBtn.getAttribute("data-ui-confirm");
      if (msg && msg !== "true") showToast(msg, "success");
      const span = confirmBtn.querySelector(".ui-btn-label");
      const doneLbl = confirmBtn.getAttribute("data-ui-confirm-label");
      if (span && doneLbl) {
        const prev = span.textContent;
        span.textContent = doneLbl;
        setTimeout(function () {
          span.textContent = prev;
          confirmBtn.classList.remove("is-confirmed");
        }, 1200);
      } else {
        setTimeout(function () { confirmBtn.classList.remove("is-confirmed"); }, 900);
      }
    }

    // Hick's Law progressive disclosure expander (grow the same element)
    const expBtn = e.target.closest("[data-ui-expand-target]");
    if (expBtn) {
      const target = document.getElementById(expBtn.getAttribute("data-ui-expand-target"));
      if (target) {
        const willOpen = target.hidden;
        target.hidden = !willOpen;
        expBtn.setAttribute("aria-expanded", String(willOpen));
        const span = expBtn.querySelector(".ui-btn-label");
        if (span) {
          span.textContent = willOpen
            ? (expBtn.getAttribute("data-label-less") || "Show less")
            : (expBtn.getAttribute("data-label-more") || "Show more");
        }
        pulseSelect(expBtn);
      }
      return;
    }

    const actionBtn = e.target.closest("[data-ui-on-click]");
    if (actionBtn && window.goui && typeof window.goui.send === "function") {
      window.goui.send(actionBtn.getAttribute("data-ui-on-click"), actionBtn.getAttribute("data-ui-click-payload") || "");
    }
  });

  // ==========================================================================
  // Virtual Keyboard-Friendly Touchscreen Engine (visualViewport + auto-scroll)
  // Keeps the focused textbox, label, and error hint 100% visible above the
  // on-screen keyboard on phones, tablets, and touch laptops.
  // ==========================================================================
  const EDITABLE_SEL = 'input:not([type="hidden"]):not([type="checkbox"]):not([type="radio"]):not([type="range"]):not([type="color"]):not([type="file"]):not([type="button"]):not([type="submit"]):not([type="reset"]), textarea, select, [contenteditable="true"]';
  let activeField = null;
  let kbTimer = null;

  function findScrollParent(el) {
    let cur = el && el.parentElement;
    while (cur && cur !== document.body && cur !== document.documentElement) {
      const cs = getComputedStyle(cur);
      const oy = cs.overflowY;
      if ((oy === "auto" || oy === "scroll") && cur.scrollHeight > cur.clientHeight + 2) {
        return cur;
      }
      cur = cur.parentElement;
    }
    return null;
  }

  function ensureFieldVisible(el) {
    if (!el || el.getAttribute("data-ui-scroll-on-focus") === "false") return;
    // Measure enclosing field/wrap so label + input + error hint stay visible together
    const target = el.closest(".ui-field") || el.closest(".ui-input-wrap") || el;
    const vv = window.visualViewport;
    const visTop = vv ? vv.offsetTop : 0;
    const visHeight = vv ? vv.height : window.innerHeight;
    const nav = document.querySelector(".ui-navbar");
    const navH = nav ? nav.getBoundingClientRect().height : 0;
    const topBound = visTop + navH + 14;
    const bottomBound = visTop + visHeight - 48;

    const r = el.getBoundingClientRect();
    const tr = target.getBoundingClientRect();
    const fullyVisible = tr.top >= topBound && r.bottom <= bottomBound;
    if (fullyVisible) return;

    const scroller = findScrollParent(el);
    if (scroller) {
      const sr = scroller.getBoundingClientRect();
      const sBottom = Math.min(sr.bottom, bottomBound);
      const sTop = Math.max(sr.top, topBound);
      if (r.bottom > sBottom) {
        scroller.scrollBy({ top: (r.bottom - sBottom) + 32, behavior: "smooth" });
      } else if (tr.top < sTop) {
        scroller.scrollBy({ top: (tr.top - sTop) - 16, behavior: "smooth" });
      }
      return;
    }
    if (r.bottom > bottomBound) {
      const desired = window.scrollY + (r.bottom - bottomBound) + 40;
      window.scrollTo({ top: Math.max(0, desired), behavior: "smooth" });
    } else if (tr.top < topBound) {
      const desired = window.scrollY - (topBound - tr.top) - 16;
      window.scrollTo({ top: Math.max(0, desired), behavior: "smooth" });
    }
  }

  let lastVVHeight = window.visualViewport ? window.visualViewport.height : window.innerHeight;
  let userManuallyScrolled = false;
  let kbTimer2 = null;

  document.addEventListener("touchmove", function () { userManuallyScrolled = true; }, { passive: true });
  document.addEventListener("wheel", function () { userManuallyScrolled = true; }, { passive: true });

  function updateVisualViewport(fromResize) {
    const vv = window.visualViewport;
    if (!vv) return;
    const rawDiff = window.innerHeight - vv.height - vv.offsetTop;
    // Ignore small deltas (< 120px) caused by browser URL bar show/hide
    const kbOpen = rawDiff > 120;
    const kbOffset = kbOpen ? Math.round(rawDiff) : 0;
    const heightChanged = Math.abs(vv.height - lastVVHeight) > 16;
    lastVVHeight = vv.height;
    root.style.setProperty("--ui-kb-offset", kbOffset + "px");
    root.style.setProperty("--ui-vv-height", Math.round(vv.height) + "px");
    root.classList.toggle("ui-keyboard-open", kbOpen);
    // Keep focused field visible across ALL keyboard animation steps, but NEVER hijack manual user scrolling!
    if (fromResize && kbOpen && heightChanged && !userManuallyScrolled && activeField) {
      ensureFieldVisible(activeField);
    }
  }

  if (window.visualViewport) {
    window.visualViewport.addEventListener("resize", function () { updateVisualViewport(true); });
    window.visualViewport.addEventListener("scroll", function () { updateVisualViewport(false); });
  }

  document.addEventListener("focusin", function (e) {
    if (!e.target || !e.target.matches || !e.target.matches(EDITABLE_SEL)) return;
    activeField = e.target;
    userManuallyScrolled = false;
    clearTimeout(kbTimer);
    clearTimeout(kbTimer2);
    // Run immediately + after soft keyboard animates (both fast iOS & slower Android keyboards)
    requestAnimationFrame(function () { ensureFieldVisible(e.target); });
    kbTimer = setTimeout(function () {
      updateVisualViewport(false);
      if (!userManuallyScrolled && activeField === e.target) ensureFieldVisible(e.target);
    }, 180);
    kbTimer2 = setTimeout(function () {
      updateVisualViewport(false);
      if (!userManuallyScrolled && activeField === e.target) ensureFieldVisible(e.target);
    }, 380);
  });

  document.addEventListener("focusout", function () {
    clearTimeout(kbTimer);
    clearTimeout(kbTimer2);
    kbTimer = setTimeout(function () {
      if (!document.activeElement || !document.activeElement.matches || !document.activeElement.matches(EDITABLE_SEL)) {
        activeField = null;
        root.classList.remove("ui-keyboard-open");
        root.style.setProperty("--ui-kb-offset", "0px");
        root.style.setProperty("--ui-vv-height", "100dvh");
      }
    }, 150);
  });

  // Smooth Enter-to-next-field navigation, CommandPalette keys, focus trap, and roving arrow keys
  document.addEventListener("keydown", function (e) {
    // Active CommandPalette arrow-key navigation & Enter execution
    const openCmd = document.querySelector("[data-ui-cmd-palette]:not([hidden])");
    if (openCmd && (e.key === "ArrowDown" || e.key === "ArrowUp" || e.key === "Enter")) {
      if (e.key === "ArrowDown") {
        e.preventDefault();
        moveCmdSelection(openCmd, 1);
        return;
      }
      if (e.key === "ArrowUp") {
        e.preventDefault();
        moveCmdSelection(openCmd, -1);
        return;
      }
      if (e.key === "Enter" && (!e.target || e.target.matches("[data-ui-cmd-filter]"))) {
        const sel = openCmd.querySelector("[data-ui-cmd-item].is-selected:not([hidden])");
        if (sel) {
          e.preventDefault();
          sel.click();
          closeModalEl(openCmd);
        }
        return;
      }
    }

    // Modal / Drawer / CommandPalette focus trap (Tab / Shift+Tab)
    if (e.key === "Tab") {
      const openModals = Array.from(document.querySelectorAll("[data-ui-modal]:not([hidden])"));
      if (openModals.length > 0) {
        const topModal = openModals[openModals.length - 1];
        const focusables = Array.from(topModal.querySelectorAll(FOCUSABLE_SEL)).filter(function (el) {
          return !el.hidden && el.offsetParent !== null;
        });
        if (focusables.length > 0) {
          const first = focusables[0];
          const last = focusables[focusables.length - 1];
          if (e.shiftKey && (document.activeElement === first || !topModal.contains(document.activeElement))) {
            e.preventDefault();
            last.focus();
          } else if (!e.shiftKey && (document.activeElement === last || !topModal.contains(document.activeElement))) {
            e.preventDefault();
            first.focus();
          }
          return;
        }
      }
    }

    // Roving arrow-key navigation on tablists, segmented controls, and open menu panels
    if (e.key === "ArrowRight" || e.key === "ArrowLeft" || e.key === "ArrowDown" || e.key === "ArrowUp" || e.key === "Home" || e.key === "End") {
      const tabParent = e.target && e.target.closest ? e.target.closest('[role="tablist"], .ui-segmented, .ui-menu-panel:not([hidden])') : null;
      if (tabParent && !e.target.matches("input, textarea, select")) {
        const isMenu = tabParent.classList.contains("ui-menu-panel");
        const itemSel = isMenu ? '.ui-menu-item:not([hidden]), [role="menuitem"]:not([hidden])' : (tabParent.getAttribute("role") === "tablist" ? '[role="tab"]' : ".ui-segment-item");
        const items = Array.from(tabParent.querySelectorAll(itemSel)).filter(function (el) { return !el.disabled && el.offsetParent !== null; });
        const idx = items.indexOf(e.target);
        if (idx >= 0 && items.length > 1) {
          let next = -1;
          if (e.key === "Home") next = 0;
          else if (e.key === "End") next = items.length - 1;
          else if ((isMenu && e.key === "ArrowDown") || (!isMenu && (e.key === "ArrowRight" || e.key === "ArrowDown"))) next = (idx + 1) % items.length;
          else if ((isMenu && e.key === "ArrowUp") || (!isMenu && (e.key === "ArrowLeft" || e.key === "ArrowUp"))) next = (idx - 1 + items.length) % items.length;
          if (next >= 0) {
            e.preventDefault();
            items[next].focus();
            if (!isMenu) items[next].click();
            return;
          }
        }
      }
    }

    if (e.key === "Enter" && e.target && e.target.matches && e.target.matches("input, select")) {
      const hint = (e.target.getAttribute("enterkeyhint") || "").toLowerCase();
      if (hint === "next") {
        e.preventDefault();
        const scope = e.target.closest("form, .ui-modal, .ui-drawer") || document;
        const fields = Array.from(scope.querySelectorAll(EDITABLE_SEL)).filter(function (f) {
          return !f.disabled && f.offsetParent !== null;
        });
        const idx = fields.indexOf(e.target);
        if (idx >= 0 && idx + 1 < fields.length) {
          fields[idx + 1].focus();
        }
        return;
      } else if (hint === "done") {
        e.target.blur();
        return;
      }
    }
    if (e.key === "Escape") {
      closeAllMenus();
      const drawer = document.getElementById("ui-navbar-drawer");
      if (drawer) drawer.hidden = true;
      const openModals = Array.from(document.querySelectorAll("[data-ui-modal]:not([hidden])"));
      openModals.forEach(function (m) { closeModalEl(m); });
      syncModalLock();
    }
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
      const palette = document.querySelector("[data-ui-cmd-palette]");
      if (palette) {
        e.preventDefault();
        if (palette.hidden) openModalEl(palette, document.activeElement);
        else closeModalEl(palette);
        return;
      }
      const cmd = document.querySelector(".ui-cmd-trigger[data-ui-modal-open]");
      if (cmd) {
        e.preventDefault();
        const modal = document.getElementById(cmd.getAttribute("data-ui-modal-open"));
        if (modal) openModalEl(modal, cmd);
      }
    }
  });

  // Rubber-band edge bounce feedback on horizontal filter strips & scrollable drawers
  document.addEventListener("wheel", function (e) {
    const strip = e.target.closest(".ui-theme-filters, .ui-icon-cats, .ui-tablist");
    if (strip && strip.scrollWidth > strip.clientWidth) {
      if (e.deltaX < -6 && strip.scrollLeft <= 1) bounceEdge(strip, "start");
      else if (e.deltaX > 6 && strip.scrollLeft + strip.clientWidth >= strip.scrollWidth - 1) bounceEdge(strip, "end");
    }
    const vert = e.target.closest(".ui-imenu-list, .ui-modal-body, .ui-drawer-body");
    if (vert && vert.scrollHeight > vert.clientHeight) {
      if (e.deltaY < -14 && vert.scrollTop <= 1) bounceEdge(vert, "top");
      else if (e.deltaY > 14 && vert.scrollTop + vert.clientHeight >= vert.scrollHeight - 1) bounceEdge(vert, "bot");
    }
  }, { passive: true });

  // Reveal with masks — IntersectionObserver for [data-ui-reveal]
  const revealEls = document.querySelectorAll("[data-ui-reveal]");
  if (revealEls.length > 0) {
    const reduced = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduced || !("IntersectionObserver" in window)) {
      revealEls.forEach(function (el) { el.classList.add("is-revealed"); });
    } else {
      const io = new IntersectionObserver(function (entries) {
        entries.forEach(function (entry) {
          if (entry.isIntersecting) {
            entry.target.classList.add("is-revealed");
            io.unobserve(entry.target);
          }
        });
      }, { threshold: 0.08 });
      revealEls.forEach(function (el) { io.observe(el); });
    }
  }

  // Mark body if a BottomNav is rendered so spacing lifts cleanly
  if (document.querySelector(".ui-bottom-nav")) {
    document.body.classList.add("has-bottom-nav");
  }

  window.goui = Object.assign(window.goui || {}, {
    applyTheme: applyTheme,
    applyDensity: applyDensity,
    setLang: setLang,
    toast: showToast,
    announce: announce,
    ensureFieldVisible: ensureFieldVisible,
    confirm: function (el, msg) { pulseConfirm(el); if (msg) showToast(msg, "success"); },
    blurSwap: blurSwap,
  });

  // ==========================================================================
  // GoUILib v2.4.0 — Smart DataGrid & Power Form Controllers
  // ==========================================================================
  function dgBuildPages(current, total) {
    if (total <= 7) {
      const out = [];
      for (let i = 1; i <= total; i++) out.push(i);
      return out;
    }
    const out = [1];
    let start = current - 2;
    let end = current + 2;
    if (current <= 4) { start = 2; end = 5; }
    else if (current >= total - 3) { start = total - 4; end = total - 1; }
    if (start > 2) out.push(0);
    for (let p = start; p <= end; p++) {
      if (p > 1 && p < total) out.push(p);
    }
    if (end < total - 1) out.push(0);
    out.push(total);
    return out;
  }

  function dgRenderPager(dg, dgId, curPage, totalPages) {
    const pager = dg.querySelector('[data-ui-dg-pager="' + dgId + '"]');
    if (!pager) return;
    const prevLbl = pager.getAttribute("data-lbl-prev") || "Previous";
    const nextLbl = pager.getAttribute("data-lbl-next") || "Next";
    pager.innerHTML = "";
    const mkBtn = function (label, page, active, disabled, isNav) {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "ui-dg-page-btn" + (isNav ? " ui-dg-page-nav" : "") + (active ? " is-active" : "");
      b.setAttribute("data-ui-dg-page", String(page));
      b.setAttribute("data-dg-id", dgId);
      if (active) b.setAttribute("aria-current", "page");
      if (disabled) b.disabled = true;
      if (isNav) b.setAttribute("aria-label", label);
      b.textContent = label;
      return b;
    };
    pager.appendChild(mkBtn(prevLbl, "prev", false, curPage <= 1, true));
    dgBuildPages(curPage, totalPages).forEach(function (num) {
      if (num === 0) {
        const sp = document.createElement("span");
        sp.className = "ui-dg-ellipsis";
        sp.setAttribute("aria-hidden", "true");
        sp.textContent = "…";
        pager.appendChild(sp);
      } else {
        pager.appendChild(mkBtn(String(num), num, num === curPage, false, false));
      }
    });
    pager.appendChild(mkBtn(nextLbl, "next", false, curPage >= totalPages, true));
  }

  function dgSync(dgId, resetPage) {
    const dg = document.getElementById(dgId);
    if (!dg) return;
    const searchEl = dg.querySelector('[data-ui-dg-search="' + dgId + '"]');
    const q = searchEl ? searchEl.value.trim().toLowerCase() : "";
    const activePill = dg.querySelector('[data-ui-dg-filter="' + dgId + '"].is-active');
    const status = activePill ? (activePill.getAttribute("data-dg-status") || "all") : "all";
    const rows = Array.from(dg.querySelectorAll("[data-ui-dg-row]"));
    const matched = [];
    rows.forEach(function (tr) {
      const hay = (tr.getAttribute("data-dg-search") || "").toLowerCase();
      const st = (tr.getAttribute("data-dg-status") || "").toLowerCase();
      const ok = (!q || hay.includes(q)) && (status === "all" || st === status);
      tr.setAttribute("data-dg-matched", ok ? "true" : "false");
      if (ok) matched.push(tr);
      else tr.hidden = true;
    });

    const hasPager = dg.hasAttribute("data-dg-pagesize");
    if (!hasPager) {
      matched.forEach(function (tr) { tr.hidden = false; });
      const sum = dg.querySelector('[data-ui-dg-summary="' + dgId + '"]');
      if (sum) {
        sum.textContent = matched.length + " / " + (sum.getAttribute("data-dg-total") || rows.length);
      }
      dgSyncBulk(dgId);
      return;
    }

    const pageSize = parseInt(dg.getAttribute("data-dg-pagesize") || "0", 10);
    const totalMatched = matched.length;
    const totalPages = (pageSize > 0 && totalMatched > 0) ? Math.ceil(totalMatched / pageSize) : 1;
    let curPage = resetPage ? 1 : (parseInt(dg.getAttribute("data-dg-page") || "1", 10) || 1);
    if (curPage < 1) curPage = 1;
    if (curPage > totalPages) curPage = totalPages;
    dg.setAttribute("data-dg-page", String(curPage));

    const startIdx = (pageSize > 0) ? (curPage - 1) * pageSize : 0;
    const endIdx = (pageSize > 0) ? Math.min(totalMatched, startIdx + pageSize) : totalMatched;
    matched.forEach(function (tr, i) {
      tr.hidden = (pageSize > 0) && (i < startIdx || i >= endIdx);
    });

    const sum = dg.querySelector('[data-ui-dg-summary="' + dgId + '"]');
    if (sum) {
      const tpl = sum.getAttribute("data-dg-range-tpl") || "Showing {{from}} to {{to}} of {{total}} entries";
      const fromNum = totalMatched === 0 ? 0 : startIdx + 1;
      sum.textContent = tpl
        .replace("{{from}}", String(fromNum))
        .replace("{{to}}", String(endIdx))
        .replace("{{total}}", String(totalMatched));
    }
    dgRenderPager(dg, dgId, curPage, totalPages);
    dgSyncBulk(dgId);
    if (typeof dgFitHeights === "function") dgFitHeights();
  }

  function dgSyncBulk(dgId) {
    const dg = document.getElementById(dgId);
    if (!dg) return;
    const chks = Array.from(dg.querySelectorAll('[data-ui-dg-row-chk="' + dgId + '"]'));
    const checked = chks.filter(function (c) { return c.checked; }).length;
    const bulk = dg.querySelector('[data-ui-dg-bulk="' + dgId + '"]');
    const num = dg.querySelector('[data-ui-dg-bulk-num="' + dgId + '"]');
    if (bulk) bulk.hidden = checked === 0;
    if (num) num.textContent = String(checked);
    const allChk = dg.querySelector('[data-ui-dg-select-all="' + dgId + '"]');
    if (allChk) allChk.checked = chks.length > 0 && checked === chks.length;
  }

  function dgExportCSV(dgId, filename) {
    const dg = document.getElementById(dgId);
    if (!dg) return;
    const tbl = dg.querySelector("table");
    if (!tbl) return;
    const csvEsc = function (v) {
      const s = String(v || "").replace(/\s+/g, " ").trim();
      return '"' + s.replace(/"/g, '""') + '"';
    };
    const lines = [];
    const headers = Array.from(tbl.querySelectorAll("thead th"))
      .filter(function (th) { return !th.hasAttribute("data-dg-skip-export"); })
      .map(function (th) { return csvEsc(th.textContent); });
    lines.push(headers.join(","));
    Array.from(tbl.querySelectorAll("tbody tr[data-ui-dg-row]")).forEach(function (tr) {
      const matched = tr.getAttribute("data-dg-matched");
      if (matched === "false" || (matched === null && tr.hidden)) return;
      const cells = Array.from(tr.querySelectorAll("td"))
        .filter(function (td) { return !td.hasAttribute("data-dg-skip-export"); })
        .map(function (td) { return csvEsc(td.getAttribute("data-dg-val") || td.textContent); });
      lines.push(cells.join(","));
    });
    const blob = new Blob([lines.join("\n")], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = filename || "export.csv";
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(function () { URL.revokeObjectURL(url); }, 1000);
    announce("Exported " + (filename || "export.csv"));
  }

  function dgSort(dgId, colIdx, numeric, btn) {
    const dg = document.getElementById(dgId);
    if (!dg) return;
    const th = btn.closest("th");
    const prev = th ? th.getAttribute("aria-sort") : "none";
    const nextDir = prev === "ascending" ? "descending" : "ascending";
    dg.querySelectorAll("thead th[aria-sort]").forEach(function (h) { h.setAttribute("aria-sort", "none"); });
    if (th) th.setAttribute("aria-sort", nextDir);
    const tbody = dg.querySelector("tbody");
    if (!tbody) return;
    const rows = Array.from(tbody.querySelectorAll("tr[data-ui-dg-row]"));
    const offset = dg.querySelector("[data-ui-dg-select-all]") ? 1 : 0;
    rows.sort(function (a, b) {
      const ca = a.children[colIdx + offset];
      const cb = b.children[colIdx + offset];
      const va = ca ? (ca.getAttribute("data-dg-val") || ca.textContent || "").trim() : "";
      const vb = cb ? (cb.getAttribute("data-dg-val") || cb.textContent || "").trim() : "";
      let cmp = 0;
      if (numeric) {
        const na = parseFloat(va.replace(/[^0-9.-]/g, "")) || 0;
        const nb = parseFloat(vb.replace(/[^0-9.-]/g, "")) || 0;
        cmp = na - nb;
      } else {
        cmp = va.localeCompare(vb, undefined, { numeric: true, sensitivity: "base" });
      }
      return nextDir === "ascending" ? cmp : -cmp;
    });
    rows.forEach(function (r) { tbody.appendChild(r); });
    if (dg.hasAttribute("data-dg-pagesize")) dgSync(dgId, true);
    announce("Sorted " + nextDir);
  }

  // DualRangeSlider updater
  function updateDualRange(id) {
    const wrap = document.getElementById(id);
    if (!wrap) return;
    const lowEl = wrap.querySelector('[data-drange-low="' + id + '"]');
    const highEl = wrap.querySelector('[data-drange-high="' + id + '"]');
    const fill = wrap.querySelector('[data-drange-fill="' + id + '"]');
    const out = wrap.querySelector('[data-drange-out="' + id + '"]');
    if (!lowEl || !highEl) return;
    const min = parseFloat(lowEl.min) || 0;
    const max = parseFloat(lowEl.max) || 100;
    let lo = parseFloat(lowEl.value);
    let hi = parseFloat(highEl.value);
    if (lo > hi) { const tmp = lo; lo = hi; hi = tmp; }
    const p1 = ((lo - min) / (max - min)) * 100;
    const p2 = ((hi - min) / (max - min)) * 100;
    if (fill) { fill.style.left = p1 + "%"; fill.style.width = (p2 - p1) + "%"; }
    if (out) out.textContent = Math.round(lo) + " – " + Math.round(hi);
  }
  document.querySelectorAll("[data-ui-dual-range]").forEach(function (el) { updateDualRange(el.id); });

  // PasswordStrengthMeter evaluator
  function updatePwStrength(inp) {
    const meterId = inp.getAttribute("data-ui-pw-strength");
    const meter = document.getElementById(meterId);
    if (!meter) return;
    const v = inp.value || "";
    let score = 0;
    if (v.length >= 6) score++;
    if (v.length >= 10) score++;
    if (/[0-9]/.test(v) && /[a-zA-Z]/.test(v)) score++;
    if (/[^a-zA-Z0-9]/.test(v)) score++;
    if (v.length === 0) score = 0;
    meter.setAttribute("data-strength", String(score));
    const txt = meter.querySelector(".ui-pw-text");
    if (txt) {
      const map = ["data-lbl-hint", "data-lbl-weak", "data-lbl-fair", "data-lbl-good", "data-lbl-strong"];
      txt.textContent = meter.getAttribute(map[score]) || "";
    }
  }

  // SignaturePad pointer drawing
  document.querySelectorAll("canvas[data-sig-id]").forEach(function (cv) {
    const ctx2 = cv.getContext("2d");
    if (!ctx2) return;
    const sid = cv.getAttribute("data-sig-id");
    const out = document.querySelector('[data-sig-input="' + sid + '"]');
    let drawing = false;
    const pos = function (ev) {
      const r = cv.getBoundingClientRect();
      return { x: (ev.clientX - r.left) * (cv.width / r.width), y: (ev.clientY - r.top) * (cv.height / r.height) };
    };
    cv.addEventListener("pointerdown", function (ev) {
      drawing = true;
      cv.setPointerCapture(ev.pointerId);
      const p = pos(ev);
      ctx2.beginPath();
      ctx2.moveTo(p.x, p.y);
      ctx2.lineWidth = 2.2;
      ctx2.lineCap = "round";
      ctx2.strokeStyle = getComputedStyle(root).getPropertyValue("--ui-fg-primary").trim() || "#111";
    });
    cv.addEventListener("pointermove", function (ev) {
      if (!drawing) return;
      const p = pos(ev);
      ctx2.lineTo(p.x, p.y);
      ctx2.stroke();
    });
    const endDraw = function () {
      if (!drawing) return;
      drawing = false;
      if (out) { try { out.value = cv.toDataURL("image/png"); } catch (_) {} }
    };
    cv.addEventListener("pointerup", endDraw);
    cv.addEventListener("pointercancel", endDraw);
  });

  // Delegated input handlers for DataGrid, Combobox, DualRange & PasswordStrength
  document.addEventListener("input", function (e) {
    const t = e.target;
    if (t.matches("[data-ui-dg-search]")) {
      dgSync(t.getAttribute("data-ui-dg-search"), true);
    } else if (t.matches("[data-ui-pw-strength]")) {
      updatePwStrength(t);
    } else if (t.matches("[data-drange-low], [data-drange-high]")) {
      updateDualRange(t.getAttribute("data-drange-low") || t.getAttribute("data-drange-high"));
    } else if (t.matches("[data-cb-input]")) {
      const cb = t.closest("[data-ui-combobox]");
      if (!cb) return;
      const q = t.value.trim().toLowerCase();
      const dd = cb.querySelector("[data-cb-list]");
      if (dd) {
        dd.hidden = false;
        t.setAttribute("aria-expanded", "true");
        const tokens = q.split(/\s+/).filter(Boolean);
        dd.querySelectorAll("[data-cb-val]").forEach(function (opt) {
          const hay = (opt.getAttribute("data-cb-search") || "").toLowerCase();
          opt.hidden = tokens.length > 0 && !tokens.every(function (tok) { return hay.includes(tok); });
        });
      }
    }
  });

  document.addEventListener("focusin", function (e) {
    if (e.target && e.target.matches && e.target.matches("[data-cb-input]")) {
      const cb = e.target.closest("[data-ui-combobox]");
      const dd = cb && cb.querySelector("[data-cb-list]");
      if (dd) { dd.hidden = false; e.target.setAttribute("aria-expanded", "true"); }
    }
  });

  // TagInput Enter / Backspace handling
  function syncTagStore(wrap) {
    const store = wrap.querySelector("[data-tag-store]");
    if (!store) return;
    const vals = Array.from(wrap.querySelectorAll("[data-tag-val]")).map(function (el) { return el.getAttribute("data-tag-val"); });
    store.value = vals.join(",");
  }

  document.addEventListener("keydown", function (e) {
    if (e.target && e.target.matches && e.target.matches("[data-tag-entry]")) {
      const wrap = e.target.closest("[data-ui-tag-input]");
      if (!wrap) return;
      if (e.key === "Enter") {
        e.preventDefault();
        const val = e.target.value.trim();
        if (!val) return;
        const exists = Array.from(wrap.querySelectorAll("[data-tag-val]")).some(function (c) { return c.getAttribute("data-tag-val").toLowerCase() === val.toLowerCase(); });
        if (!exists) {
          const chip = document.createElement("span");
          chip.className = "ui-tag-chip";
          chip.setAttribute("data-tag-val", val);
          chip.textContent = val + " ";
          const rm = document.createElement("button");
          rm.type = "button";
          rm.className = "ui-tag-chip-rm";
          rm.setAttribute("data-tag-remove", "true");
          rm.setAttribute("aria-label", "Remove " + val);
          rm.textContent = "×";
          chip.appendChild(rm);
          wrap.querySelector("[data-tag-chips]")?.appendChild(chip);
          syncTagStore(wrap);
        }
        e.target.value = "";
      } else if (e.key === "Backspace" && e.target.value === "") {
        const chips = wrap.querySelectorAll("[data-tag-val]");
        if (chips.length > 0) {
          chips[chips.length - 1].remove();
          syncTagStore(wrap);
        }
      }
    }
  });

  // Delegated click handlers for DataGrid, Combobox, TagInput, DateRange, Wizard & SignaturePad
  document.addEventListener("click", function (e) {
    // Close open comboboxes when clicking outside
    if (!e.target.closest("[data-ui-combobox]")) {
      document.querySelectorAll("[data-cb-list]:not([hidden])").forEach(function (dd) { dd.hidden = true; });
      document.querySelectorAll("[data-cb-input][aria-expanded='true']").forEach(function (i) { i.setAttribute("aria-expanded", "false"); });
    }

    const dgFilter = e.target.closest("[data-ui-dg-filter]");
    if (dgFilter) {
      const id = dgFilter.getAttribute("data-ui-dg-filter");
      const dg = document.getElementById(id);
      if (dg) {
        dg.querySelectorAll('[data-ui-dg-filter="' + id + '"]').forEach(function (b) {
          const on = b === dgFilter;
          b.classList.toggle("is-active", on);
          b.setAttribute("aria-pressed", String(on));
        });
        dgSync(id, true);
      }
      return;
    }

    const dgPageBtn = e.target.closest("[data-ui-dg-page]");
    if (dgPageBtn && !dgPageBtn.disabled) {
      const id = dgPageBtn.getAttribute("data-dg-id");
      const dg = document.getElementById(id);
      if (dg) {
        const raw = dgPageBtn.getAttribute("data-ui-dg-page");
        let cur = parseInt(dg.getAttribute("data-dg-page") || "1", 10) || 1;
        if (raw === "prev") cur--;
        else if (raw === "next") cur++;
        else cur = parseInt(raw, 10) || 1;
        dg.setAttribute("data-dg-page", String(cur));
        dgSync(id, false);
        const wrap = dg.querySelector(".ui-dg-wrap");
        if (wrap) wrap.scrollTop = 0;
      }
      return;
    }

    const dgSortBtn = e.target.closest("[data-ui-dg-sort]");
    if (dgSortBtn) {
      dgSort(dgSortBtn.getAttribute("data-ui-dg-sort"), parseInt(dgSortBtn.getAttribute("data-dg-col") || "0", 10), dgSortBtn.getAttribute("data-dg-numeric") === "true", dgSortBtn);
      return;
    }

    const dgExp = e.target.closest("[data-ui-dg-export]");
    if (dgExp) {
      dgExportCSV(dgExp.getAttribute("data-ui-dg-export"), dgExp.getAttribute("data-dg-filename"));
      return;
    }

    const dgClear = e.target.closest("[data-ui-dg-clear-sel]");
    if (dgClear) {
      const id = dgClear.getAttribute("data-ui-dg-clear-sel");
      const dg = document.getElementById(id);
      if (dg) {
        dg.querySelectorAll('[data-ui-dg-row-chk="' + id + '"], [data-ui-dg-select-all="' + id + '"]').forEach(function (c) { c.checked = false; });
        dgSyncBulk(id);
      }
      return;
    }

    const drPreset = e.target.closest("[data-ui-dr-preset]");
    if (drPreset) {
      const id = drPreset.getAttribute("data-ui-dr-preset");
      const range = drPreset.getAttribute("data-dr-range");
      const fromEl = document.querySelector('[data-dr-from="' + id + '"]');
      const toEl = document.querySelector('[data-dr-to="' + id + '"]');
      const now = new Date();
      const fmt = function (d) { return d.toISOString().slice(0, 10); };
      let start = new Date(now);
      if (range === "month") start = new Date(now.getFullYear(), now.getMonth(), 1);
      else start.setDate(now.getDate() - (parseInt(range, 10) || 0));
      if (fromEl) fromEl.value = fmt(start);
      if (toEl) toEl.value = fmt(now);
      const bar = drPreset.closest(".ui-dr-presets");
      if (bar) bar.querySelectorAll(".ui-dr-preset").forEach(function (b) { b.classList.toggle("is-active", b === drPreset); });
      return;
    }

    const cbOpt = e.target.closest("[data-cb-val]");
    if (cbOpt) {
      const cb = cbOpt.closest("[data-ui-combobox]");
      if (!cb) return;
      const val = cbOpt.getAttribute("data-cb-val");
      const lbl = cbOpt.getAttribute("data-cb-label") || val;
      const multi = cb.getAttribute("data-cb-multi") === "true";
      const name = cb.getAttribute("data-cb-name") || cb.id;
      const chipsWrap = cb.querySelector("[data-cb-chips]");
      const hidWrap = cb.querySelector("[data-cb-hiddens]");
      const isSel = cbOpt.classList.contains("is-selected");
      if (!multi) {
        cb.querySelectorAll("[data-cb-val]").forEach(function (o) { o.classList.remove("is-selected"); o.setAttribute("aria-selected", "false"); });
        if (chipsWrap) chipsWrap.innerHTML = "";
        if (hidWrap) hidWrap.innerHTML = "";
      }
      if (!isSel || !multi) {
        cbOpt.classList.add("is-selected");
        cbOpt.setAttribute("aria-selected", "true");
        if (chipsWrap) {
          const chip = document.createElement("span");
          chip.className = "ui-tag-chip";
          chip.setAttribute("data-cb-chip", val);
          chip.textContent = lbl + " ";
          const rm = document.createElement("button");
          rm.type = "button";
          rm.className = "ui-tag-chip-rm";
          rm.setAttribute("data-cb-remove", val);
          rm.setAttribute("aria-label", "Remove " + lbl);
          rm.textContent = "×";
          chip.appendChild(rm);
          chipsWrap.appendChild(chip);
        }
        if (hidWrap) {
          const h = document.createElement("input");
          h.type = "hidden"; h.name = name; h.value = val; h.setAttribute("data-cb-hidden", val);
          hidWrap.appendChild(h);
        }
      } else {
        cbOpt.classList.remove("is-selected");
        cbOpt.setAttribute("aria-selected", "false");
        cb.querySelector('[data-cb-chip="' + val + '"]')?.remove();
        cb.querySelector('[data-cb-hidden="' + val + '"]')?.remove();
      }
      if (!multi) cb.querySelector("[data-cb-list]").hidden = true;
      return;
    }

    const cbRm = e.target.closest("[data-cb-remove]");
    if (cbRm) {
      const cb = cbRm.closest("[data-ui-combobox]");
      const val = cbRm.getAttribute("data-cb-remove");
      if (cb) {
        cb.querySelector('[data-cb-chip="' + val + '"]')?.remove();
        cb.querySelector('[data-cb-hidden="' + val + '"]')?.remove();
        const opt = cb.querySelector('[data-cb-val="' + val + '"]');
        if (opt) { opt.classList.remove("is-selected"); opt.setAttribute("aria-selected", "false"); }
      }
      return;
    }

    const tagRm = e.target.closest("[data-tag-remove]");
    if (tagRm) {
      const wrap = tagRm.closest("[data-ui-tag-input]");
      tagRm.closest("[data-tag-val]")?.remove();
      if (wrap) syncTagStore(wrap);
      return;
    }

    const wizBtn = e.target.closest("[data-wiz-next], [data-wiz-prev]");
    if (wizBtn) {
      const id = wizBtn.getAttribute("data-wiz-next") || wizBtn.getAttribute("data-wiz-prev");
      const wiz = document.getElementById(id);
      if (!wiz) return;
      const total = parseInt(wiz.getAttribute("data-wiz-total") || "1", 10);
      let cur = parseInt(wiz.getAttribute("data-wiz-cur") || "0", 10);
      cur = wizBtn.hasAttribute("data-wiz-next") ? Math.min(total - 1, cur + 1) : Math.max(0, cur - 1);
      wiz.setAttribute("data-wiz-cur", String(cur));
      wiz.querySelectorAll("[data-wiz-panel]").forEach(function (p) { p.hidden = p.getAttribute("data-wiz-panel") !== String(cur); });
      wiz.querySelectorAll("[data-wiz-indicator]").forEach(function (d) {
        const idx = parseInt(d.getAttribute("data-wiz-indicator") || "0", 10);
        d.classList.toggle("is-active", idx === cur);
        d.classList.toggle("is-done", idx < cur);
      });
      const prevBtn = wiz.querySelector('[data-wiz-prev="' + id + '"]');
      const nextBtn = wiz.querySelector('[data-wiz-next="' + id + '"]');
      const subBtn = wiz.querySelector('[data-wiz-submit="' + id + '"]');
      if (prevBtn) prevBtn.disabled = cur === 0;
      if (nextBtn) nextBtn.hidden = cur === total - 1;
      if (subBtn) subBtn.hidden = cur !== total - 1;
      return;
    }

    const sigClear = e.target.closest("[data-sig-clear]");
    if (sigClear) {
      const sid = sigClear.getAttribute("data-sig-clear");
      const cv = document.getElementById(sid);
      const out = document.querySelector('[data-sig-input="' + sid + '"]');
      if (cv && cv.getContext) cv.getContext("2d").clearRect(0, 0, cv.width, cv.height);
      if (out) out.value = "";
      return;
    }
  });

  document.addEventListener("change", function (e) {
    const t = e.target;
    if (t.matches("[data-ui-dg-select-all]")) {
      const id = t.getAttribute("data-ui-dg-select-all");
      const dg = document.getElementById(id);
      if (dg) {
        dg.querySelectorAll('[data-ui-dg-row-chk="' + id + '"]').forEach(function (c) {
          const row = c.closest("[data-ui-dg-row]");
          if (!row || !row.hidden) c.checked = t.checked;
        });
        dgSyncBulk(id);
      }
    } else if (t.matches("[data-ui-dg-row-chk]")) {
      dgSyncBulk(t.getAttribute("data-ui-dg-row-chk"));
    } else if (t.matches("[data-ui-dg-pagesize]")) {
      const id = t.getAttribute("data-ui-dg-pagesize");
      const dg = document.getElementById(id);
      if (dg) {
        dg.setAttribute("data-dg-pagesize", t.value || "0");
        dgSync(id, true);
        const wrap = dg.querySelector(".ui-dg-wrap");
        if (wrap) wrap.scrollTop = 0;
        announce("Showing " + (t.value === "0" ? "all" : t.value) + " entries per page");
      }
    }
  });

  // ==========================================================================
  // GoUILib v3.0.0 / v3.1.0 — Declarative Partial Swap, Form Swap, Swap Modes,
  // Debounced Swaps, SSE Visibility Reconnect, View Transitions & Auto-Scroll
  // ==========================================================================
  function prefersReducedMotion() {
    return window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  }

  function withViewTransition(fn) {
    if (typeof document.startViewTransition === "function" && !prefersReducedMotion()) {
      document.startViewTransition(fn);
    } else {
      fn();
    }
  }

  function getCSRFToken() {
    const meta = document.querySelector('meta[name="csrf-token"]');
    return meta ? meta.getAttribute("content") || "" : "";
  }

  function applySwapHTML(target, html, mode) {
    const run = function () {
      const m = (mode || "innerHTML").toLowerCase();
      if (m === "outerhtml") {
        target.outerHTML = html;
      } else if (m === "beforeend") {
        target.insertAdjacentHTML("beforeend", html);
      } else if (m === "afterbegin") {
        target.insertAdjacentHTML("afterbegin", html);
      } else if (m === "delete") {
        target.remove();
      } else {
        target.innerHTML = html;
      }
      const chatBody = target.matches && target.matches(".ui-chat-body") ? target : target.querySelector && target.querySelector(".ui-chat-body");
      if (chatBody) chatBody.scrollTop = chatBody.scrollHeight;
      const firstInv = document.querySelector('[aria-invalid="true"]');
      if (firstInv && typeof firstInv.focus === "function") {
        try { firstInv.focus({ preventScroll: false }); } catch (_) {}
      }
    };
    withViewTransition(run);
    announce("Updated");
  }

  function performSwap(el, url, targetSel, mode, fetchOpts) {
    const target = targetSel ? document.querySelector(targetSel) : null;
    if (!url || !target || !window.fetch) return;
    el.classList.add("is-swapping");
    target.setAttribute("aria-busy", "true");
    const headers = Object.assign({ "X-GoUILib-Partial": "true" }, (fetchOpts && fetchOpts.headers) || {});
    const csrf = getCSRFToken();
    if (csrf && !headers["X-CSRF-Token"]) headers["X-CSRF-Token"] = csrf;
    fetch(url, Object.assign({}, fetchOpts || {}, { headers: headers }))
      .then(function (res) { if (!res.ok) throw new Error("HTTP " + res.status); return res.text(); })
      .then(function (html) {
        applySwapHTML(target, html, mode);
        if (el.getAttribute("data-ui-reset") === "true" && typeof el.reset === "function") el.reset();
        pulseSelect(target);
      })
      .catch(function (err) { showToast("Swap failed: " + err.message, "danger"); })
      .finally(function () {
        el.classList.remove("is-swapping");
        if (document.body.contains(target)) target.removeAttribute("aria-busy");
      });
  }

  document.addEventListener("submit", function (e) {
    const form = e.target.closest("form[data-ui-form-swap]");
    if (!form || form.classList.contains("is-swapping")) return;
    e.preventDefault();
    const method = (form.getAttribute("method") || "POST").toUpperCase();
    const action = form.getAttribute("action") || form.getAttribute("data-ui-form-swap") || window.location.href;
    const targetSel = form.getAttribute("data-ui-target");
    const mode = form.getAttribute("data-ui-swap-mode") || "innerHTML";
    if (method === "GET") {
      const qs = new URLSearchParams(new FormData(form)).toString();
      const sep = action.includes("?") ? "&" : "?";
      performSwap(form, qs ? action + sep + qs : action, targetSel, mode, { method: "GET" });
    } else {
      performSwap(form, action, targetSel, mode, { method: method, body: new FormData(form) });
    }
  });

  const debounceTimers = new WeakMap();
  document.addEventListener("input", function (e) {
    const inp = e.target.closest("[data-ui-debounce][data-ui-swap]");
    if (!inp) return;
    const ms = Math.max(0, parseInt(inp.getAttribute("data-ui-debounce") || "300", 10));
    clearTimeout(debounceTimers.get(inp));
    debounceTimers.set(inp, setTimeout(function () {
      const base = inp.getAttribute("data-ui-swap");
      const name = inp.getAttribute("name") || "q";
      const sep = base.includes("?") ? "&" : "?";
      const url = base + sep + encodeURIComponent(name) + "=" + encodeURIComponent(inp.value || "");
      performSwap(inp, url, inp.getAttribute("data-ui-target"), inp.getAttribute("data-ui-swap-mode") || "innerHTML", { method: "GET" });
    }, ms));
  });

  // Declarative SSE binding (data-ui-sse-url + data-sse-event) with visibility pause & backoff
  document.querySelectorAll("[data-ui-sse-url]").forEach(function (el) {
    if (typeof window.EventSource !== "function") return;
    const url = el.getAttribute("data-ui-sse-url");
    const evName = el.getAttribute("data-sse-event") || "message";
    const mode = el.getAttribute("data-ui-swap-mode") || "innerHTML";
    let es = null;
    let delay = 1000;
    let retryTimer = null;
    function disconnect() {
      clearTimeout(retryTimer);
      if (es) { es.close(); es = null; }
    }
    function connect() {
      if (document.hidden || es) return;
      es = new EventSource(url);
      es.addEventListener(evName, function (ev) {
        delay = 1000;
        applySwapHTML(el, ev.data, mode);
      });
      es.onerror = function () {
        disconnect();
        if (!document.hidden) {
          retryTimer = setTimeout(connect, delay);
          delay = Math.min(delay * 2, 30000);
        }
      };
    }
    document.addEventListener("visibilitychange", function () {
      if (document.hidden) disconnect();
      else connect();
    });
    connect();
  });

  document.addEventListener("click", function (e) {
    // Declarative Partial Swap (data-ui-swap="<url>" data-ui-target="#id")
    const swapEl = e.target.closest("[data-ui-swap]");
    if (swapEl && !swapEl.matches("input, textarea, select") && !swapEl.classList.contains("is-swapping")) {
      const url = swapEl.getAttribute("data-ui-swap");
      const targetSel = swapEl.getAttribute("data-ui-target");
      const mode = swapEl.getAttribute("data-ui-swap-mode") || "innerHTML";
      if (url && targetSel) {
        e.preventDefault();
        performSwap(swapEl, url, targetSel, mode, { method: "GET" });
      }
      return;
    }

    // SpotlightTour launcher & stepping
    const tourOpen = e.target.closest("[data-ui-tour-open]");
    if (tourOpen) {
      const tid = tourOpen.getAttribute("data-ui-tour-open");
      const tour = document.getElementById(tid);
      if (tour) {
        tour.hidden = false;
        showTourStep(tour, 0);
      }
      return;
    }
    const tourClose = e.target.closest("[data-tour-close]");
    if (tourClose) {
      const tour = document.getElementById(tourClose.getAttribute("data-tour-close"));
      if (tour) {
        document.querySelectorAll(".ui-tour-highlight").forEach(function (el) { el.classList.remove("ui-tour-highlight"); });
        tour.hidden = true;
      }
      return;
    }
    const tourNext = e.target.closest("[data-tour-next]");
    if (tourNext) {
      const tour = document.getElementById(tourNext.getAttribute("data-tour-next"));
      if (tour) {
        const total = parseInt(tour.getAttribute("data-tour-total") || "1", 10);
        const cur = parseInt(tour.getAttribute("data-tour-cur") || "0", 10) + 1;
        if (cur >= total) {
          document.querySelectorAll(".ui-tour-highlight").forEach(function (el) { el.classList.remove("ui-tour-highlight"); });
          tour.hidden = true;
          showToast("Tour complete!", "success");
        } else {
          showTourStep(tour, cur);
        }
      }
      return;
    }
  });

  function showTourStep(tour, idx) {
    tour.setAttribute("data-tour-cur", String(idx));
    document.querySelectorAll(".ui-tour-highlight").forEach(function (el) { el.classList.remove("ui-tour-highlight"); });
    let activeStep = null;
    tour.querySelectorAll("[data-tour-step]").forEach(function (st) {
      const on = st.getAttribute("data-tour-step") === String(idx);
      st.hidden = !on;
      if (on) activeStep = st;
    });
    if (activeStep) {
      const sel = activeStep.getAttribute("data-tour-target");
      const target = sel ? document.querySelector(sel) : null;
      if (target) {
        target.scrollIntoView({ behavior: "smooth", block: "center" });
        target.classList.add("ui-tour-highlight");
      }
    }
  }

  // Live CountdownTimer ticker
  document.querySelectorAll("[data-ui-countdown]").forEach(function (el) {
    let rem = parseInt(el.getAttribute("data-ui-countdown") || "0", 10);
    const valEl = el.querySelector(".ui-countdown-val");
    if (!valEl || rem <= 0) return;
    const iv = setInterval(function () {
      rem--;
      if (rem <= 0) {
        valEl.textContent = "00:00";
        clearInterval(iv);
        return;
      }
      const mm = String(Math.floor(rem / 60)).padStart(2, "0");
      const ss = String(rem % 60).padStart(2, "0");
      valEl.textContent = mm + ":" + ss;
    }, 1000);
  });

  // Auto-focus first server-validated invalid field on load
  const firstInvalid = document.querySelector('[aria-invalid="true"]');
  if (firstInvalid && typeof firstInvalid.focus === "function") {
    try { firstInvalid.focus({ preventScroll: false }); } catch (_) {}
  }

  // Multi-word SearchableSelect (bordered .ui-input-wrap + non-clipping fixed dropdown)
  document.querySelectorAll('select[data-ui-searchable-select="true"]').forEach(function (sel) {
    if (sel.dataset.uiSsInit === "1") return;
    sel.dataset.uiSsInit = "1";

    const wrap = document.createElement("div");
    wrap.className = "ui-ss-wrap";
    sel.parentNode.insertBefore(wrap, sel);
    wrap.appendChild(sel);
    sel.classList.add("ui-ss-native");
    sel.setAttribute("tabindex", "-1");
    sel.setAttribute("aria-hidden", "true");

    const ctrl = document.createElement("div");
    ctrl.className = "ui-input-wrap ui-ss-control" + (sel.disabled ? " is-disabled" : "");

    const inp = document.createElement("input");
    inp.type = "text";
    inp.className = "ui-input";
    inp.autocomplete = "off";
    inp.disabled = sel.disabled;
    inp.setAttribute("data-no-draft", "true");
    inp.setAttribute("role", "combobox");
    inp.setAttribute("aria-autocomplete", "list");
    inp.setAttribute("aria-expanded", "false");
    inp.placeholder = sel.getAttribute("data-placeholder") || "Type any word to search...";

    const clearBtn = document.createElement("button");
    clearBtn.type = "button";
    clearBtn.className = "ui-ss-clear";
    clearBtn.title = "Clear selection";
    clearBtn.setAttribute("aria-label", "Clear selection");
    clearBtn.textContent = "×";
    clearBtn.style.display = "none";

    const menu = document.createElement("div");
    menu.className = "ui-ss-menu";
    menu.setAttribute("role", "listbox");

    ctrl.appendChild(inp);
    ctrl.appendChild(clearBtn);
    wrap.appendChild(ctrl);
    document.body.appendChild(menu);

    const opts = Array.from(sel.options)
      .filter(function (o) { return o.value !== ""; })
      .map(function (o) {
        return {
          value: o.value,
          label: (o.textContent || "").trim(),
          hay: ((o.textContent || "") + " " + (o.getAttribute("data-search") || "")).toLowerCase(),
        };
      });

    const labelFor = function (val) {
      const f = opts.find(function (o) { return o.value === val; });
      return f ? f.label : "";
    };
    const syncFromSelect = function () {
      inp.value = labelFor(sel.value);
      clearBtn.style.display = sel.value && !sel.disabled ? "" : "none";
      inp.setCustomValidity("");
      ctrl.classList.remove("is-invalid");
    };
    syncFromSelect();

    const positionMenu = function () {
      const r = ctrl.getBoundingClientRect();
      const maxH = 260;
      const spaceBelow = window.innerHeight - r.bottom - 12;
      const w = Math.max(r.width, 220);
      menu.style.width = w + "px";
      menu.style.left = Math.max(8, Math.min(r.left, window.innerWidth - w - 8)) + "px";
      if (spaceBelow < 180 && r.top > spaceBelow) {
        menu.style.maxHeight = Math.min(maxH, Math.max(120, r.top - 12)) + "px";
        menu.style.top = "auto";
        menu.style.bottom = (window.innerHeight - r.top + 4) + "px";
      } else {
        menu.style.maxHeight = Math.min(maxH, Math.max(120, spaceBelow)) + "px";
        menu.style.bottom = "auto";
        menu.style.top = (r.bottom + 4) + "px";
      }
    };

    let activeIdx = -1;
    let filtered = [];
    const esc = function (s) {
      return String(s || "").replace(/[&<>"']/g, function (c) {
        return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
      });
    };

    const renderMenu = function (query) {
      const tokens = String(query || "").toLowerCase().trim().split(/\s+/).filter(Boolean);
      filtered = tokens.length === 0
        ? opts
        : opts.filter(function (o) { return tokens.every(function (t) { return o.hay.includes(t); }); });
      activeIdx = filtered.length > 0 ? 0 : -1;
      if (!filtered.length) {
        menu.innerHTML = '<div class="ui-ss-empty">No matching option found</div>';
        return;
      }
      menu.innerHTML = filtered.slice(0, 80).map(function (o, i) {
        const cls = "ui-ss-opt" + (i === activeIdx ? " is-active" : "") + (o.value === sel.value ? " is-selected" : "");
        return '<div class="' + cls + '" data-ss-val="' + esc(o.value) + '" role="option"><span>' + esc(o.label) + "</span></div>";
      }).join("") + (filtered.length > 80 ? '<div class="ui-ss-empty">Showing first 80 of ' + filtered.length + " — type more to narrow</div>" : "");
    };

    const openMenu = function (q) {
      if (sel.disabled) return;
      renderMenu(q);
      positionMenu();
      menu.classList.add("is-open");
      inp.setAttribute("aria-expanded", "true");
    };
    const closeMenu = function () {
      menu.classList.remove("is-open");
      inp.setAttribute("aria-expanded", "false");
    };
    const choose = function (val) {
      sel.value = val;
      sel.dispatchEvent(new Event("change", { bubbles: true }));
      syncFromSelect();
      closeMenu();
    };
    const highlight = function () {
      menu.querySelectorAll(".ui-ss-opt").forEach(function (el, i) {
        el.classList.toggle("is-active", i === activeIdx);
        if (i === activeIdx) el.scrollIntoView({ block: "nearest" });
      });
    };

    inp.addEventListener("focus", function () {
      const curLbl = labelFor(sel.value);
      if (inp.value === curLbl) { inp.select(); openMenu(""); }
      else { openMenu(inp.value); }
    });
    inp.addEventListener("input", function () {
      if (sel.value && inp.value !== labelFor(sel.value)) {
        sel.value = "";
        sel.dispatchEvent(new Event("change", { bubbles: true }));
      }
      clearBtn.style.display = inp.value ? "" : "none";
      inp.setCustomValidity("");
      ctrl.classList.remove("is-invalid");
      openMenu(inp.value);
    });
    inp.addEventListener("keydown", function (e) {
      const shown = filtered.slice(0, 80);
      if (e.key === "ArrowDown") {
        e.preventDefault();
        if (!menu.classList.contains("is-open")) openMenu(inp.value);
        else if (shown.length) { activeIdx = (activeIdx + 1) % shown.length; highlight(); }
      } else if (e.key === "ArrowUp") {
        e.preventDefault();
        if (shown.length) { activeIdx = (activeIdx - 1 + shown.length) % shown.length; highlight(); }
      } else if (e.key === "Enter") {
        if (menu.classList.contains("is-open") && activeIdx >= 0 && shown[activeIdx]) {
          e.preventDefault();
          choose(shown[activeIdx].value);
        }
      } else if (e.key === "Escape") {
        closeMenu();
        syncFromSelect();
      }
    });
    menu.addEventListener("mousedown", function (e) {
      const opt = e.target.closest(".ui-ss-opt");
      if (!opt) return;
      e.preventDefault();
      choose(opt.getAttribute("data-ss-val") || "");
    });
    clearBtn.addEventListener("click", function () {
      sel.value = "";
      sel.dispatchEvent(new Event("change", { bubbles: true }));
      inp.value = "";
      clearBtn.style.display = "none";
      inp.focus();
      openMenu("");
    });
    window.addEventListener("scroll", function () { if (menu.classList.contains("is-open")) positionMenu(); }, true);
    window.addEventListener("resize", function () { if (menu.classList.contains("is-open")) positionMenu(); });
    document.addEventListener("click", function (e) {
      if (!wrap.contains(e.target) && !menu.contains(e.target)) {
        closeMenu();
        if (sel.value) syncFromSelect();
      }
    });
    sel.addEventListener("change", function () {
      if (document.activeElement !== inp) syncFromSelect();
    });

    const form = sel.closest("form");
    if (form && sel.required) {
      form.addEventListener("submit", function (e) {
        if (!sel.value) {
          e.preventDefault();
          ctrl.classList.add("is-invalid");
          inp.setCustomValidity("Please select an option from the list.");
          inp.reportValidity();
          inp.focus();
          openMenu(inp.value);
        } else {
          inp.setCustomValidity("");
          ctrl.classList.remove("is-invalid");
        }
      });
    }
  });

  // Exclusive Collapsible AccordionSidebar + dynamic --ui-nav-h for independent menu/page scrolling
  const syncNavHeight = function () {
    const nav = document.querySelector(".ui-navbar");
    if (nav) {
      const h = Math.round(nav.getBoundingClientRect().height);
      if (h > 0) root.style.setProperty("--ui-nav-h", h + "px");
    }
  };
  syncNavHeight();
  window.addEventListener("resize", syncNavHeight, { passive: true });
  document.querySelectorAll(".ui-acc-sidebar").forEach(function (sb) {
    const grps = Array.from(sb.querySelectorAll("details.ui-acc-group"));
    grps.forEach(function (grp) {
      grp.addEventListener("toggle", function () {
        if (!grp.open) return;
        grps.forEach(function (other) {
          if (other !== grp && other.open) other.open = false;
        });
      });
    });
  });

  // Reusable RBAC Role-Wise Menu Accessibility Matrix behavior
  document.querySelectorAll(".ui-rbac-matrix").forEach(function (rootEl) {
    rootEl.querySelectorAll(".ui-rbac-master").forEach(function (master) {
      master.addEventListener("change", function () {
        const row = master.closest("[data-ui-rbac-row]");
        if (!row) return;
        row.querySelectorAll(".ui-rbac-chk:not(:disabled)").forEach(function (cb) {
          cb.checked = master.checked;
        });
      });
    });
    rootEl.querySelectorAll(".ui-rbac-chk").forEach(function (cb) {
      cb.addEventListener("change", function () {
        const row = cb.closest("[data-ui-rbac-row]");
        if (!row) return;
        const master = row.querySelector(".ui-rbac-master");
        if (master) {
          master.checked = Array.from(row.querySelectorAll(".ui-rbac-chk")).some(function (x) { return x.checked; });
        }
      });
    });
    rootEl.querySelectorAll("[data-ui-rbac-all]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        const on = btn.getAttribute("data-ui-rbac-all") === "1";
        rootEl.querySelectorAll(".ui-rbac-chk:not(:disabled), .ui-rbac-master:not(:disabled)").forEach(function (cb) {
          cb.checked = on;
        });
      });
    });
  });

  // Reusable Universal Print Preview / PDF Modal (Alt+P / Esc / Size / Orientation / Print)
  const printModals = Array.from(document.querySelectorAll("[data-ui-print-modal]"));
  if (printModals.length) {
    const syncPrintPreview = function (m) {
      if (!m) return;
      const mid = m.id;
      const paper = m.querySelector('[data-print-paper="' + mid + '"]');
      const sizeSel = m.querySelector('[data-print-size="' + mid + '"]');
      const orientSel = m.querySelector('[data-print-orient="' + mid + '"]');
      const sz = sizeSel ? sizeSel.value : "A4";
      const ori = orientSel ? orientSel.value : "portrait";
      if (paper) {
        paper.classList.remove("is-A4", "is-Letter", "is-portrait", "is-landscape");
        paper.classList.add("is-" + sz, "is-" + ori);
      }
      const iframe = m.querySelector('[data-print-iframe="' + mid + '"]');
      if (iframe) {
        const base = iframe.getAttribute("data-print-src") || "";
        if (base) {
          const sep = base.includes("?") ? "&" : "?";
          const next = base + sep + "size=" + encodeURIComponent(sz) + "&orientation=" + encodeURIComponent(ori) + "&embed=1";
          if (iframe.getAttribute("src") !== next) iframe.setAttribute("src", next);
        }
      } else {
        const box = m.querySelector('[data-print-clone-box="' + mid + '"]');
        if (box && !box.hasChildNodes()) {
          const sel = box.getAttribute("data-print-selector") || "main";
          const src = document.querySelector(sel);
          if (src) box.innerHTML = src.innerHTML;
        }
      }
    };
    const openPrintModal = function (m) {
      if (!m) return;
      m.classList.add("is-open");
      document.documentElement.style.overflow = "hidden";
      syncPrintPreview(m);
    };
    const closePrintModal = function (m) {
      if (!m) return;
      m.classList.remove("is-open");
      document.documentElement.style.overflow = "";
    };
    document.querySelectorAll("[data-ui-print-open]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        openPrintModal(document.getElementById(btn.getAttribute("data-ui-print-open")));
      });
    });
    document.querySelectorAll("[data-ui-print-close]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        closePrintModal(document.getElementById(btn.getAttribute("data-ui-print-close")));
      });
    });
    document.querySelectorAll("[data-print-size], [data-print-orient]").forEach(function (sel) {
      sel.addEventListener("change", function () {
        const mid = sel.getAttribute("data-print-size") || sel.getAttribute("data-print-orient");
        syncPrintPreview(document.getElementById(mid));
      });
    });
    document.querySelectorAll("[data-ui-print-current]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        const mid = btn.getAttribute("data-ui-print-current");
        const m = document.getElementById(mid);
        const iframe = m && m.querySelector('[data-print-iframe="' + mid + '"]');
        if (iframe && iframe.contentWindow && typeof iframe.contentWindow.print === "function") {
          try {
            iframe.contentWindow.focus();
            iframe.contentWindow.print();
            return;
          } catch (_) {}
        }
        closePrintModal(m);
        setTimeout(function () { window.print(); }, 80);
      });
    });
    printModals.forEach(function (m) {
      m.addEventListener("click", function (e) { if (e.target === m) closePrintModal(m); });
    });
    document.addEventListener("keydown", function (e) {
      if (e.altKey && !e.ctrlKey && !e.metaKey && !e.shiftKey && e.key.toLowerCase() === "p") {
        e.preventDefault();
        if (printModals[0].classList.contains("is-open")) closePrintModal(printModals[0]);
        else openPrintModal(printModals[0]);
      } else if (e.key === "Escape") {
        printModals.forEach(closePrintModal);
      }
    });
  }

  // DataGrid Full-Screen Auto-Fit toggle across all devices (Esc to exit)
  function setDataGridFullscreen(dg, on) {
    if (!dg) return;
    dg.classList.toggle("is-fullscreen", on);
    document.documentElement.style.overflow = on ? "hidden" : "";
    const btn = dg.querySelector('[data-ui-dg-fullscreen="' + dg.id + '"]');
    if (btn) {
      btn.setAttribute("aria-pressed", String(on));
      const o = btn.querySelector(".ui-dg-fs-open");
      const c = btn.querySelector(".ui-dg-fs-close");
      if (o) o.hidden = on;
      if (c) c.hidden = !on;
    }
  }
  document.addEventListener("click", function (e) {
    const fsBtn = e.target.closest("[data-ui-dg-fullscreen]");
    if (!fsBtn) return;
    const dg = document.getElementById(fsBtn.getAttribute("data-ui-dg-fullscreen"));
    if (dg) setDataGridFullscreen(dg, !dg.classList.contains("is-fullscreen"));
  });
  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape") {
      document.querySelectorAll(".ui-datagrid.is-fullscreen").forEach(function (dg) {
        setDataGridFullscreen(dg, false);
      });
    }
  });

  // Reusable Draggable Floating Action Button (Pointer Events + Viewport Clamping + Persistence)
  document.querySelectorAll("[data-ui-draggable]").forEach(function (el) {
    const storeKey = el.getAttribute("data-ui-draggable") || "";
    const clampPos = function (x, y) {
      const r = el.getBoundingClientRect();
      const maxX = Math.max(8, window.innerWidth - (r.width || 48) - 8);
      const maxY = Math.max(8, window.innerHeight - (r.height || 48) - 8);
      return {
        x: Math.min(maxX, Math.max(8, x)),
        y: Math.min(maxY, Math.max(8, y)),
      };
    };
    const applyPos = function (x, y) {
      const p = clampPos(x, y);
      el.style.left = p.x + "px";
      el.style.top = p.y + "px";
      el.style.right = "auto";
      el.style.bottom = "auto";
      return p;
    };
    if (storeKey) {
      try {
        const saved = JSON.parse(window.localStorage.getItem(storeKey) || "null");
        if (saved && typeof saved.x === "number" && typeof saved.y === "number") {
          applyPos(saved.x, saved.y);
        }
      } catch (err) {}
    }

    let active = false, moved = false, startX = 0, startY = 0, origLeft = 0, origTop = 0;
    el.addEventListener("pointerdown", function (e) {
      if (e.button !== 0 && e.pointerType === "mouse") return;
      const r = el.getBoundingClientRect();
      active = true;
      moved = false;
      startX = e.clientX;
      startY = e.clientY;
      origLeft = r.left;
      origTop = r.top;
      if (el.setPointerCapture) {
        try { el.setPointerCapture(e.pointerId); } catch (err) {}
      }
    });
    el.addEventListener("pointermove", function (e) {
      if (!active) return;
      const dx = e.clientX - startX;
      const dy = e.clientY - startY;
      if (!moved && Math.hypot(dx, dy) > 6) {
        moved = true;
        el.classList.add("is-dragging");
      }
      if (moved) {
        e.preventDefault();
        applyPos(origLeft + dx, origTop + dy);
      }
    });
    const finish = function (e) {
      if (!active) return;
      active = false;
      el.classList.remove("is-dragging");
      if (moved) {
        const r = el.getBoundingClientRect();
        const p = applyPos(r.left, r.top);
        if (storeKey) {
          try { window.localStorage.setItem(storeKey, JSON.stringify(p)); } catch (err) {}
        }
        el.dataset.uiDragged = "1";
        setTimeout(function () { delete el.dataset.uiDragged; }, 80);
      }
      if (e && el.releasePointerCapture) {
        try { el.releasePointerCapture(e.pointerId); } catch (err) {}
      }
    };
    el.addEventListener("pointerup", finish);
    el.addEventListener("pointercancel", finish);
    el.addEventListener("click", function (e) {
      if (el.dataset.uiDragged === "1") {
        e.preventDefault();
        e.stopPropagation();
      }
    }, true);
    window.addEventListener("resize", function () {
      if (el.style.left && el.style.top) {
        applyPos(parseFloat(el.style.left) || 0, parseFloat(el.style.top) || 0);
      }
    }, { passive: true });
  });

  // Dynamic calculative DataGrid viewport height: accounts for page header, section header,
  // banners, filter bars, DataGrid toolbar/footer, and fixed app footer / mobile BottomNav
  // so pagination ALWAYS fits cleanly on screen without spilling below!
  function dgFitHeights() {
    const wraps = document.querySelectorAll(".ui-dg-wrap");
    if (!wraps.length) return;
    let bottomReserve = 20;
    const bNav = document.querySelector(".ui-bottom-nav");
    if (bNav && getComputedStyle(bNav).display !== "none") {
      bottomReserve = Math.max(bottomReserve, Math.ceil(bNav.getBoundingClientRect().height) + 18);
    }
    document.querySelectorAll("footer, .bo-footer, [data-ui-fixed-footer]").forEach(function (ft) {
      const cs = getComputedStyle(ft);
      if (cs.display !== "none" && cs.position === "fixed") {
        bottomReserve = Math.max(bottomReserve, Math.ceil(ft.getBoundingClientRect().height) + 22);
      }
    });
    const vh = window.visualViewport ? window.visualViewport.height : window.innerHeight;
    wraps.forEach(function (wrap) {
      if (wrap.getAttribute("data-dg-fixed-maxh") === "1") return;
      const dg = wrap.closest(".ui-datagrid");
      if (dg && dg.classList.contains("is-fullscreen")) return;
      const rect = wrap.getBoundingClientRect();
      if (!rect.width) return;
      const footer = dg ? dg.querySelector(".ui-dg-footer") : null;
      const fh = footer ? Math.ceil(footer.getBoundingClientRect().height) : 0;
      const mp = wrap.closest(".ui-app-main");
      const top = rect.top + (mp && mp.scrollTop > 0 ? mp.scrollTop : (window.scrollY > 0 ? window.scrollY : 0));
      wrap.style.maxHeight = Math.max(240, Math.floor(vh - top - fh - bottomReserve - 16)) + "px";
    });
  }
  dgFitHeights();
  setTimeout(dgFitHeights, 120);
  window.addEventListener("load", dgFitHeights);
  window.addEventListener("resize", dgFitHeights, { passive: true });
  window.addEventListener("orientationchange", function () { setTimeout(dgFitHeights, 150); });
  if (window.visualViewport) {
    window.visualViewport.addEventListener("resize", dgFitHeights, { passive: true });
  }
})();
