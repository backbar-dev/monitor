// The app's behaviour. Alpine's CSP build cannot evaluate expressions written
// in the HTML, so every component is defined here with Alpine.data and the
// templates refer to it by name (x-data="counter"). Attributes may name a
// property or call a method, nothing more.
document.addEventListener("alpine:init", () => {
  // Tab can stop with only part of a horizontal menu item visible.
  Alpine.data("monitorNav", () => ({
    reveal(event) {
      const link = event.target;
      if (link.matches("a:focus-visible") && this.$el.scrollWidth > this.$el.clientWidth) {
        link.scrollIntoView({ inline: "nearest", block: "nearest", behavior: "instant" });
      }
    },
  }));

  // The masthead menu on narrow screens.
  Alpine.data("menu", () => ({
    open: false,
    toggle() { this.open = !this.open; },
    get expanded() { return this.open ? "true" : "false"; },
    get menuClass() { return this.open ? "is-open" : ""; },
  }));

  // Characters left in a text box. The limit comes from data-max on the
  // component's own element, read once in init: inside a getter, $el is the
  // element doing the reading, not the component.
  Alpine.data("counter", () => ({
    text: "",
    max: 0,
    init() {
      this.max = Number(this.$el.dataset.max) || 0;
      // Keep what the page was rendered with, such as a refused form shown
      // again: x-model would otherwise replace it with the empty default.
      const box = this.$el.querySelector("textarea, input[type=text]");
      if (box) { this.text = box.value; }
    },
    // Characters as the server counts them (Unicode code points), so an emoji
    // counts once, not twice. The server decides; this only informs.
    get remaining() {
      const left = this.max - Array.from(this.text).length;
      if (left < 0) {
        return -left === 1 ? "1 character over the limit" : -left + " characters over the limit";
      }
      return left === 1 ? "1 character left" : left + " characters left";
    },
    clear(event) {
      if (event.detail && event.detail.successful) { this.text = ""; }
    },
  }));

  // A dialog that asks before something that cannot be undone. A button
  // with x-on:click="ask" opens the <dialog x-ref="dialog"> inside the
  // component, and x-on:click="cancel" closes it. The confirming button is
  // an ordinary submit button in a form inside the dialog.
  Alpine.data("confirm", () => ({
    ask() { this.$refs.dialog.showModal(); },
    cancel() { this.$refs.dialog.close(); },
  }));
});

// The opt-in live view shares a single transport across the document.
const monitorStreamPath = '/api/monitor/v1/live';
const monitorLatestPath = '/api/monitor/v1/live/snapshot';
const monitorFeeds = new WeakMap();

function monitorFeed(root, onSample, onState) {
  const doc = root.ownerDocument;
  const win = doc.defaultView;
  monitorFeeds.get(doc)?.();
  let state, source, request, retryTimer, pollTimer, expiryTimer, receiveTimer;
  let generation = 0, failures = 0, running = false, away = false, stopped = false;
  let measurement = -Infinity, expires = 0, etag = null, pollInterval = 1000;

  function report(next) {
    if (next !== state) {
      state = next;
      onState(next);
    }
  }
  function expire(mode) {
    win.clearTimeout(expiryTimer);
    const left = expires - Date.now();
    if (left <= 0) {
      report('stale');
      return;
    }
    report(mode);
    expiryTimer = win.setTimeout(() => report('stale'), left);
  }

  function accept(value, mode) {
    const stamp = value?.measured_at;
    if (typeof stamp !== 'string' ||
        !/^\d{4}-\d{2}-\d{2}T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d{1,9})?Z$/.test(stamp)) {
      throw new Error('Invalid Monitor measurement time');
    }
    const time = Date.parse(stamp);
    if (!Number.isFinite(time) || new Date(time).toISOString().slice(0, 19) !== stamp.slice(0, 19) ||
        time > Date.now() ||
        !Number.isSafeInteger(value.seq) || value.seq < 1 ||
        ![250, 500, 1000, 2000].includes(value.interval_ms) ||
        !Number.isSafeInteger(value.memory_bytes) || value.memory_bytes < 0 ||
        !(value.cpu_percent === null || Number.isFinite(value.cpu_percent) && value.cpu_percent >= 0)) {
      throw new Error('Invalid Monitor sample');
    }
    if (time < measurement) throw new Error('Out-of-order Monitor sample');
    if (time > measurement) {
      measurement = time;
      expires = time + 3001;
      pollInterval = value.interval_ms;
      onSample(value);
    }
    expire(mode);
  }

  function closeSource() {
    win.clearTimeout(receiveTimer);
    if (source) {
      source.close();
      source = null;
    }
  }

  function open() {
    if (!running) return;
    let stream;
    function failed() {
      if (!running || stream !== source) return;
      closeSource();
      win.clearTimeout(expiryTimer);
      report('disconnected');
      if (++failures <= 3) {
        retryTimer = win.setTimeout(open, 500 * 2 ** (failures - 1));
      } else {
        poll();
      }
    }
    function watch() {
      win.clearTimeout(receiveTimer);
      receiveTimer = win.setTimeout(failed, 4000);
    }
    if (!win.EventSource) { poll(); return; }
    try {
      stream = new win.EventSource(monitorStreamPath);
    } catch {
      report('disconnected');
      poll();
      return;
    }
    source = stream;
    stream.onerror = failed;
    function sample(event) {
      if (!running || source !== stream) return;
      try {
        accept(JSON.parse(event.data), 'live');
        watch();
      } catch {
        failed();
      }
    }
    stream.addEventListener('snapshot', sample);
    stream.addEventListener('change', sample);
    watch();
  }

  // poll: when streaming fails, the visible live view still needs new measurements.
  async function poll() {
    if (!running || request) return;
    const current = generation;
    const controller = new win.AbortController();
    request = controller;
    const timeout = win.setTimeout(() => controller.abort(), 3000);
    try {
      const response = await win.fetch(monitorLatestPath, {
        credentials: 'same-origin', cache: 'no-store', signal: controller.signal,
        headers: etag ? { 'If-None-Match': etag } : {},
      });
      if (!running || current !== generation) return;
      if (response.status === 304 && etag && Number.isFinite(measurement)) {
        expire('polling');
      } else {
        if (!response.ok) throw new Error('Monitor unavailable');
        const value = await response.json();
        if (!running || current !== generation) return;
        accept(value, 'polling');
        etag = response.headers.get('ETag');
      }
    } catch {
      if (running && current === generation) {
        win.clearTimeout(expiryTimer);
        report('disconnected');
      }
    } finally {
      win.clearTimeout(timeout);
      if (request === controller) request = null;
      if (running && current === generation) pollTimer = win.setTimeout(poll, pollInterval);
    }
  }

  function pause() {
    running = false;
    generation++;
    closeSource();
    win.clearTimeout(retryTimer);
    win.clearTimeout(pollTimer);
    win.clearTimeout(expiryTimer);
    if (request) request.abort();
    request = null;
  }
  function visibility() {
    if (stopped) return;
    if (doc.hidden || away) {
      pause();
      report('paused');
    } else if (!running) {
      running = true;
      failures = 0;
      report('connecting');
      open();
    }
  }
  function hide() { away = true; visibility(); }
  function show() { away = false; visibility(); }
  function stop() {
    if (stopped) return;
    stopped = true;
    pause();
    doc.removeEventListener('visibilitychange', visibility);
    win.removeEventListener('pagehide', hide);
    win.removeEventListener('pageshow', show);
    if (monitorFeeds.get(doc) === stop) monitorFeeds.delete(doc);
  }
  monitorFeeds.set(doc, stop);
  doc.addEventListener('visibilitychange', visibility);
  win.addEventListener('pagehide', hide);
  win.addEventListener('pageshow', show);
  visibility();
  return stop;
}
// Monitor's live display is opt-in. The transport owns the connection and its
// freshness states. This component only keeps and renders received observations.
document.addEventListener("alpine:init", () => {
  if (typeof monitorFeed !== "function") return;

  const limit = 60;
  const club = { id: "club_requests", label: "Successful Club GETs" };
  const process = [
    { id: "cpu_percent", label: "Monitor process CPU", unit: "%" },
    { id: "memory_bytes", label: "Go runtime memory", unit: "bytes" },
  ];
  const rate = { id: "club_gets_per_second", label: "Club rate", unit: "GETs/s" };
  const latency = { id: "club_mean_handling_ms", label: "Mean handling time", unit: "ms" };
  const span = { id: "club_window_ms", label: "Interval", unit: "ms" };
  const traffic = { id: "sse_body_bytes_per_second", label: "All live streams", unit: "B/s" };
  const columns = [club, rate, latency, span, ...process, traffic];
  const svgNS = "http://www.w3.org/2000/svg";
  const timeFormat = new Intl.DateTimeFormat("en-AU", {
    year: "numeric", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit",
    second: "2-digit", fractionalSecondDigits: 3, hourCycle: "h23", timeZone: "UTC",
  });
  const numberFormat = new Intl.NumberFormat("en-AU", { maximumFractionDigits: 3 });
  const messages = {
    connecting: "Connecting to live measurements.",
    live: "Live measurements are connected.",
    polling: "Measurements are updating by periodic refresh.",
    stale: "Live measurements are stale. Any values shown are previous measurements.",
    unavailable: "Live measurements are unavailable. Any values shown are previous measurements.",
    disconnected: "Live measurements are disconnected. Any values shown are previous measurements.",
    paused: "Live measurements are paused. Any values shown are previous measurements.",
  };

  function svg(doc, name, attributes) {
    const node = doc.createElementNS(svgNS, name);
    for (const [key, value] of Object.entries(attributes)) node.setAttribute(key, value);
    return node;
  }

  function cell(row, name, text) {
    const node = row.ownerDocument.createElement(name);
    node.textContent = text;
    row.append(node);
    return node;
  }

  function finite(value) {
    return typeof value === "number" && Number.isFinite(value) && value >= 0 ? value : null;
  }

  function observation(sample) {
    const iso = sample.measured_at;
    const time = Date.parse(iso);
    if (typeof iso !== "string" || !Number.isFinite(time)) return null;
    const count = sample[club.id];
    const values = Object.fromEntries(process.map(({ id }) => [id, finite(sample[id])]));
    values[club.id] = Number.isSafeInteger(count) ? finite(count) : null;
    const elapsed = finite(sample[span.id]);
    const perSecond = finite(sample[rate.id]);
    const valid = values[club.id] !== null && elapsed > 0 && perSecond !== null;
    values[span.id] = valid ? elapsed : null;
    values[rate.id] = valid ? perSecond : null;
    values[latency.id] = valid && perSecond > 0 ? finite(sample[latency.id]) : null;
    const bytes = sample.sse_body_bytes;
    const windowMs = finite(sample.sse_window_ms);
    const measured = Number.isSafeInteger(bytes) && bytes >= 0 && windowMs > 0;
    values[traffic.id] = measured ? finite(sample[traffic.id]) : null;
    const cost = values[traffic.id] === null ? "Stream traffic unavailable." :
      valueText(values[traffic.id]) + "\u00a0B/s across all live streams. " +
      valueText(bytes) + "\u00a0bytes written over " + valueText(windowMs) + "\u00a0ms.";
    return { iso, time, values, cost };
  }

  function valueText(n) {
    return n === null ? "Unavailable" : numberFormat.format(n);
  }

  function handlingText(values) {
    if (values[rate.id] === 0) return "No requests";
    const ms = values[latency.id];
    if (ms === null) return "Unavailable";
    return ms > 0 && ms < 0.001 ? "<0.001" : valueText(ms);
  }

  function windowText(values) {
    if (values[club.id] === null) return "Club measurements unavailable.";
    if (values[rate.id] === null) return "Waiting for a complete interval.";
    const prefix = valueText(values[rate.id]) + "\u00a0GETs/s over " + valueText(values[span.id]) + "\u00a0ms. ";
    if (values[rate.id] === 0) return prefix + "No requests to time.";
    if (values[latency.id] === null) return prefix + "Handling time unavailable.";
    return prefix + "Mean handling time " + handlingText(values) + "\u00a0ms.";
  }

  function formatTime(ms) {
    return timeFormat.format(ms);
  }

  function makePlot(doc, column, observations) {
    const figure = doc.createElement("figure");
    figure.className = "monitor-feed-chart";
    figure.dataset.monitorMetric = column.id;
    const heading = doc.createElement("h4");
    heading.className = "chart-title";
    heading.textContent = column.label;
    figure.append(heading);

    const plot = svg(doc, "svg", { class: "chart-svg", viewBox: "0 0 320 80", preserveAspectRatio: "none" });
    plot.append(svg(doc, "line", { class: "chart-axis", x1: 6, x2: 314, y1: 74, y2: 74 }));
    const oldest = observations[0].time;
    const newest = observations.at(-1).time;
    const values = observations.map(entry => entry.values[column.id]);
    const top = Math.max(1, ...values);
    for (const [i, value] of values.entries()) {
      if (value === null) continue;
      // Discrete marks avoid implying that a value was measured in a gap.
      const time = observations[i].time;
      const x = newest === oldest ? 314 : 6 + (time - oldest) / (newest - oldest) * 308;
      plot.append(svg(doc, "circle", {
        class: "monitor-feed-point", cx: x, cy: 74 - 68 * value / top, r: 3,
        "data-measured-at": observations[i].iso,
      }));
    }
    figure.append(plot);

    const caption = doc.createElement("figcaption");
    const value = values.at(-1);
    const time = formatTime(newest);
    const unit = column.unit ? (column === rate ? "\u00a0" : " ") + column.unit : "";
    const latest = value === null
      ? "Unavailable at " + time + " UTC."
      : valueText(value) + unit + " at " + time + " UTC.";
    // At large text sizes the scale can wrap before its upper bound.
    const scaleStart = column === rate ? " Scale 0–\u200b" : " Scale 0–";
    caption.textContent = latest + scaleStart + valueText(top) + unit + ".";
    figure.append(caption);
    return figure;
  }

  function render(root, observations) {
    const history = root.querySelector("[data-monitor-feed-history]");
    const charts = root.querySelector("[data-monitor-feed-charts]");
    const clubPlot = root.querySelector("[data-monitor-feed-club-plot]");
    const headings = root.querySelector("[data-monitor-feed-columns]");
    const body = root.querySelector("[data-monitor-feed-rows]");
    const doc = root.ownerDocument;
    if (headings.children.length === 1) {
      for (const { label, unit } of columns) {
        cell(headings, "th", unit ? label + " (" + unit + ")" : label).scope = "col";
      }
    }

    const entry = observations.at(-1);
    const row = doc.createElement("tr");
    const timestamp = doc.createElement("time");
    timestamp.dateTime = entry.iso;
    timestamp.textContent = formatTime(entry.time);
    const clock = cell(row, "th", "");
    clock.scope = "row";
    clock.append(timestamp);
    for (const { id } of columns) {
      const text = id === latency.id ? handlingText(entry.values) : valueText(entry.values[id]);
      cell(row, "td", text).dataset.monitorMetric = id;
    }
    body.prepend(row);
    if (body.children.length > limit) body.lastElementChild.remove();

    root.querySelector("[data-sse-cost]").textContent = entry.cost;
    root.querySelector("[data-club-window]").textContent = windowText(entry.values);
    clubPlot.replaceChildren(makePlot(doc, club, observations), makePlot(doc, rate, observations));
    charts.replaceChildren(...process.map(column => makePlot(doc, column, observations)));
    history.hidden = false;
  }

  Alpine.data("monitorChart", () => {
    let root;
    let active = false;
    let generation = 0;
    let stop;
    const observations = [];
    let summary;

    function show(state) {
      const status = root.querySelector("[data-monitor-feed-status]");
      const message = messages[state] || messages.unavailable;
      if (status.textContent !== message) status.textContent = message;
    }

    function reset() {
      active = false;
      generation++;
      if (stop) stop();
      stop = undefined;
    }

    return {
      init() {
        root = this.$el;
        const pageURL = new URL(root.ownerDocument.URL);
        const loopback = ["localhost", "127.0.0.1", "[::1]"].includes(pageURL.hostname);
        if (!loopback || pageURL.searchParams.get("live") !== "1") return;
        summary = root.hasAttribute("data-apps-summary");
        root.hidden = false;
        this.toggle();
        // Reserve the readings before the browser scrolls to this local fragment.
        if (summary && pageURL.hash === "#apps-live-title") {
          root.querySelector("time").textContent = "Unavailable";
          root.querySelector("[data-club-window]").textContent = "Club measurements unavailable.";
          root.querySelector("[data-sse-cost]").textContent = "Stream traffic unavailable.";
          root.querySelector("[data-monitor-feed-history]").hidden = false;
          root.scrollIntoView({ block: "start" });
        }
      },
      toggle() {
        const button = root.querySelector("[data-monitor-feed-toggle]");
        if (active) {
          reset();
          button.textContent = "Start live measurements";
          observations.length = 0;
          root.querySelector("[data-monitor-feed-history]").hidden = true;
          if (summary) {
            const clock = root.querySelector("time");
            clock.removeAttribute("datetime");
            clock.textContent = "";
          } else {
            root.querySelector("[data-monitor-feed-rows]").replaceChildren();
            root.querySelector("[data-monitor-feed-charts]").replaceChildren();
            root.querySelector("[data-monitor-feed-club-plot]").replaceChildren();
          }
          root.querySelector("[data-sse-cost]").textContent = "";
          root.querySelector("[data-club-window]").textContent = "";
          root.querySelector("[data-monitor-feed-status]").textContent = "Live measurements are off.";
          return;
        }

        active = true;
        const run = ++generation;
        button.textContent = "Stop live measurements";
        show("connecting");
        stop = monitorFeed(root, sample => {
          if (run !== generation) return;
          const next = observation(sample);
          if (!next || (observations.length && next.time <= observations.at(-1).time)) return;
          if (summary) {
            const clock = root.querySelector("time");
            clock.dateTime = next.iso;
            clock.textContent = formatTime(next.time) + " UTC";
            root.querySelector("[data-club-window]").textContent = windowText(next.values);
            root.querySelector("[data-sse-cost]").textContent = next.cost;
            root.querySelector("[data-monitor-feed-history]").hidden = false;
            return;
          }
          observations.push(next);
          if (observations.length > limit) observations.shift();
          render(root, observations);
        }, state => {
          if (run === generation) show(state);
        });
      },
      destroy() {
        reset();
      },
    };
  });
});

// Keep the collector view independent of the optional, faster live feed.
// ux.js suppresses this htmx poll while hidden and requests it on return.
document.addEventListener("DOMContentLoaded", () => {
  const poll = document.getElementById("snapshot-poll");
  if (!poll) return;
  const problem = document.getElementById("refresh-problem");
  const parts = root => [...root.querySelectorAll("[data-snapshot-part]")];
  let [readings] = parts(document);
  let base, since, timer;

  function tick() {
    clearTimeout(timer);
    const age = readings.querySelector("[data-age]");
    if (!age || document.hidden) return;
    const seconds = base + Math.floor((performance.now() - since) / 1000);
    age.textContent = String(seconds);
    if (seconds > Number(readings.dataset.limit)) {
      const changes = document.getElementById("changes");
      const title = document.getElementById("change-title");
      if (changes.contains(document.activeElement) && !title.contains(document.activeElement)) {
        title.focus({ preventScroll: true });
      }
      const note = document.createElement("p");
      note.textContent = "The snapshot is stale. Current changes are unknown.";
      while (title.nextSibling) title.nextSibling.remove();
      changes.append(note);
      readings.querySelector(".bb-statusbar span").textContent = "Snapshot stale";
      readings.dataset.fresh = "stale";
      return;
    }
    timer = setTimeout(tick, 1000);
  }

  function startAge() {
    const label = readings.querySelector("[data-age-label]");
    if (label) label.textContent = "Sample age";
    base = Number(readings.querySelector("[data-age]")?.textContent);
    since = performance.now();
    tick();
  }

  function update(html) {
    // Parse the normal public GET inertly. Never replace the document,
    // global navigation, poll timer or streaming chart.
    const fragment = document.createElement("template");
    fragment.innerHTML = html;
    const incoming = parts(fragment.content);
    const current = parts(document);
    const next = fragment.content.querySelector("#snapshot-poll");
    if (!next || incoming.length !== 2 ||
        incoming.some((part, i) => part.dataset.snapshotPart !== current[i].dataset.snapshotPart) ||
        !incoming[0].querySelector("#changes")) return false;

    const active = document.activeElement;
    const top = active.getBoundingClientRect().top;
    const keepPosition = active !== document.body && top >= 0 && top < innerHeight && scrollY > 0;
    let focus = active;
    for (const [i, part] of current.entries()) {
      const replacement = incoming[i];
      // Retain copy-link handlers and the reader's disclosure choices.
      for (const heading of part.querySelectorAll("h2[id],h3[id]")) {
        const match = replacement.querySelector("#" + CSS.escape(heading.id));
        if (match) match.replaceWith(heading);
      }
      for (const item of part.querySelectorAll("details[open]")) {
        const name = item.querySelector("summary").textContent;
        for (const summary of replacement.querySelectorAll("summary")) {
          if (summary.textContent === name) summary.parentNode.open = true;
        }
      }
      if (part.contains(active)) {
        focus = [...replacement.querySelectorAll("a,summary,[tabindex]")].find(node =>
          active.id ? active.id === node.id :
            active.tagName === node.tagName && active.getAttribute("href") === node.getAttribute("href") &&
            active.textContent === node.textContent);
      }
      part.replaceWith(replacement);
    }
    readings = incoming[0];
    problem.hidden = true;
    startAge();
    if (!focus || !focus.isConnected) focus = document.getElementById("change-title");
    if (focus !== document.activeElement) focus.focus({ preventScroll: true });
    if (keepPosition) {
      window.scrollBy({ top: focus.getBoundingClientRect().top - top, behavior: "instant" });
    }
    if (next.getAttribute("hx-trigger") !== poll.getAttribute("hx-trigger")) {
      poll.setAttribute("hx-trigger", next.getAttribute("hx-trigger"));
      window.htmx.process(poll);
    }
    return true;
  }

  poll.addEventListener("htmx:beforeSwap", event => {
    event.detail.shouldSwap = false;
    const xhr = event.detail.xhr;
    if (document.hidden) return;
    if (xhr.status !== 200 || !update(xhr.responseText)) problem.hidden = false;
  });
  poll.addEventListener("htmx:afterRequest", event => {
    // A network error or timeout has no response and htmx leaves failed unset.
    if (event.detail.xhr.status !== 200) problem.hidden = false;
  });
  document.addEventListener("visibilitychange", tick);
  window.addEventListener("pageshow", tick);
  startAge();
});
