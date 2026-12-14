---
title: Monitor
summary: Public, measured evidence about the shared server, from a sanitised snapshot the host's collector publishes.
status: in development
contact: Backbar maintainers
decided-by: Backbar maintainers
weight: 50
---

Monitor shows what the shared server measures about itself (memory, CPU,
load, disk, containers and deployments) and the results of the checks run
against it, each with the time it was measured and where it came from. It
serves versioned JSON at `/api/monitor/v1/` and pages at `/` from the
same model, on its own address (monitor.<domain>), as every app on the
platform has. The Backbar homepage's live strip reads the API across
origins; Monitor allows that one site's origin (`SITE_ORIGIN`) and no
other.

Monitor reads one read-only folder, which the host's collector
(`backbar-dev/monitor-collector`) writes. It has no Docker socket, no host
`/proc`, no raw logs, no secrets and no permission to start a check. It
verifies every snapshot against its manifest before using it, keeps the last
verified snapshot when a newer one is refused, and shows stale or missing
evidence as such rather than substituting a figure.

See the [Monitor design and architecture](monitor-design.md) for the next iteration, including the operator questions, data sources and acceptance tasks.

## Reading the dashboard

With JavaScript enabled, the visible Overview checks `/` at the collector's
sample interval (30 seconds if the interval falls outside 10 to 3,600 seconds).
It advances the sample age between checks. If a refresh fails, the last
figures stay on screen. Once the snapshot is stale, What changed reports
that current changes are unknown.

What changed compares service groups in the current and immediately
preceding retained snapshots. Monitor checks both manifests, measurement
times, target class and source. It reports gaps in the comparison. A change
in a group's restart counter alone cannot tell us how many restarts took
place because containers can join or leave the group.

A change links to the Apps row for that service and snapshot. If Apps has
a newer snapshot, the old link no longer selects a row. Check the collection
time before comparing pages. Reload Apps to see a newer inventory.

Apps reconciles the running container total with named services and a single
aggregate for other containers. A service can run several containers. An
application count requires a collector that identifies application roles.
Example sites describe a shared service. They do not confirm which sites
are installed. Running counts alone cannot establish health.

The separate live measurement panels on Overview and Apps require a
loopback URL with `?live=1` and a local sampler for readings. The public
dashboard uses the collector snapshots. Its refresh does not open a stream.

## Who does what

| Role | Held by | Does in the app |
|---|---|---|
| Visitor | Anyone | Reads every page and every API answer |

Monitor has no roles and no sign-in in this milestone. The demonstration
administrator's and the operator's views in the brief are not built.

## Decisions

These follow `docs/DECISIONS.md`. The owner decided on 2026-12-06 that
Monitor is public, with no identity.

1. Who may open each page: anyone; every route is public, and none accepts a write.
2. Whether the organisation's network opens any page without sign-in: not applicable, since every page is public.
3. Who holds each of the app's roles: Monitor has no roles.
4. Who may read and change each kind of record: Monitor holds no records; it reads the collector's snapshot only.
5. The data class: none. No page or answer names or describes a person.
6. What leaves the server: nothing. `outbound` is empty.
7. Which pages, if any, a break-glass card opens: none are needed, since every page is public.

### The owner's decisions of 2026-12-07

- Each CIS rule's ID, title and result are public, including failing
  rules, because anyone can run the same scan. Raw scanner output, paths
  and settings stay with operators.
- The demonstration publishes backup age and release identifiers.
- Monitor runs on its own subdomain, with the website on the apex, and the
  API allows the website's origin alone, without credentials.
- Monitor's dark theme is the default; a reader whose system asks for
  light gets the light palette.

### The owner’s routing decision of 2026-12-10

The overview is served directly at `/`, and page sections such as `/resources/`
and `/deployments/` sit at the subdomain root. The old `/monitor/` page routes
are removed without redirects. The versioned JSON API keeps `/api/monitor/v1/`.

## Connections

The [connections](connections.md) page lists every service that sends
information to the app and every service the app sends information to.
Monitor has none.

## Operator overview and live measurements

The Helm overview leads with sample age, named service state, capacity
and changes. History lines cover the last hour. A stopped container
and a missing reading mean different things. Running counts alone do
not establish external availability. Apps groups services outside the
catalogue without names. The optional total, restart and out-of-memory
counters are absent on older collectors. A difference between aggregate
readings need not refer to the same containers.

Overview, Apps and Resources follow the collector interval while visible.
The separate public GET at `/api/monitor/v1/live` streams Monitor process
CPU, Go memory and aggregate event bytes over SSE. It sends an initial
snapshot, compact readings and a fresh snapshot after a gap. One shared
sampler runs every second, backing off to two seconds after dropped
updates. Each of at most 100 subscribers holds one pending reading.
The browser suspends the stream while hidden and falls back to conditional
GETs at `/api/monitor/v1/live/snapshot` when streaming is unavailable.
This feed cannot measure CPU for the whole host or requests to other sites.
