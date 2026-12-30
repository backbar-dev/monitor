---
title: Monitor design and architecture
summary: How visitors and administrators can follow a service symptom to the evidence on Ubuntu and Backbar.
weight: 2
---

Direction for the next iteration · 14 December 2026

The Monitor lead owns the experience from the first sentence to the source of each value. The lead chooses the questions, defines the meaning of the answers and accepts the result on the running site. The same person owns the interface between the host collector and the app. Work on Linux measurements, Backbar job output, Helm components and browser checks can be delegated independently. Keep the active lead and work on the existing Monitor delivery item. No additional approval stage.

## Reading update history

The service page shows the digest and whichever image identifiers the collector supplied. App links search image changes. Package links search host changes. Keep a search in its chosen history even if the next snapshot loses that feed.

Each host run counts as one history entry. Its timing, source, outcome, restart and package totals stay visible. Open the package list for individual versions. A package search opens the matching rows in each run and keeps the totals for the whole run.

## What the demo actually showed

At 01:49:59 UTC on 14 December the public API reported five running containers and no unlisted containers. Caddy had no memory reading. A comparison of measured memory alone would omit it. Three sites shared one website process. Showing three copies of its memory would inflate the total.

The last complete hour contained 329 requests with no recorded HTTP 5xx responses. That hour ended at 01:00. Release 15ba46d76b52 switched at 01:00:03. The deployment command reported four successful probes, yet the public deployment record had no outcome. The traffic figures cannot establish how the new release behaved. An independent availability history was unavailable.

The timeline recorded a successful backup job. The summary withheld backup ages and there was no published restore result. Only one of six check groups had a completed run. These are different facts with different implications. The design should make them hard to confuse.

## What to borrow

| Reference | What the tool shows | Decision for Monitor |
| --- | --- | --- |
| [Cockpit metrics](https://cockpit-project.org/blog/cockpit-286.html) | CPU, memory, storage I/O and network history reached from a short overview | Start with spare capacity. Open the same time range in Resources and mark changes on it. |
| [Netdata Nodes](https://learn.netdata.cloud/docs/dashboards-and-charts/tabs/nodes) | Live state, resource readings and active alerts together, with filters and deeper views | Adapt this to one server. Put affected services first and keep healthy rows compact. |
| [Grafana dashboard guidance](https://grafana.com/docs/grafana/latest/visualizations/dashboards/build-dashboards/best-practices/) | Service request rates, errors and duration alongside resource utilisation, saturation and errors | Use separate service and host views. A busy CPU alone cannot establish a slow site. |
| [Google SRE monitoring](https://sre.google/sre-book/monitoring-distributed-systems/) | External symptoms and internal causes answer different questions | Distinguish continuous reachability, one-off probes, observed traffic and process state. |
| [Docker runtime metrics](https://docs.docker.com/engine/containers/runmetrics/) and [Linux pressure](https://docs.kernel.org/accounting/psi.html) | Per-container resource accounting and time tasks spend waiting for CPU, memory or I/O | Reuse cgroups. Add pressure only where the kernel reports it and the measurement explains a delay. |

## One overview, three layers of detail

A visitor should be able to read a sentence, open the relevant record, then inspect the measurement and its source. Use the same routes and vocabulary for everyone. No mode switch or separate dashboard for administrators.

1. **Sites and apps** leads with the last independent observation of each public site. Where it is missing, say so. Show the last successful deploy probe with its own time if recorded. Give recent requests, server errors and response time for the exact completed interval. A site opens its request history, serving components and related events. A shared process has a single resource total. Internal services have a purpose and state without a public site link.
2. **Ubuntu server** shows available memory, disk space left, CPU and whether work is waiting. Open Resources for aligned traces, load per core, swap, inode use, pressure, I/O and network where measured. Display host identity, Ubuntu version, kernel, uptime and pending restart only with a dated source. In the app list, show the running fraction, recent changes and memory. Use the service page for limits, restart counters, memory kills and release details.
3. **Backbar operations** answers what changed, which scheduled work failed or is overdue, and what can be recovered. Join release switches, probes, failed jobs, host maintenance and container changes on a common clock. Keep backup completion, backup freshness and last successful restore separate. Link each finding to the relevant run.

Lead with a confirmed fault and its scope, onset and next useful link. Next show missing coverage that limits the answer. Otherwise lead with the last observed result. Never turn a lack of telemetry into an all-clear or an outage. Use text as well as colour. Order by user impact, then recency. Collapse repeated incidents without losing the first and last observation or affected services.

Use Overview, Sites and apps, Ubuntu server and Activity as primary navigation. Keep recovery, checks, cost, benchmarks and measurement notes reachable through their context and a secondary reference list. Preserve existing URLs and API keys. Remove empty audit tables, the live Monitor process chart and stream accounting from the opening screen. Keep Monitor's own live chart in its service view. Put the cost of collecting readings beside the collection method. Keep the Helm typography, real time axes, visible data gaps and Label Share counts.

| Current wording | Reader sees | Detail retains |
| --- | --- | --- |
| Scaffold conformance | Server configuration checks | Original suite name, rules, counts, exceptions and timestamp |
| At work | Activity | Source, release and event time |
| Load | Site traffic, or Load tests for a benchmark | Real and synthetic results kept separate |
| Drills | Restore tests | Attempts, scope and outcome |
| p95 | 95% of requests finished within about 200 ms | Estimated p95, population, time window and histogram method |
| Not reported | Explain the reason where known | Last observation, missing source, withheld result or insufficient requests |

A successful maintenance job can leave the server settings unchanged. Compare the applied and deployed commits separately. When they differ, show both without predicting when the server will apply the change.

A snapshot supplies one rule reference per suite. The dated run owns its results, counts and exceptions. Label the reference and settings as current even on an earlier run. If the current profile leaves out a rule that the run recorded, keep the entry and show the current reason separately.

## Measure once and reuse

Keep the existing boundary. Producers write bounded results. The host collector normalises them into versioned snapshots. Monitor reads a verified snapshot and builds one presentation model for HTML and refreshes. Keep the public API compatible. The browser never needs a second monitoring stack. Avoid a new resident agent, database, shell command per visitor or direct access to Docker from the web app.

| Question | Existing output to use first | Missing information and next step |
| --- | --- | --- |
| Can visitors reach the site? | Independent checker history, release probe results and Caddy access log aggregates | Reconcile the deploy journal with switch history by release and time. If a probe lacks a match, retain unknown. Publish external coverage per target only when available. |
| Are requests slow or failing? | Traffic windows, count, 4xx and 5xx shares, p50/p95/p99 and sample threshold | Show the interval end even with fresh host data. Preserve the low-volume rule. Only attribute traffic to a site if the producer provides site-level data. |
| What is consuming capacity? | Linux CPU counters, load averages, MemAvailable, swap, filesystem bytes and inodes, Docker metadata and cgroup v2 counters | Check existing history first. Then consider deltas of cpu.stat and io.stat, host diskstats, network counters and /proc/pressure. Handle reset, reboot, missing controllers and double counting across virtual interfaces. |
| Did maintenance run? | Backbar job records, release history, interventions and existing configuration check reports | Prefer existing [systemd timer results](https://www.freedesktop.org/software/systemd/man/latest/systemctl) for last and next run when exported. Require a known schedule to say overdue. Keep the job exit result separate from the next scheduled time. |
| Is Ubuntu current? | Reuse existing OS release metadata, boot time, package maintenance records and restart signals where available | Establish which outputs actually exist on the host. Do not run package updates or scans to render a page. Show last successful refresh before reporting pending updates. |
| Could we restore? | Backup job records, published success stamps and recovery reports | Give the age only for the named backup set. A successful job alone cannot establish recoverability. |

For every claim retain subject, scope, value and unit, observation time or interval, collection time, source, status, freshness policy and evidence link. Preserve the reason for unavailable, withheld, expired or insufficient data. Use the existing typed metric and result fields before extending the schema. Compare only matching subjects and windows. Keep count changes separate from counter deltas and distinguish expected completed jobs from failed long-running services.

The host snapshot normally advances every 30 seconds. Keep the one-second server-sent events scoped to the Monitor process. Prefer a shared notification when a verified snapshot changes, with conditional polling on reconnect. Do not interpolate missing samples or stream identical host values as new measurements. Measure overhead on the small VPS against the same traffic and number of open tabs before increasing sampling frequency.

## Delivery order and acceptance

1. Use the existing snapshot to ship the new overview, plain names and contextual links. Retain access to all existing evidence. Test the recorded example and a stale or partial snapshot. A visitor can distinguish running containers from reachable sites and explain what is unknown.
2. Close the deployment evidence gap. An administrator can start at a site, reach its latest release and identify whether traffic was observed before or after the change. Keep the selected interval and restore focus on return. Confirm that an unavailable site and an unavailable checker produce different messages.
3. Add the first missing host signal that explains an actual operational question. Compare it against the existing tool for the same interval. Test a busy but responsive host and a delayed site. Retain the measurement only if it improves diagnosis within the app's [performance budget](../docs/PERFORMANCE.md).

At phone and desktop widths, verify those tasks on the deployed URL. Use the existing delivery evidence for revision, source times, observed result and overhead. Ask a non-specialist and an administrator to try the journeys without coaching before claiming that the design is understandable. Automated layout checks cannot answer that question.

## Operator dashboard in Gas

The live dashboard is the Monitor homepage at `/`. The dashboard uses the Gas router, asset fingerprints, template renderer, public evidence reader and Monitor event stream. Develop the interface here so the same application handles missing measurements and browser behaviour throughout. The streaming graph measures the process serving the page. A local build cannot describe VPS process activity from its own stream.

The pinned Label release supplies the Backbar waveform wordmark and icon. Helm supplies the operator typography and the shared Label engineering styles provide panels, controls, focus and tabs. The dark surface colours, compact navigation, chart layout and named text links are local to this trial. Promote patterns another operator app can use into Label while keeping the Backbar wordmark specific to this deployment. Reuse the installed Label assets through the generator.

The Ubuntu view separates capacity, scheduled work and hardening. Timer checks describe configuration at the recorded time. Job outcomes have their own timestamps. Keep service health, failed units, Fail2ban activity, pending packages, reboot requirements and swap activity unavailable until a host producer publishes them. Keep the collection on the host and pass aggregate readings through the existing snapshot. A stale report, an unavailable result and a measured zero must remain distinguishable.

## Ubuntu operator questions and collection order

The home view should answer what needs attention, what changed, and how much room is left. Every detail should name its source and observation time. Sort actionable exceptions first, keep the ordinary inventory searchable and preserve the time window when following a link. The priorities below are a design proposal for a small Ubuntu VPS. They describe the questions operators should be able to answer, including those the current collector cannot answer.

| Priority | Operator question | First view and drill-down | Source to reuse |
|---|---|---|---|
| 1 | What am I running and when did it boot? | Ubuntu release and support window, virtual CPU count, kernel in use, boot time and uptime. Show the previous boot and whether the workload recovered. | OS release, kernel release, boot records, Machine boot check |
| 1 | Are any host services down or in a restart loop? | Failed units and unexpected stops first. Browse running, inactive, masked and enabled units separately. Show last transition, exit result, restart count and dependencies. Distinguish expected one-shot exits. | systemd service state and unit files |
| 1 | Did scheduled work actually finish? | Overdue or failed runs first, next due, duration, most recent result. Keep installed timer checks separate. | systemd timers, job results and existing freshness records |
| 1 | Are updates pending? | Pending security and other counts, age of package information, last unattended run and failures. List held or deferred updates with reasons where known. | Machine pending updates report, APT metadata, unattended upgrade results |
| 1 | Is the installed kernel active? | Running release, installed kernel for the selected flavour, last kernel change, boot timeline and explicit reboot requirement. Do not infer the next boot choice from a version sort. | Running kernel, installed package database, boot history, Ubuntu reboot marker |
| 1 | Which packages changed? | Counts installed, upgraded and removed by transaction. Search packages for installed and candidate versions, origin and previous version. Show snaps separately when present. | dpkg status, APT history, snap changes |
| 1 | Is anything slowing down? | CPU busy, load per core, steal time, tasks waiting for CPU, memory and storage. Show the services consuming resources during the interval. | Kernel CPU counters, pressure data, cgroups |
| 1 | How much Internet traffic is this server handling? | Incoming and outgoing rates and totals, drops and errors on the external interface. Keep HTTP requests, bytes served and latency separate. | Linux interface counters and Caddy aggregates |
| 2 | Are we running out of memory? | Available RAM, swap occupancy, swap in and out rates, pressure stalls, memory kills and limits per workload. A nonempty swap file alone cannot establish current pressure. | Kernel memory and paging statistics, cgroup events |
| 2 | Will the disk fill or stall? | Free space and inodes by filesystem, growth over time, read and write rates, latency and errors. Show large categories such as logs, images and volumes. | Filesystem counters, disk statistics and Machine disk jobs |
| 2 | What is consuming the most? | Rank host services and containers by CPU, memory and I/O. Include limits, throttling and restarts. Show reporting coverage and avoid adding a shared process twice. | systemd and cgroup accounting |
| 2 | What changed around a symptom? | Select a peak or time range and compare deployments, package transactions, boots, unit transitions and grouped journal errors on the same UTC clock. | Existing timeline, journal summaries and package history |
| 2 | Are protection measures reporting? | Dated hardening results, firewall and Fail2ban reporting state, aggregate explicit denials and active ban counts by service and interval. Separate missing observations from measured zero. | Published assurance reports and Machine operations digest |
| 2 | Could we recover? | Age and destination status of the latest backup, successful verification, most recent restore exercise and recovery time. | Backup, verification and restore job records |
| 2 | Can users actually reach the sites? | External check outcomes, DNS and certificate status, expiry, HTTP failures and response times by site. | Site probes, public availability checks and proxy totals |
| 3 | Can I trust the clock and measurements? | Time synchronisation, last successful collection, lag, gaps, reporting scope and collector cost. | Time service, snapshot freshness and collection metadata |

Start with the first six rows as a single host and maintenance story. Keep rarely changing inventory on a slower schedule than counters. Collect changes on job completion where possible. The public app reads dated summaries. Keep raw journals, command lines and personal identifiers outside it.

References include [Cockpit failed services](https://cockpit-project.org/blog/cockpit-204.html), [Cockpit metrics and events](https://cockpit-project.org/blog/cockpit-240.html), [Ubuntu systemctl](https://manpages.ubuntu.com/manpages/noble/man1/systemctl.1.html), [Ubuntu automatic updates](https://ubuntu.com/server/docs/how-to/software/automatic-updates/), [Ubuntu vmstat](https://manpages.ubuntu.com/manpages/noble/man8/vmstat.8.html) and [Linux pressure accounting](https://docs.kernel.org/accounting/psi.html).

### Current dashboard

Ubuntu opens on Host, with Resources, Workloads, systemd, Updates and Hardening as drill-downs. Host compares the largest recorded five-minute CPU average with the nearest events within fifteen minutes. The display establishes timing only. Workloads covers measured containers. Updates distinguishes job outcomes from package changes and reboot requirements. The public feed does not yet supply kernel identity, package changes, boot records or a complete service inventory.

The optional Helm layer in `internal/web/static/helm.css` is an exact preview copy from Label commit `a11d3491c9094ce9349b799f6edab3c466f2a60e`, path `ui/helm.css`. When the shared changes ship, include that file in the pinned Label generation step. Use existing outline symbols for subjects and Label Share for timer groups. Keep results in text beside the symbols.

### Access reporting

The host may publish one `backbar.evidence/1` record named `access-daily`. Its observation time is the exclusive UTC midnight ending the day. A pass describes a completed count. It makes no claim about the safety of the host. The app shows measured nonnegative integer counts, including zero. It omits rows for missing counts. Source records stay on the host. SSH bans, SSH authentication failures, logged firewall blocks and explicit app refusals can overlap. Never sum them or infer visitor counts. Four-hour SSH ban bins appear only if all six sum to the reported total.

## Following a container check

Open an app to see the latest dated checks for each of its services.
A service link appears only where the inventory and the published run
agree on the exact name. An app can have several services. In the report,
select one service, narrow by result or section and open a rule. Returning
keeps those choices. The totals and download always cover the entire run.

A change links to the matching service and rule in its dated run. For a
removed rule, follow the link to the earlier run. If the same pair occurs
twice, keep the result visible without guessing which row to open.
