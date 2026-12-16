"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const bodyInput = document.getElementById("body-search-input");
  const bodyResults = document.getElementById("body-search-results");
  const navSearchBtn = document.getElementById("nav-search-btn");
  const recentTab = document.getElementById("tab-recent");

  // Exit immediately if this page does not contain the Search Hub input
  if (!bodyInput || !bodyResults) return;

  const urlParams = new URLSearchParams(window.location.search);
  const initialQuery = (urlParams.get("q") || urlParams.get("tag") || "").trim();
  if (initialQuery) {
    bodyInput.value = initialQuery;
  }

  const rawRoot = document.body.dataset.relativeRoot || "";
  const relativeRoot = rawRoot && !rawRoot.endsWith("/") ? `${rawRoot}/` : rawRoot;

  const workerUrl = new URL(`${relativeRoot}assets/js/search_worker.js`, window.location.href).href;
  const dbUrl = new URL(`${relativeRoot}search.db`, window.location.href).href;

  let worker = null;
  let activeSearchId = 0;

  function initWorker() {
    if (worker) return;

    try {
      worker = new Worker(workerUrl);

      worker.onmessage = (e) => {
        const { type, query, searchId, hits, hasMore, isDefault, error } = e.data || {};

        if (type === "ready") {
          const currentQuery = bodyInput.value.trim();
          dispatchSearch(currentQuery, bodyResults);
          return;
        }

        if (type === "error") {
          console.error("[Kykloi Search] Worker initialization failed:", error);
          bodyResults.innerHTML = `
            <li class="search-result-message error">
              Search index unavailable: ${escapeHtml(error)}
            </li>`;
          return;
        }

        if (type === "results") {
          if (searchId !== activeSearchId) return;
          renderResults(hits, hasMore, query, isDefault, bodyResults);
        }
      };

      worker.postMessage({ type: "init", dbUrl });
    } catch (err) {
      console.error("[Kykloi Search] Failed to create search worker:", err);
    }
  }

  function escapeHtml(str) {
    if (!str) return "";
    return str
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#039;");
  }

  function renderResults(hits, hasMore, query, isDefault, container) {
    if (!hits || hits.length === 0) {
      container.innerHTML = `
        <li class="search-result-message">
          No documents matching "<strong>${escapeHtml(query.trim())}</strong>"
        </li>`;
      return;
    }

    let headerHtml = "";
    if (isDefault) {
      headerHtml = `
        <li class="search-results-header">
          Recent Notes (${hits.length})
        </li>`;
    }

    let itemsHtml = hits
      .map((item) => {
        const cleanUrl = item.url.startsWith("/") ? item.url.slice(1) : item.url;
        const targetUrl = `${relativeRoot}${cleanUrl}`;
        const title = item.title || item.url;

        return `
          <li class="search-result-item">
            <a href="${targetUrl}" class="search-result-link">
              <span class="search-result-title">${escapeHtml(title)}</span>
            </a>
          </li>`;
      })
      .join("");

    if (hasMore) {
      itemsHtml += `
        <li class="search-result-message">
          Showing top 100 results. Refine your query for more specific matches.
        </li>`;
    }

    if (recentTab) {
      recentTab.textContent = isDefault ? "Recent" : "Results";
    }

    container.innerHTML = headerHtml + itemsHtml;
  }

  function dispatchSearch(query, container) {
    initWorker();
    activeSearchId += 1;
    worker.postMessage({
      type: "search",
      query: (query || "").trim(),
      searchId: activeSearchId,
    });
  }

  function debounce(fn, delayMs) {
    let timer = null;
    return (...args) => {
      clearTimeout(timer);
      timer = setTimeout(() => fn(...args), delayMs);
    };
  }

  const debouncedSearch = debounce(dispatchSearch, 120);

  bodyInput.addEventListener("input", (e) => {
    const hasQuery = e.target.value.trim() !== "";
    if (recentTab) {
      recentTab.textContent = hasQuery ? "Results" : "Recent";
    }
    debouncedSearch(e.target.value, bodyResults);
  });

  bodyInput.addEventListener("search", () => {
    const hasQuery = bodyInput.value.trim() !== "";
    if (recentTab) {
      recentTab.textContent = hasQuery ? "Results" : "Recent";
    }
    debouncedSearch(bodyInput.value, bodyResults);
  });

  if (navSearchBtn) {
    navSearchBtn.addEventListener("click", (e) => {
      e.preventDefault();
      bodyInput.focus();
      bodyInput.scrollIntoView({ behavior: "smooth", block: "center" });
    });
  }

  if (window.location.search.includes("focus=1") || initialQuery) {
    bodyInput.focus();
    if (initialQuery) {
      bodyInput.scrollIntoView({ behavior: "smooth", block: "center" });
    }
  } else if (window.innerWidth > 768) {
    bodyInput.focus();
  }

  window.addEventListener("keydown", (e) => {
    const isModifierK = (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k";
    const isSlash = e.key === "/" && !["INPUT", "TEXTAREA"].includes(document.activeElement?.tagName);

    if (isModifierK || isSlash) {
      e.preventDefault();
      bodyInput.focus();
      bodyInput.scrollIntoView({ behavior: "smooth", block: "center" });
    }
  });

  function initTabs() {
    const tabs = Array.from(document.querySelectorAll('.tab-list [role="tab"]'));
    const panels = Array.from(document.querySelectorAll('.tab-panels [role="tabpanel"]'));
    if (tabs.length === 0 || panels.length === 0) return;

    function activateTab(tab, focus = true) {
      tabs.forEach((t) => {
        t.setAttribute("aria-selected", "false");
        t.setAttribute("tabindex", "-1");
      });
      panels.forEach((p) => p.setAttribute("hidden", "true"));

      tab.setAttribute("aria-selected", "true");
      tab.setAttribute("tabindex", "0");
      const targetPanel = document.getElementById(tab.getAttribute("aria-controls"));
      if (targetPanel) targetPanel.removeAttribute("hidden");
      if (focus) tab.focus();
    }

    tabs.forEach((tab, idx) => {
      tab.addEventListener("click", () => activateTab(tab, false));

      tab.addEventListener("keydown", (e) => {
        let nextIdx = null;
        if (e.key === "ArrowRight") nextIdx = (idx + 1) % tabs.length;
        if (e.key === "ArrowLeft") nextIdx = (idx - 1 + tabs.length) % tabs.length;
        if (e.key === "Home") nextIdx = 0;
        if (e.key === "End") nextIdx = tabs.length - 1;

        if (nextIdx !== null) {
          e.preventDefault();
          activateTab(tabs[nextIdx]);
        }
      });
    });

    // Automatically switch to Results tab when typing in search
    bodyInput.addEventListener("input", () => {
      if (bodyInput.value.trim() !== "" && recentTab && recentTab.getAttribute("aria-selected") !== "true") {
        activateTab(recentTab, false);
      }
    });

    // Clicking a tag pill populates search and switches to Results tab
    document.addEventListener("click", (e) => {
      const pill = e.target.closest(".tag-pill");
      if (!pill) return;
      e.preventDefault();
      const tag = pill.dataset.tag || pill.textContent.replace(/^#/, "").trim();
      bodyInput.value = tag;
      if (recentTab) {
        recentTab.textContent = "Results";
        activateTab(recentTab, false);
      }
      debouncedSearch(tag, bodyResults);
      bodyInput.focus();
    });
    // If arriving with a query in the URL, automatically activate the Results tab
    if (initialQuery && recentTab) {
      recentTab.textContent = "Results";
      activateTab(recentTab, false);
    }
  }

  initTabs();
  initWorker();
});
