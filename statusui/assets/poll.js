// Generic statusui HTMX poll helper: ETag/304 dedup, server-clock ages,
// checked-at clock, and stall banner.
(function () {
  "use strict";
  if (window.statusuiPoll) return;
  window.statusuiPoll = true;

  const [MINUTE, HOUR, DAY, TICK_MS, CLOCK_STEP_MS, NOT_MODIFIED] = [60, 3600, 86400, 15000, 1000, 304];
  const byId = (id) => document.getElementById(id);
  const pathOf = (v) => {
    if (!v) return null;
    try { return new URL(v, window.location.href).pathname; } catch (_) { return v; }
  };
  const statusPath = () => {
    const r = byId("status");
    return r ? pathOf(r.getAttribute("hx-get")) : null;
  };
  const isStatusPoll = (e) => {
    const target = statusPath();
    if (!target) return false;
    const d = e.detail || {};
    return pathOf((d.requestConfig || d).path) === target || pathOf((d.pathInfo || {}).requestPath) === target;
  };
  const shownVersion = () => {
    const b = byId("status-body");
    return b ? b.getAttribute("data-version") : null;
  };

  let checkedAt = Date.now();
  let serverOffset = null;
  let clockSample = null;

  function ageText(ms) {
    const s = Math.max(0, ms) / 1000;
    if (s < MINUTE) return "just now";
    if (s < HOUR) return Math.floor(s / MINUTE) + "m ago";
    if (s < DAY) return Math.floor(s / HOUR) + "h " + Math.floor((s % HOUR) / MINUTE) + "m ago";
    return Math.floor(s / DAY) + "d ago";
  }

  function serverNow() {
    if (serverOffset === null) {
      const b = byId("status-body");
      const unix = b ? parseInt(b.getAttribute("data-server-now"), 10) : NaN;
      if (!isNaN(unix) && unix > 0) {
        const now = Date.now();
        serverOffset = unix * 1000 - now;
        clockSample = { wall: now, perf: performance.now() };
      }
    }
    return Date.now() + (serverOffset === null ? 0 : serverOffset);
  }

  function readServerClock(xhr) {
    const header = xhr ? xhr.getResponseHeader("Date") : null;
    const stamped = header ? Date.parse(header) : NaN;
    if (isNaN(stamped)) return;
    const received = Date.now(), perf = performance.now();
    const candidate = stamped + 500 - received;
    const stepped = clockSample !== null &&
      Math.abs(received - clockSample.wall - (perf - clockSample.perf)) >= CLOCK_STEP_MS;
    serverOffset = clockSample !== null && !stepped && serverOffset !== null
      ? Math.max(candidate, serverOffset) : candidate;
    clockSample = { wall: received, perf: perf };
  }

  function tick() {
    const now = serverNow();
    const region = byId("status");
    if (region) {
      region.querySelectorAll("[data-age-unix]").forEach((el) => {
        if (el.id === "statusui-checked") return;
        const unix = parseInt(el.getAttribute("data-age-unix"), 10);
        if (unix > 0) el.textContent = ageText(now - unix * 1000);
      });
    }
    const checked = byId("statusui-checked");
    if (checked) checked.textContent = "checked " + ageText(Date.now() - checkedAt);
  }

  const setStalled = (stalled) => { const b = byId("statusui-stalled"); if (b) b.hidden = !stalled; };

  ["htmx:responseError", "htmx:sendError", "htmx:timeout"].forEach((name) => {
    document.body.addEventListener(name, (e) => {
      if (!isStatusPoll(e)) return;
      const xhr = e.detail && e.detail.xhr;
      if (xhr && xhr.status === NOT_MODIFIED) return;
      setStalled(true);
    });
  });

  document.body.addEventListener("htmx:configRequest", (e) => {
    const version = shownVersion();
    if (isStatusPoll(e) && version) e.detail.headers["If-None-Match"] = version;
  });

  document.body.addEventListener("htmx:beforeSwap", (e) => {
    if (!isStatusPoll(e) || !e.detail || !e.detail.xhr) return;
    const { xhr } = e.detail;
    readServerClock(xhr);
    const etag = xhr.getResponseHeader("ETag");
    if (xhr.status === NOT_MODIFIED || (etag !== null && etag === shownVersion())) e.detail.shouldSwap = false;
  });

  document.body.addEventListener("htmx:afterSwap", (e) => { if (isStatusPoll(e)) tick(); });

  document.body.addEventListener("htmx:afterRequest", (e) => {
    if (!isStatusPoll(e)) return;
    const d = e.detail || {}, status = d.xhr ? d.xhr.status : 0;
    if (!(d.successful || (status >= 200 && status < 400))) return;
    setStalled(false);
    readServerClock(d.xhr);
    checkedAt = Date.now();
    tick();
  });

  document.addEventListener("DOMContentLoaded", tick);
  document.addEventListener("visibilitychange", () => { if (!document.hidden) tick(); });
  tick();
  setInterval(tick, TICK_MS);
})();
