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

## Reading an open page

On pages with a snapshot banner, Monitor judges freshness when it serves
the page. A snapshot becomes stale once its age exceeds three sample
intervals or one minute, whichever is longer. When a snapshot is available,
its collection time stays visible. Each measurement or check can have its
own earlier observation time.

On a page that opened with a current snapshot, the browser uses the time
remaining at the server and elapsed time since the response started to
show a warning when the snapshot expires. It checks again when the page
regains focus or visibility. Time between the server check and the
first response byte can delay the warning. So can a device that pauses its
clock during sleep. Without JavaScript the page keeps the assessment made
when Monitor served it.

Choose **Refresh this view** to request the same page and filters again.
Monitor may still have the same snapshot. Keeping a page open does not
poll the server or ask the collector to take a measurement.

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
