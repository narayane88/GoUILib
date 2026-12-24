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

  function pulseSelect(el) {
    if (!el) return;
    el.classList.remove("ui-just-selected");
    void el.offsetWidth;
    el.classList.add("ui-just-selected");
    el.addEventListener("animationend", function () {
      el.classList.remove("ui-just-selected");
    }, { once: true });
  }

  function applyTheme(id) {
    if (!id) return;
    root.classList.add("ui-theme-transitioning");
    root.setAttribute("data-theme", id);

    // Dynamically update data-theme-polarity from card/option metadata or fallback set
    let pol = DARK_THEMES.has(id) ? "dark" : "light";
    const metaCard = document.querySelector('[data-ui-set-theme="' + id + '"][data-theme-polarity]');
    if (metaCard) {
      pol = metaCard.getAttribute("data-theme-polarity");
    } else {
      const metaOpt = document.querySelector('[data-ui-theme-select] option[value="' + id + '"][data-theme-polarity]');
      if (metaOpt) pol = metaOpt.getAttribute("data-theme-polarity");
    }
    root.setAttribute("data-theme-polarity", pol);

    setTimeout(function () { root.classList.remove("ui-theme-transitioning"); }, 320);
    try { localStorage.setItem("gouilib_theme", id); } catch (_) {}
    setCookie("gouilib_theme", id);

    document.querySelectorAll("[data-ui-theme-select]").forEach(function (sel) {
      sel.value = id;
    });
    document.querySelectorAll("[data-ui-set-theme]").forEach(function (btn) {
      const match = btn.getAttribute("data-ui-set-theme") === id;
      btn.classList.toggle("is-active", match);
      btn.setAttribute("aria-pressed", String(match));
      if (match) pulseSelect(btn);
    });
    if (window.goui && typeof window.goui.onThemeChange === "function") {
      window.goui.onThemeChange(id);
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

  function showToast(message, tone) {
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
    toast.textContent = message;
    region.appendChild(toast);
    setTimeout(function () {
      toast.style.opacity = "0";
      toast.style.transition = "opacity 0.25s ease";
      setTimeout(function () { toast.remove(); }, 260);
    }, 3200);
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

  // Restore saved theme on load if server didn't specify one via cookie
  try {
    const saved = localStorage.getItem("gouilib_theme");
    if (saved && !document.cookie.includes("gouilib_theme=")) {
      applyTheme(saved);
    }
  } catch (_) {}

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
    } else if (t.matches("[data-ui-icon-filter]")) {
      filterIcons();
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

    const setThemeBtn = e.target.closest("[data-ui-set-theme]");
    if (setThemeBtn) {
      applyTheme(setThemeBtn.getAttribute("data-ui-set-theme"));
      return;
    }
    if (e.target.closest("[data-ui-theme-toggle]")) {
      const cur = root.getAttribute("data-theme") || "light";
      applyTheme(DARK_THEMES.has(cur) ? "light" : "dark");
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
      }
      return;
    }
    if (!e.target.closest(".ui-menu-panel")) {
      closeAllMenus();
    }
    const openModalBtn = e.target.closest("[data-ui-modal-open]");
    if (openModalBtn) {
      const modal = document.getElementById(openModalBtn.getAttribute("data-ui-modal-open"));
      if (modal) modal.hidden = false;
      return;
    }
    const closeModalTarget = e.target.closest("[data-ui-modal-close]");
    if (closeModalTarget) {
      if (closeModalTarget.hasAttribute("data-ui-modal") && e.target !== closeModalTarget) {
        return;
      }
      const modal = document.getElementById(closeModalTarget.getAttribute("data-ui-modal-close"));
      if (modal) modal.hidden = true;
      return;
    }
    const toastBtn = e.target.closest("[data-ui-toast]");
    if (toastBtn) {
      showToast(toastBtn.getAttribute("data-ui-toast"), toastBtn.getAttribute("data-toast-tone"));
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
      if (sIcon) sIcon.hidden = show;
      if (hIcon) hIcon.hidden = !show;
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
    const actionBtn = e.target.closest("[data-ui-on-click]");
    if (actionBtn && window.goui && typeof window.goui.send === "function") {
      window.goui.send(actionBtn.getAttribute("data-ui-on-click"), actionBtn.getAttribute("data-ui-click-payload") || "");
    }
  });

  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape") {
      closeAllMenus();
      document.querySelectorAll("[data-ui-modal]").forEach(function (m) { m.hidden = true; });
    }
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
      const cmd = document.querySelector("[data-ui-modal-open]");
      if (cmd && cmd.classList.contains("ui-cmd-trigger")) {
        e.preventDefault();
        const modal = document.getElementById(cmd.getAttribute("data-ui-modal-open"));
        if (modal) modal.hidden = false;
      }
    }
  });

  window.goui = Object.assign(window.goui || {}, {
    applyTheme: applyTheme,
    setLang: setLang,
    toast: showToast,
  });
})();
