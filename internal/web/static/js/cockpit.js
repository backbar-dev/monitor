(() => {
  "use strict";

  const $ = (s) => document.querySelector(s),
    pages = ["Overview", "Traffic", "Access", "Ubuntu", "Backbar", "Apps"];
  const esc = (x) =>
    String(x ?? "—")
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;");
  const num = (x, n = 0) =>
    Number.isFinite(x)
      ? x.toLocaleString("en-US", { maximumFractionDigits: n })
      : "—";
  const val = (x) => x?.value,
    pct = (x) => (x == null ? "—" : num(x * 100, 1) + "%"),
    time = (t) => new Date(t).toISOString().slice(11, 19),
    date = (t) =>
      t
        ? new Date(t).toISOString().slice(5, 16).replace("T", " ") + " UTC"
        : "—";
  let data,
    staleAt,
    stream,
    paused = false,
    samples = [],
    period = "24h",
    hours = 6,
    signal = "CPU",
    page,
    serial = 0;
  function eventDetails(event) {
    const reason =
      event?.outcome === "recorded" && event.evidence?.kind === "job record"
        ? event.reason
        : null;
    return date(event?.at) + (reason ? "<br>" + esc(reason) : "");
  }
  function deploymentOutcome(outcome, version, reason) {
    if (outcome === "the deploy did not finish" ||
        (outcome === "failed" && reason === "The new release went live, but a step of the deploy failed."))
      return '<span class="deployment-failed">Deployment failed</span><br><small>The server switched to the new release, but the deployment stopped before it was complete. Some or all apps may still run the version before it.</small>';
    if (outcome === "rolled back, probes failed" ||
        (outcome === "rolled back" && reason === "The previous release was restored, but a site did not answer its checks then either."))
      return '<span class="deployment-failed">Checks failed after rollback</span>';
    if (["0.4.1", "v0.4.1"].includes(version)) {
      if (outcome === "live, probes passed")
        return "Sites answered. The release is unconfirmed.";
      if (outcome === "succeeded") return "Release unconfirmed";
    }
    return esc(outcome);
  }
  const row = (a, b) =>
    `<div class="row"><span>${a}</span><strong>${b}</strong></div>`;
  const link = (href, label) => `<a href="${href}">${label}</a>`;
  const card = (n, content, cls = "") =>
    `<section class="bb-panel s${n} ${cls}">${content}</section>`;
  const subjects = {
    "CPU busy": "cpu",
    "Web requests": "traffic",
    Containers: "box",
    "Available memory": "memory",
    "RAM available": "memory",
    "Swap used": "disk",
    "Disk free": "disk",
    "Storage used": "disk",
    "systemd timers": "timer",
  };
  const metric = (a, b, c = "") =>
    `<div class="label bb-helm-heading">${subjects[a] ? icon(subjects[a]) : ""}${a}</div><div class="value bb-value">${b}</div><div class="sub">${c}</div>`;
  const bar = (x) =>
    !Number.isFinite(x)
      ? ""
      : `<progress aria-hidden="true" class="bb-helm-capacity" max="1" value="${Math.max(0, Math.min(1, x))}"></progress>`;
  const choice = (items, key, active) =>
    `<div class="options">${items.map((x) => `<button data-set="${key}" aria-pressed="${x === active}">${x}</button>`).join("")}</div>`;
  const heading = (title, sub, controls = "") => ({ title, sub, controls });
  let uid = 0;
  function plot(
    pts,
    unit = "",
    color = "var(--mint)",
    live = false,
    bars = false,
  ) {
    const valid = pts.filter((p) => Number.isFinite(p[1]));
    if (!valid.length) return "<p>Waiting for measurements…</p>";
    const max = Math.max(...valid.map((p) => p[1])) || 1,
      w = 600,
      id = "g" + uid++;
    const step = w / (bars ? pts.length : Math.max(1, pts.length - 1)),
      labels = (t) => (live ? time(t * 1000) : date(t * 1000).slice(0, -4));
    let paths = "",
      line = "",
      start,
      end;
    function flush() {
      if (line)
        paths += `<path fill="url(#${id})" d="${line} L${end} 100 H${start} Z"/><path d="${line}" stroke="currentColor" stroke-width="2" fill="none" vector-effect="non-scaling-stroke"/>`;
      line = "";
    }
    let hits = "";
    pts.forEach(([t, v], i) => {
      let x = i * step,
        y = 100 - (v / max) * 94;
      if (v == null) flush();
      else if (bars)
        paths += `<rect x="${x + 2}" y="${y}" width="${step - 4}" height="${Math.max(1, 100 - y)}" rx="2" fill="currentColor"/>`;
      else {
        if (!line) start = x;
        end = x;
        line += (line ? " L" : "M") + x + " " + y;
        if (i === pts.length - 1 || pts[i + 1][1] == null)
          paths += `<circle cx="${x}" cy="${y}" r="3" fill="currentColor"/>`;
      }
      hits += `<rect x="${x - (bars ? 0 : step / 2)}" width="${step}" height="100" fill="transparent"><title>${labels(t)} UTC · ${v == null ? "No sample" : num(v, 3) + unit}</title></rect>`;
    });
    flush();
    return `<div class="plot ${color === "var(--gold)" ? "gold" : color === "var(--blue)" ? "blue" : ""}"><small>Peak ${num(max, 3)}${unit}</small><svg viewBox="0 0 600 100" preserveAspectRatio="none" role="img" aria-label="Peak ${num(max, 3)}${unit}, ${valid.length} readings"><defs><linearGradient id="${id}" x2="0" y2="1"><stop stop-color="currentColor" stop-opacity=".35"/><stop offset="1" stop-color="currentColor" stop-opacity=".02"/></linearGradient></defs><path stroke="#354853" stroke-width=".65" d="M0 6H600M0 37H600M0 68H600M0 100H600"/>${paths}${hits}</svg><small><span>${labels(pts[0][0])}</span><span>${labels(pts.at(-1)[0])} UTC</span></small></div>`;
  }
  function pulse() {
    const el = $("#pulse");
    if (!el) return;
    const [field, div, unit] = {
      CPU: ["cpu_percent", 1, "%"],
      Memory: ["memory_bytes", 1048576, " MiB"],
      Stream: ["sse_body_bytes_per_second", 1, " B/s"],
    }[signal];
    const points = samples.map((x) => [
      Date.parse(x.measured_at) / 1000,
      Number.isFinite(x[field]) ? x[field] / div : null,
    ]);
    const value = points.at(-1)?.[1];
    el.innerHTML =
      metric(
        "Monitor process · " + signal,
        value == null ? "—" : num(value, signal === "CPU" ? 3 : 2) + unit,
        signal === "Stream"
          ? "Event stream payload only"
          : "One reading per second · last minute",
      ) + plot(points, unit, "var(--mint)", true);
  }
  const icon = (name) =>
    document
      .querySelector("#symbols")
      .content.querySelector('[data-symbol="' + name + '"]').innerHTML;
  const title = (key, label) =>
    '<h2 class="bb-helm-heading">' + icon(key) + label + "</h2>";
  const fact = (name, value, note = "") =>
    '<div class="bb-helm-fact"><span>' +
    name +
    "</span><strong>" +
    value +
    "</strong>" +
    (note ? "<small>" + note + "</small>" : "") +
    "</div>";
  // These host readings have their own sampling times. Keep them separate
  // from dated access reports and the selected web traffic interval.
  function hostReading(name, reading, unit = "") {
    if (reading?.status !== "measured" || !Number.isFinite(reading.value))
      return fact(
        name,
        reading?.status === "not measured" ? "Not measured" : "Unavailable",
      );
    const at = Date.parse(reading.measured_at);
    const interval = reading.window_seconds;
    const notes = [];
    if (Number.isFinite(interval) && interval > 0)
      notes.push(num(interval) + " s average");
    if (Number.isFinite(at)) notes.push(date(reading.measured_at));
    return fact(
      name,
      num(reading.value, unit ? 3 : 0) + unit,
      notes.join(" · "),
    );
  }
  const sshReadings = (s) =>
    hostReading("Active SSH bans", s.ssh_banned_now) +
    hostReading("SSH bans since Fail2ban started", s.ssh_banned_total);
  const bandwidth = (s) =>
    card(
      6,
      title("traffic", "Host bandwidth") +
        hostReading("Received", s.network_received_kib_per_second, " KiB/s") +
        hostReading("Sent", s.network_sent_kib_per_second, " KiB/s") +
        hostReading("Received since startup", s.network_received_gib, " GiB") +
        hostReading("Sent since startup", s.network_sent_gib, " GiB") +
        '<p class="note">The web traffic interval does not change these server readings.</p>' +
        link("#overview", "Monitor’s live signal"),
    );
  const share = (have, total) =>
    '<span class="bb-ins"><span aria-hidden="true" class="bb-share" data-have="' +
    have +
    '">' +
    "<i></i>".repeat(total) +
    '</span><span class="bb-ins-word">' +
    have +
    " / " +
    total +
    " passed</span></span>";
  function serviceTitle(a) {
    const name = esc(a.title || a.name);
    return /^[a-z][a-z0-9-]{0,39}$/.test(a.name || "")
      ? link("/services/" + a.name + "/", name)
      : name;
  }
  // Use the same order as inventory.go. The service page has the full ID.
  function imageRow(a) {
    const image = a.image, version = a.version;
    if (image?.version) return row("Version", esc(image.version));
    if (version?.revision) return row("Revision", esc(version.revision));
    if (version?.status === "withheld") return row("Revision", "Withheld");
    if (image?.commit) return row("Revision", esc(image.commit.slice(0, 12)));
    if (image?.digest) return row("Digest", esc(image.digest.slice(0, 19)));
    return version?.image ? row("Image", esc(version.image)) : "";
  }
  function serviceDetails(a) {
    const limit = val(a.limits?.memory_mib);
    return (
      "<details><summary>Service details · " +
      esc(a.title) +
      "</summary>" +
      row("State", esc(a.status)) +
      row(
        "Containers running",
        num(a.containers_running) + " of " + num(a.containers_total),
      ) +
      row("Memory limit", limit == null ? "Unavailable" : num(limit) + " MiB") +
      row("Process limit", num(val(a.limits?.pids))) +
      (a.version?.image && (a.image?.version || a.version.revision)
        ? row("Image", esc(a.version.image))
        : "") +
      row("Last seen", date(a.last_seen)) +
      "</details>"
    );
  }
  function workloads(apps) {
    const ordered = [...apps].sort(
      (a, b) => (val(b.memory_mib) ?? -1) - (val(a.memory_mib) ?? -1),
    );
    const cards = ordered
      .map((a) => {
        const used = val(a.memory_mib),
          limit = val(a.limits?.memory_mib);
        return card(
          4,
          title("box", serviceTitle(a)) +
            imageRow(a) +
            fact(
              "Memory",
              used == null ? "Unavailable" : num(used, 1) + " MiB",
              limit == null ? "Limit unknown" : "Limit " + num(limit) + " MiB",
            ) +
            bar(used != null && limit > 0 ? used / limit : null) +
            row("Restarts", num(val(a.restarts))) +
            row(
              "Out-of-memory kills",
              Number.isFinite(val(a.oom_kills))
                ? num(val(a.oom_kills))
                : "Unavailable",
            ) +
            serviceDetails(a),
        );
      })
      .join("");
    return (
      cards +
      card(
        4,
        title("server", "Scope") +
          "<p>Containers with measured memory appear first. This view excludes host processes. Counters can reset when a container is replaced.</p>" +
          link("#ubuntu/systemd", "Host services"),
      )
    );
  }
  function host(s, apps, timeline, historyWindow, events) {
    const disk = s.disks?.[0],
      free =
        val(disk?.total_gib) != null && val(disk?.used_gib) != null
          ? val(disk.total_gib) - val(disk.used_gib)
          : null;
    const points = historyWindow?.series?.cpu_busy_share?.points || [];
    const peak = points
      .filter(([, v]) => Number.isFinite(v))
      .sort((a, b) => b[1] - a[1] || b[0] - a[0])[0];
    const around = peak
      ? timeline.events
          .filter((e) => Math.abs(Date.parse(e.at) / 1000 - peak[0]) <= 900)
          .sort(
            (a, b) =>
              Math.abs(Date.parse(a.at) / 1000 - peak[0]) -
              Math.abs(Date.parse(b.at) / 1000 - peak[0]),
          )
      : [];
    const config =
      data.configuration?.results?.filter((r) => r.id.endsWith(".timer")) || [];

    const measured = apps
      .filter((a) => val(a.memory_mib) != null)
      .sort((a, b) => val(b.memory_mib) - val(a.memory_mib));
    const top = measured[0];
    const job = timeline.events.find((e) => e.kind === "security updates");
    return (
      card(
        3,
        metric(
          "CPU busy",
          pct(val(s.cpu_busy_share)),
          num(val(s.cpu_cores)) + " vCPU · load " + num(val(s.load_1m), 2),
        ) + bar(val(s.cpu_busy_share)),
      ) +
      card(
        3,
        metric(
          "RAM available",
          num(val(s.memory_available_mib)) + " <small>MiB</small>",
          "Of " + num(val(s.memory_total_mib)) + " MiB",
        ) +
          bar(
            val(s.memory_available_mib) != null && val(s.memory_total_mib) > 0
              ? val(s.memory_available_mib) / val(s.memory_total_mib)
              : null,
          ),
      ) +
      card(
        3,
        metric(
          "Disk free",
          num(free, 1) + " <small>GiB</small>",
          pct(val(disk?.inodes_used_share)) + " of inodes used",
        ) +
          bar(val(disk?.used_share) != null ? 1 - val(disk.used_share) : null),
      ) +
      card(
        3,
        metric(
          "Swap used",
          num(val(s.swap_used_mib), 1) + " <small>MiB</small>",
          "Of " + num(val(s.swap_total_mib)) + " MiB",
        ) +
          bar(
            val(s.swap_used_mib) != null && val(s.swap_total_mib) > 0
              ? val(s.swap_used_mib) / val(s.swap_total_mib)
              : null,
          ),
      ) +
      card(
        6,
        title("activity", "Busiest CPU interval · 24 hours") +
          (peak
            ? "<p>" +
              pct(peak[1]) +
              " busy · " +
              date(peak[0] * 1000) +
              " · five-minute average</p>" +
              plot(
                points.map(([t, v]) => [t, v == null ? null : v * 100]),
                "%",
                "var(--mint)",
              )
            : "<p>No CPU history available.</p>"),
      ) +
      card(
        6,
        title("history", "Activity near that peak") +
          (peak
            ? "<p>Within 15 minutes either side · nearest first</p>" +
              (around.length
                ? events(around.slice(0, 3))
                : "<p>No events recorded in this window.</p>")
            : "<p>No interval to compare.</p>") +
          link("#backbar/activity", "Full activity history"),
      ) +
      card(
        4,
        title("server", "Host services") +
          hostReading("Failed units", s.failed_units) +
          fact(
            "Timer checks",
            config.length
              ? config.filter((r) => r.result === "pass").length +
                  " / " +
                  config.length
              : "—",
            "Passed at " + date(data.configuration?.completed),
          ) +
          link("#ubuntu/systemd", "Inspect systemd") +
          link("/system/#jobs", "Scheduled jobs and failed units"),
      ) +
      card(
        4,
        title("box", "Largest measured container") +
          (top
            ? fact(
                esc(top.title),
                num(val(top.memory_mib), 1) + " MiB",
                measured.length +
                  " of " +
                  apps.length +
                  " services reported memory",
              )
            : "<p>No container readings.</p>") +
          link("#ubuntu/workloads", "Compare workloads"),
      ) +
      card(
        4,
        title("wrench", "Updates") +
          fact("Last update job", esc(job?.outcome), eventDetails(job)) +
          link("#ubuntu/updates", "Update schedules") +
          link("/system/", "Kernel and restart requirements"),
      )
    );
  }
  // A run link names one dated report, even after a newer result arrives.
  function reportPath(suite, id) {
    if (!/^[a-z0-9-]{1,40}$/.test(suite || "") ||
        !/^[a-z0-9-]{1,40}-\d{4}-\d{2}-\d{2}T\d{2}-\d{2}-\d{2}Z-[0-9a-f]{6}$/.test(id || ""))
      return "";
    return "/assurance/" + suite + "/" + id + "/";
  }
  function suiteTitle(a) {
    return a.suite === "conformance" ? "Server configuration" : esc(a.title || a.suite);
  }
  function runRow(suite, r) {
    const path = reportPath(suite, r.run_id);
    const stamp = r.completed ? date(r.completed) : esc(r.run_id);
    return row(
      path ? link(path, stamp) : stamp,
      esc(r.outcome) + (r.counts ? " · " + num(r.counts.pass) + " passed" : ""),
    );
  }
  function ubuntuPanels(data, section) {
    const suites = data.assurance.suites;
    const suite = (id) => suites.find((a) => a.suite === id);
    const config = suite("conformance");
    const checks = data.configuration?.results || [];
    const timers = checks.filter((r) => r.id.endsWith(".timer"));
    const passed = timers.filter((r) => r.result === "pass").length;
    const report = config?.last_success;
    const checked = report
      ? date(report.completed) + " · " + esc(config.state)
      : "No report available";
    const jobs = data.timeline?.events || [];
    const latest = (kind) => jobs.find((e) => e.kind === kind);
    const summary = (kind) => {
      const job = latest(kind);
      return job
        ? row(
            esc(kind) + "<br><small>" + eventDetails(job) + "</small>",
            esc(job.outcome),
          )
        : row(esc(kind), "No record");
    };
    const timerRow = (r) => row(esc(r.id), esc(r.result));
    const result = (name) => timers.find((r) => r.id === name + ".timer");
    const schedule = (names) =>
      names.map(result).filter(Boolean).map(timerRow).join("");
    const more = report
      ? link("#ubuntu/checks", "Full configuration report")
      : "";
    if (section === "checks") {
      const run = data.configuration;
      const path = reportPath(run?.suite, run?.run_id);
      // The reader uses the original occurrence, including repeated rule IDs.
      const resultRows = checks
        .map((check, index) => ({ check, rule: index + 1 }))
        .sort((a, b) => Number(a.check.result === "pass") - Number(b.check.result === "pass"));
      return (
        card(
          6,
          title("shield-check", "Configuration report") +
            (run
              ? "<p>" +
                esc(run.run_id) +
                "</p>" +
                fact("Completed", date(run.completed), esc(config?.state)) +
                row("Passed", num(run.counts.pass)) +
                row("Failed", num(run.counts.fail)) +
                row("Errors", num(run.counts.error)) +
                (path ? link(path, "Open this report") : "")
              : "<p>No configuration report published.</p>") +
            link("/assurance/", "All audit reports"),
        ) +
        card(
          6,
          title("history", "Check history") +
            suites
              .map(
                (a) =>
                  "<details><summary>" +
                  suiteTitle(a) + " · " + esc(a.state) +
                  "</summary>" +
                  ((a.runs || []).map((r) => runRow(a.suite, r)).join("") ||
                    "<p>" + esc(a.reason || "No recorded runs.") + "</p>") +
                  "</details>",
              )
              .join(""),
        ) +
        (checks.length
          ? card(
              12,
              title("server", "Individual checks") +
                resultRows
                  .map(({ check, rule }) => {
                    const label = esc(check.title || check.id);
                    return row(
                      (path ? link(path + "?rule=" + rule, label) : label) +
                        (check.title ? "<br><small>" + esc(check.id) + "</small>" : ""),
                      esc(check.result),
                    );
                  })
                  .join(""),
            )
          : "")
      );
    }
    if (section === "updates") {
      const changes = jobs
        .filter((e) =>
          ["security updates", "host maintenance"].includes(e.kind),
        )
        .slice(0, 4);
      return (
        card(
          6,
          title("server", "Ubuntu and kernel") +
            link("/system/", "Compare kernels and check the restart policy"),
        ) +
        card(
          6,
          title("history", "Maintenance history") +
            (changes.length
              ? changes
                  .map((e) => fact(esc(e.kind), esc(e.outcome), eventDetails(e)))
                  .join("")
              : "<p>No recorded maintenance.</p>") +
            link("/updates/", "Review package and app changes"),
        ) +
        card(
          6,
          title("box", "Packages") +
            link("/packages/", "Installed versions and pending updates"),
        ) +
        card(
          6,
          title("timer", "Update schedules") +
            "<p>" +
            checked +
            "</p>" +
            schedule(["apt-daily-upgrade", "pending-security-updates"]) +
            more,
        )
      );
    }
    if (section === "hardening") {
      return (
        card(
          6,
          title("shield-check", "Hardening reports") +
            suites.map((a) => {
              const path = reportPath(a.suite, a.last_success?.run_id);
              const label = suiteTitle(a);
              return row(path ? link(path, label) : label, esc(a.state));
            }).join("") +
            link("/assurance/", "Browse audit reports") +
            link("/vulnerabilities/", "Review container image scans"),
        ) +
        card(
          6,
          title("server", "Fail2ban") +
            sshReadings(data.summary) +
            (Number.isSafeInteger(data.access?.counts.ssh_bans)
              ? fact(
                  "Recorded SSH bans",
                  num(data.access.counts.ssh_bans),
                  esc(data.access.day) + " UTC",
                )
              : "<p>No dated ban report available.</p>") +
            link("#access", "Access decisions"),
        ) +
        card(
          6,
          "<h2>Update history</h2>" +
            summary("security updates") +
            summary("host maintenance") +
            link("/updates/", "Review updates and restarts"),
        ) +
        card(
          6,
          "<h2>Scheduled checks</h2><p>" +
            checked +
            "</p>" +
            schedule([
              "apt-daily-upgrade",
              "pending-security-updates",
              "dailyaidecheck",
            ]) +
            '<p class="note">These results cover timer configuration. The jobs have separate outcomes.</p>' +
            more,
        )
      );
    }
    const groups = [
      [
        "Backups and recovery",
        ["backup", "backup-verify", "restore-drill", "log-export"],
      ],
      [
        "Maintenance",
        [
          "apt-daily-upgrade",
          "pending-security-updates",
          "docker-prune",
          "vps-disk-watch",
          "vps-disk-reclaim",
          "vps-earlyoom-watch",
          "vps-trim-report",
        ],
      ],
      [
        "Releases",
        [
          "auto-deploy",
          "vps-deploy-poll",
          "vps-host-apply",
          "vps-release-verify",
          "vps-image-age",
        ],
      ],
      [
        "Monitoring",
        [
          "backbar-monitor-collector",
          "vps-heartbeat",
          "vps-notify-retry",
          "vps-notify-selftest",
          "vps-job-freshness",
          "vps-container-watch",
          "vps-log-digest",
        ],
      ],
    ];
    const included = new Set(
      groups.flatMap(([, names]) => names.map((x) => x + ".timer")),
    );
    groups.push([
      "System checks",
      timers.filter((r) => !included.has(r.id)).map((r) => r.id.slice(0, -6)),
    ]);
    return (
      card(
        4,
        metric(
          "systemd timers",
          timers.length ? passed + " / " + timers.length : "—",
          "Passed schedule checks · " + checked,
        ) +
          bar(timers.length ? passed / timers.length : null) +
          more,
      ) +
      card(
        4,
        title("server", "Host services") +
          hostReading("Failed units", data.summary.failed_units) +
          link("/system/#jobs", "Inspect failed units and job outcomes"),
      ) +
      card(
        4,
        "<h2>Last recorded jobs</h2>" +
          summary("backup") +
          summary("backup check"),
      ) +
      groups
        .map(([name, names]) => {
          const items = names.map(result).filter(Boolean);
          if (!items.length) return "";
          const ok = items.filter((r) => r.result === "pass").length;
          return card(
            6,
            "<details " +
              (ok < items.length ? "open" : "") +
              "><summary>" +
              name +
              " · " +
              share(ok, items.length) +
              "</summary>" +
              items.map(timerRow).join("") +
              "</details>",
          );
        })
        .join("")
    );
  }

  function accessCards(report) {
    if (!report)
      return card(
        12,
        title("server", "Blocked access") +
          "<p>No dated host report is available.</p>",
      );
    const c = report.counts;
    const hasBans = Number.isSafeInteger(c.ssh_bans);
    const decisions = [
      ["firewall_blocks", "Firewall blocks", "Logged UFW block events"],
      ["ssh_failures", "SSH authentication failures", "Explicit failures logged by SSH"],
      ["app_denials", "App sign-in refusals"],
    ].filter(([key]) => Number.isSafeInteger(c[key]));
    const day = esc(report.day) + " UTC";
    if (!hasBans && !decisions.length)
      return card(12, title("server", "Blocked access") +
        "<p>The host reported no counts for " + day + ".</p>");

    const width = hasBans && decisions.length ? 6 : 12;
    let cards = "";
    if (hasBans) {
      const start = Date.parse(report.day + "T00:00:00Z") / 1000;
      const series = ["00", "04", "08", "12", "16", "20"].map((hour, i) => [
        start + 14400 * i,
        c["ssh_bans_" + hour],
      ]);
      const complete =
        series.every(([, v]) => Number.isSafeInteger(v)) &&
        series.reduce((n, [, v]) => n + v, 0) === c.ssh_bans;
      cards += card(
        width,
        title("server", "SSH bans") +
          metric(
            "Fail2ban · " + day,
            num(c.ssh_bans),
            "Ban events recorded for SSH. One address may be banned more than once.",
          ) +
          (complete
            ? plot(series, " bans", "var(--gold)", false, true) +
              '<p class="note">Four-hour intervals · UTC</p>'
            : "") +
          "<details><summary>View dated report</summary><p>" +
          day + " · Host report</p>" +
          row("SSH bans", num(c.ssh_bans)) +
          decisions.map(([key, label]) => row(label, num(c[key]))).join("") +
          (complete
            ? series.map(([t, v]) =>
                row(time(t * 1000).slice(0, 5) + " UTC · 4 hours", num(v) + " bans"),
              ).join("")
            : "") +
          "</details>",
      );
    }
    if (decisions.length)
      cards += card(
        width,
        title("history", "Recorded decisions") +
          "<p>" + day + " · retained logs only</p>" +
          decisions.map(([key, label, note]) => fact(label, num(c[key]), note)).join("") +
          '<p class="note">These sources can overlap. A zero means no matching entries in the available records. Addresses and locations are not published.</p>',
      );
    return cards;
  }
  function render() {
    if (!data) return;
    const {
      summary: s,
      services,
      traffic,
      history,
      assurance,
      deployments,
    } = data;
    const timeline = { events: data.timeline?.events || [] };
    const apps = services.apps || [],
      d = s.disks?.[0] || {},
      cpu = pct(val(s.cpu_busy_share)),
      mem = val(s.memory_available_mib),
      ram = val(s.memory_total_mib);
    const hour = traffic?.windows?.find((w) => w.name === "1h") || {
        total: {},
      },
      window = traffic?.windows?.find((w) => w.name === period),
      total = window?.total;
    const historyWindow = (history.windows || []).find((w) => w.name === "24h");
    const trend = (key, unit, color) =>
      plot(
        (historyWindow?.series?.[key]?.points || [])
          .slice(-hours * 12)
          .map(([t, v]) => [
            t,
            v == null ? null : v * (unit === "%" ? 100 : 1),
          ]),
        unit,
        color,
      );
    const ranges = choice(["1h", "6h", "24h"], "hours", hours + "h");
    const running = apps.reduce((n, a) => n + a.containers_running, 0),
      count = apps.reduce((n, a) => n + a.containers_total, 0);
    const checks = assurance.suites.find(
      (a) => a.suite === "conformance",
    )?.last_success;
    const events = (items) =>
      items
        .map((e) =>
          row(
            esc(e.kind) +
              (e.app ? " · " + esc(e.app) : "") +
              "<br><small>" +
              eventDetails(e) +
              "</small>",
            e.kind === "deploy"
              ? deploymentOutcome(e.outcome, s.collector?.version, e.reason)
              : esc(e.outcome),
          ),
        )
        .join("") || "<p>No recorded events</p>";
    let head, body;
    if (page === "overview") {
      head = heading(
        "One Ubuntu server",
        num(val(s.cpu_cores)) +
          " vCPU · " +
          num(ram / 1024, 2) +
          " GiB RAM · " +
          num(val(d.total_gib), 1) +
          " GiB storage · sampled " +
          time(s.generated_at) +
          " UTC",
      );
      body =
        card(
          3,
          metric("CPU busy", cpu, "Load average · " + num(val(s.load_1m), 2)) +
            bar(val(s.cpu_busy_share)) +
            link("#ubuntu", "Host resources"),
        ) +
        card(
          3,
          metric(
            "RAM available",
            num(mem) + " <small>MiB</small>",
            "Of " + num(ram) + " MiB total",
          ) +
            bar(mem / ram) +
            link("#ubuntu/resources", "Memory & disk"),
        ) +
        card(
          3,
          metric(
            "Web requests",
            num(val(hour.total.requests)),
            hour.to
              ? "Hour ending " + time(hour.to).slice(0, 5) + " UTC"
              : "No hourly report",
          ) + link("#traffic/1h", "Explore traffic"),
        ) +
        card(
          3,
          metric(
            "Containers",
            running + " / " + count,
            "Running across " + apps.length + " named services",
          ) + link("#apps", "Explore apps"),
        ) +
        card(
          6,
          '<div class="row"><h2>Live signal</h2>' +
            choice(["CPU", "Memory", "Stream"], "signal", signal) +
            '</div><div id="pulse"></div>',
          "live",
        ) +
        card(
          6,
          '<div class="row"><h2>Host CPU</h2>' +
            ranges +
            "</div>" +
            trend("cpu_busy_share", "%", "var(--gold)") +
            '<p class="note">Five-minute averages · gaps indicate missing samples</p>',
        ) +
        card(
          6,
          "<h2>Latest activity</h2>" +
            events(timeline.events.slice(0, 1)) +
            link("#backbar", "Operations & releases"),
        ) +
        card(
          6,
          "<h2>Access</h2>" +
            hostReading("Active SSH bans", s.ssh_banned_now) +
            (Number.isSafeInteger(data.access?.counts.ssh_bans)
              ? row(
                  "Ban events · " + esc(data.access.day) + " UTC",
                  num(data.access.counts.ssh_bans),
                )
              : "") +
            link("#access", "What was blocked?"),
        );
    } else if (page === "traffic" && !total) {
      head = heading("Web traffic", "No traffic report for this interval.");
      body = bandwidth(s);
    } else if (page === "traffic") {
      head = heading(
        "Web traffic",
        "Caddy access log · period ending " + date(window.to),
        choice(
          traffic.windows.map((w) => w.name),
          "period",
          period,
        ),
      );
      const day =
        (period === "1h" && traffic.windows.find((w) => w.name === "24h")) ||
        window;
      body =
        card(
          3,
          metric(
            "Requests",
            num(val(total.requests)),
            num(val(total.rate_per_minute), 2) + " per minute",
          ),
        ) +
        card(
          3,
          metric(
            "Response time",
            num(val(total.p95_ms)) + " <small>ms</small>",
            "95th percentile",
          ),
        ) +
        card(
          3,
          metric("Server errors", pct(val(total.error_share)), "HTTP 5xx"),
        ) +
        card(
          3,
          metric(
            "Client errors",
            pct(val(total.client_error_share)),
            "HTTP 4xx",
          ),
        ) +
        card(
          8,
          "<h2>Requests per " +
            (day.name === "7d" ? "day" : "hour") +
            " · " +
            day.name +
            (period === "1h" ? " context" : "") +
            "</h2>" +
            plot(day.series.total, " requests", "var(--gold)", false, true) +
            '<p class="note">A blank interval has no published count.</p>',
        ) +
        card(
          4,
          "<h2>Where requests went</h2>" +
            [...(window.apps || []), window.other]
              .filter(Boolean)
              .map(
                (a) =>
                  row(
                    a.name === "other" ? "Unattributed traffic" : esc(a.name),
                    num(val(a.requests)),
                  ) +
                  bar(
                    val(a.requests) == null || !val(total.requests)
                      ? null
                      : val(a.requests) / val(total.requests),
                  ),
              )
              .join("") +
            '<p class="note">Small counts may be withheld by the collector.</p>',
        ) +
        card(
          6,
          "<h2>Response times</h2>" +
            [50, 95, 99]
              .map((p) =>
                row(
                  p + "% served within",
                  num(val(total["p" + p + "_ms"])) + " ms",
                ),
              )
              .join(""),
        ) +
        bandwidth(s);
    } else if (page === "access") {
      head = heading(
        "Access decisions",
        "Web responses and sign-in attempts are different measurements.",
      );
      body =
        accessCards(data.access) +
        card(6, title("server", "Fail2ban") + sshReadings(s)) +
        card(
          6,
          metric(
            "HTTP 4xx · last complete hour",
            pct(val(hour.total.client_error_share)),
            "Includes missing pages and invalid requests. This is not a count of blocked attempts.",
          ) + link("#traffic/1h", "See web traffic"),
        ) +
        card(
          6,
          "<h2>Server configuration</h2>" +
            (checks
              ? row("Checks passed", checks.counts.pass) +
                row("Failed", checks.counts.fail) +
                row("Errors", checks.counts.error) +
                "<p>" +
                date(checks.completed) +
                "</p>"
              : "<p>No results published.</p>") +
            link("/assurance/", "Browse audit reports"),
        ) +
        card(
          6,
          "<h2>System maintenance</h2>" +
            events(
              timeline.events
                .filter((e) =>
                  ["security updates", "host maintenance"].includes(e.kind),
                )
                .slice(0, 3),
            ),
        );
    } else if (page === "ubuntu") {
      head = heading(
        "Ubuntu",
        "Host sampled every " +
          s.sample_interval_seconds +
          " seconds · five-minute history",
        ranges,
      );
      body =
        card(
          6,
          metric(
            "CPU busy",
            cpu,
            "Load average · " +
              [1, 5, 15]
                .map((n) => num(val(s["load_" + n + "m"]), 2))
                .join(" / ") +
              " over 1, 5 and 15 min",
          ) + trend("cpu_busy_share", "%", "var(--gold)"),
        ) +
        card(
          6,
          metric(
            "Available memory",
            num(mem) + " MiB",
            "Of " + num(ram) + " MiB total",
          ) + trend("memory_available_mib", " MiB"),
        ) +
        card(
          6,
          metric(
            "Storage used",
            pct(val(d.used_share)),
            num(val(d.used_gib), 2) +
              " of " +
              num(val(d.total_gib), 2) +
              " GiB · " +
              pct(val(d.inodes_used_share)) +
              " of file entries used",
          ) + trend("disk_used_share", "%", "var(--blue)"),
        ) +
        card(
          6,
          metric(
            "Swap used",
            num(val(s.swap_used_mib), 1) + " MiB",
            "Of " + num(val(s.swap_total_mib)) + " MiB",
          ) + trend("swap_used_mib", " MiB"),
        );
      const tabs = [
        ["host", "Host"],
        ["resources", "Resources"],
        ["workloads", "Workloads"],
        ["systemd", "systemd"],
        ["updates", "Updates"],
        ["hardening", "Hardening"],
        ["checks", "Checks"],
      ];
      const navigation =
        '<div class="bb-tabs">' +
        tabs
          .map(
            ([id, name]) =>
              `<a href="#ubuntu/${id}" ${section === id ? 'aria-current="page"' : ""}>${name}</a>`,
          )
          .join("") +
        "</div>";
      if (section !== "resources") {
        head = heading("Ubuntu", "System administration · public host reports");
        if (section === "host") {
          head = heading("Ubuntu", "Host sample · " + date(s.generated_at));
          body = host(s, apps, timeline, historyWindow, events);
        } else if (section === "workloads") {
          head = heading(
            "Ubuntu",
            "Container memory · " + date(services.measured_at),
          );
          body = workloads(apps);
        } else body = ubuntuPanels(data, section);
      }
      head.navigation = navigation;
    } else if (page === "backbar") {
      head = heading(
        "Backbar operations",
        "From server setup to application releases",
      );
      body =
        card(
          4,
          "<h2>Provisioning</h2><p>Machine configures the Ubuntu host. Backbar runs the services behind Caddy.</p>" +
            link(
              "https://github.com/backbar-dev/machine",
              "Provisioning source",
            ),
        ) +
        card(
          4,
          "<h2>Collector cost</h2>" +
            row("CPU time", num(s.collector.cost.cpu_ms, 1) + " ms") +
            row("Peak memory", num(s.collector.cost.max_rss_mib, 1) + " MiB"),
        ) +
        card(
          4,
          "<h2>Engineering</h2><p>Follow the work behind this server and the apps it runs.</p>" +
            link("https://journal.backbar.run/", "Build journal"),
        ) +
        card(
          6,
          "<h2>Scheduled work</h2>" +
            events(
              timeline.events
                .filter((e) => !["deploy", "app updated"].includes(e.kind))
                .slice(0, 5),
            ) +
            '<p class="note">Backup jobs alone cannot confirm a successful restore.</p>',
        ) +
        card(
          6,
          "<h2>Deployments</h2>" +
            (deployments.deployments || [])
              .slice(0, 5)
              .map((e) =>
                row(
                  esc(e.release?.slice(0, 10)) +
                    "<br><small>" +
                    date(e.at) +
                    "</small>",
                  deploymentOutcome(e.outcome, s.collector?.version),
                ),
              )
              .join("") +
            link("/deployments/", "Full deployment history"),
        );
      if (section === "activity") {
        head = heading("Activity history", "Recorded events · UTC");
        body = card(
          12,
          link("#backbar", "Backbar overview") + events(timeline.events),
        );
      } else
        body += card(12, link("#backbar/activity", "Full activity history"));
    } else {
      head = heading(
        "Apps & services",
        running +
          " of " +
          count +
          " containers running across " +
          apps.length +
          " named services",
      );
      body =
        [
          ["Backbar", "backbar", "Platform homepage"],
          ["South Bay", "southbay.backbar", "Sailing club demo"],
          ["Build journal", "journal.backbar", "Engineering diary"],
        ]
          .map(([name, host, desc]) =>
            card(
              4,
              "<h2>" +
                name +
                "</h2><p>" +
                desc +
                "</p>" +
                link("https://" + host + ".run/", "Open site"),
            ),
          )
          .join("") +
        apps
          .map((a) =>
            card(
              4,
              '<div class="row"><h2>' +
                serviceTitle(a) +
                '</h2><span class="' + (a.status === "running" ? "mint" : "gold") + '">' +
                esc(a.status) +
                "</span></div>" +
                (a.purpose ? "<p>" + esc(a.purpose) + "</p>" : "") +
                row(
                  "Memory",
                  val(a.memory_mib) == null
                    ? "Unavailable"
                    : num(val(a.memory_mib), 1) + " MiB",
                ) +
                row("Restarts", num(val(a.restarts))) +
                row("Started", date(a.started_at)) +
                imageRow(a) +
                serviceDetails(a),
            ),
          )
          .join("");
    }
    const expanded = new Set(
      Array.from(
        document.querySelectorAll("details[open] summary"),
        (e) => e.textContent,
      ),
    );
    $("#main h1").textContent = head.title;
    $("#caption").textContent = head.sub;
    $("#choices").innerHTML = head.controls;
    $("#readings").innerHTML =
      (head.navigation || "") + '<div class="grid">' + body + "</div>";
    for (const el of document.querySelectorAll("details summary"))
      if (expanded.has(el.textContent)) el.parentNode.open = true;
    pulse();
  }

  let section = "host";
  function navigate(resetScroll = true) {
    // Leave the server overview alone until there is a dashboard to navigate.
    if (!data) return;
    if (location.hash === "#main" && page) return;
    const [route, interval] = location.hash.slice(1).split("/");
    section = [
      "resources",
      "workloads",
      "systemd",
      "updates",
      "hardening",
      "checks",
      "activity",
    ].includes(interval)
      ? interval
      : "host";
    if ((route === "backbar") !== (section === "activity")) section = "host";
    page = pages.some((p) => p.toLowerCase() === route) ? route : "overview";
    if (page === "traffic")
      period = ["1h", "24h", "7d"].includes(interval) ? interval : "24h";
    $('header nav[aria-label="Monitor"]').innerHTML = pages
      .map(
        (p) =>
          `<a href="#${p.toLowerCase()}" ${p.toLowerCase() === page ? 'aria-current="page"' : ""}>${p}</a>`,
      )
      .join("");
    render();
    if (resetScroll) scrollTo(0, 0);
  }
  addEventListener("hashchange", () => navigate());
  document.addEventListener("click", (e) => {
    const k = e.target.dataset.set,
      x = e.target.textContent;
    if (!k) return;
    if (k === "period") {
      period = x;
      history.replaceState(null, "", "#traffic/" + period);
    }
    if (k === "hours") hours = parseInt(x);
    if (k === "signal") signal = x;
    render();
    $('[data-set="' + k + '"][aria-pressed=true]').focus({
      preventScroll: true,
    });
  });
  function tick() {
    const t = samples.at(-1)?.measured_at,
      live = t && Date.now() - Date.parse(t) < 5000 && !paused;
    $("#clock").textContent = paused
      ? "Paused"
      : live
        ? "Stream · " + time(t) + " UTC"
        : t
          ? "Reconnecting"
          : "Connecting";
    $("#clock").className = live ? "on" : "";
    if (data) {
      const at = data.summary.generated_at;
      const stale = Date.now() > staleAt;
      if (!paused && stale) {
        $("#clock").className = "";
        $("#clock").textContent = "Stale · " + time(at) + " UTC";
      }
      $("#age").textContent =
        (paused
          ? "Paused · "
          : stale
            ? "Stale · "
            : "") +
        "Host sample · " +
        date(at) +
        " · " +
        data.summary.sample_interval_seconds +
        "s interval";
    }
  }
  async function refresh() {
    if (paused) return;
    const i = ++serial;
    try {
      const r = await fetch("/api/monitor/v1/dashboard", { cache: "no-store" });
      if (!r.ok) throw Error("Unavailable");
      const response = await r.json();
      const next = response.data;
      if (!next) throw Error("No snapshot");
      if (i !== serial || paused) return;
      // Use the collector interval and age judged by the server. Keep ageing
      // the last good reading if subsequent refreshes fail.
      const f = response.snapshot.freshness;
      staleAt = f.state === "fresh"
        ? Date.now() + (f.stale_after_seconds - f.age_seconds) * 1000
        : 0;
      // The previous sample may still be recent when a new collection fails.
      // Keep the live region in place across redraws and announce each change once.
      const notice = $("#sample-problem");
      const problem = response.snapshot.problem || "";
      if (notice.textContent !== problem) notice.textContent = problem;
      // Keep the server links usable until there is a dashboard to navigate.
      if (!data) {
        for (const link of document.querySelectorAll("a[data-dashboard]"))
          link.href = link.dataset.dashboard;
      }
      data = next;
    } catch (e) {
      if (i === serial && !paused && !data)
        $("#age").textContent = "Refresh unavailable. Retrying shortly.";
      return;
    }
    const main = $("#main");
    const active = main.contains(document.activeElement)
      ? document.activeElement
      : null;
    const k = active?.dataset.set;
    const focused = active
      ?.closest("details")
      ?.querySelector("summary")?.textContent;
    const href = active?.getAttribute("href");
    if (page) render();
    else navigate(false);
    tick();
    if (focused || href) {
      const summary = focused ? Array.from(main.querySelectorAll("summary"))
        .find((el) => el.textContent === focused) : null;
      const scope = focused ? summary?.closest("details") : main;
      const anchor = href && scope && Array.from(scope.querySelectorAll("a"))
        .find((el) => el.getAttribute("href") === href && el.getClientRects().length);
      (anchor || summary)?.focus({ preventScroll: true });
    }
    if (k)
      $('[data-set="' + k + '"][aria-pressed=true]')?.focus({
        preventScroll: true,
      });
  }
  function start() {
    refresh();
    stream = new EventSource("/api/monitor/v1/live");
    const receive = (e) => {
      const p = JSON.parse(e.data),
        prev = samples.at(-1);
      if (prev) {
        const gap = Date.parse(p.measured_at) - Date.parse(prev.measured_at);
        if (gap > 60000 || gap < 0) samples = [];
        else if (gap > 2000 || p.seq > prev.seq + 1)
          samples.push({
            measured_at: new Date(
              Date.parse(prev.measured_at) + 1000,
            ).toISOString(),
          });
      }
      samples.push(p);
      samples = samples.slice(-60);
      pulse();
      tick();
    };
    for (const event of ["change", "snapshot", "message"])
      stream.addEventListener(event, receive);
  }
  $("#pause").onclick = () => {
    paused = !paused;
    if (paused) {
      serial++;
      stream?.close();
    } else {
      samples = [];
      pulse();
      start();
    }
    $("#pause").textContent = paused ? "Resume" : "Pause";
    tick();
  };
  $(".actions").hidden = false;
  // poll: match the host collector cadence. Stop both feeds while hidden.
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) {
      serial++;
      stream?.close();
    } else if (!paused) start();
  });
  if (!document.hidden) start();
  setInterval(
    () => {
      if (!document.hidden) refresh();
    },
    Number($("#main").dataset.interval) * 1000,
  );
  setInterval(tick, 1000);
})();
