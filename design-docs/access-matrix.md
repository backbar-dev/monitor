---
title: Access matrix
summary: What each kind of reader may see in Monitor, which holds no records, and the tests that check it.
---

Monitor holds no records, so the kit's record matrix (`testkit`) has nothing
to check. This page sets out its views instead. The rows come from the brief's
matrix, which is provisional until the owner approves it. Detailed evidence
publishing is off by default; when enabled by the server owner, its pages and
JSON answers are public on the same terms as the other published evidence.

| Action | Visitor not signed in | Member | Demonstration administrator | Operator |
|---|---|---|---|---|
| Read the public summary, history, services, assurance and deployments APIs and pages | yes | yes | yes | yes |
| Read published service and container facts, including image and hardening details when enabled | yes | yes | yes | yes |
| Read the system facts and scheduled jobs at `/system/` (jobs section included) | yes | yes | yes | yes |
| Read the published package inventory at `/packages/` | yes | yes | yes | yes |
| Read the published host and app update history at `/updates/` | yes | yes | yes | yes |
| Read the published image vulnerability findings at `/vulnerabilities/` | yes | yes | yes | yes |
| Read a sanitised assurance run by its ID, with each rule's ID, title and result | yes | yes | yes | yes |
| Read each backed-up service's last successful backup and each deploy's release identifier | yes | yes | yes | yes |
| Read per-app summaries, synthetic deployment history, simulated alerts and capacity planning, each labelled as simulated | no | no | yes | yes |
| Read raw per-container diagnostics and audit status beyond published service facts | no | no | no | yes, outside the public demonstration |
| Read restricted evidence, raw scanner output or raw logs | no | no | no | no, through Monitor |
| Start a scan, a load test or a deployment | no | no | no | no |

The owner decided on 2026-12-07 that each CIS rule's ID, title and result
are public, since anyone can run the same scan, and that the demonstration
publishes backup age and release identifiers; raw scanner output, paths and
settings stay with operators. Detailed system, job, package, update and
vulnerability evidence is also public when detailed publishing is enabled.
Every route is public and read-only, so every reader sees exactly the same
answer. The simulated app views and raw diagnostic views need roles and a
separate operator environment, which are not built. Monitor cannot reach the
restricted evidence because the collector does not publish it, and there is
no route to start a scan, load test or deployment.

## Current routes

Every reader can use these GET routes. Monitor serves the same published
evidence to all six identities that the gateway check exercises. The table
above also records decisions about capabilities outside these routes.

| Action | Route | Owner | Another person | Administrator | Not signed in | Network | Break-glass card |
|---|---|---|---|---|---|---|---|
| Read the overview `page.overview` | `GET /{$}` | yes | yes | yes | yes | yes | yes |
| Dashboard measurements `api.cockpit` | `GET /api/monitor/v1/dashboard` | yes | yes | yes | yes | yes | yes |
| Read resource history `page.resources` | `GET /resources/{$}` | yes | yes | yes | yes | yes | yes |
| List published service measurements and hardening facts `page.services` | `GET /services/{$}` | yes | yes | yes | yes | yes | yes |
| Read one app’s published measurements `page.service` | `GET /services/{name}/{$}` | yes | yes | yes | yes | yes | yes |
| Read system facts and scheduled jobs `page.system` | `GET /system/{$}` | yes | yes | yes | yes | yes | yes |
| Read the published package inventory `page.packages` | `GET /packages/{$}` | yes | yes | yes | yes | yes | yes |
| Read host and app update history `page.updates` | `GET /updates/{$}` | yes | yes | yes | yes | yes | yes |
| Read published image vulnerability findings `page.vulnerabilities` | `GET /vulnerabilities/{$}` | yes | yes | yes | yes | yes | yes |
| Read deployment history `page.deployments` | `GET /deployments/{$}` | yes | yes | yes | yes | yes | yes |
| List assurance runs `page.assurance` | `GET /assurance/{$}` | yes | yes | yes | yes | yes | yes |
| Read a sanitised assurance run `page.assurance-run` | `GET /assurance/{suite}/{run}/{$}` | yes | yes | yes | yes | yes | yes |
| Read a published evidence record `page.record` | `GET /records/{id}/{$}` | yes | yes | yes | yes | yes | yes |
| Read load measurements `page.load` | `GET /load/{$}` | yes | yes | yes | yes | yes | yes |
| Read the protection summary `page.security` | `GET /security/{$}` | yes | yes | yes | yes | yes | yes |
| Read recovery drill results `page.drills` | `GET /drills/{$}` | yes | yes | yes | yes | yes | yes |
| Read outside observations `page.outside` | `GET /outside/{$}` | yes | yes | yes | yes | yes | yes |
| Read reported costs `page.costs` | `GET /costs/{$}` | yes | yes | yes | yes | yes | yes |
| Read the activity timeline `page.timeline` | `GET /timeline/{$}` | yes | yes | yes | yes | yes | yes |
| Read measurement definitions `page.method` | `GET /method/{$}` | yes | yes | yes | yes | yes | yes |
| Read the privacy notice `page.privacy` | `GET /privacy` | yes | yes | yes | yes | yes | yes |
| Read the summary as JSON `api.summary` | `GET /api/monitor/v1/summary` | yes | yes | yes | yes | yes | yes |
| Read resource history as JSON `api.history` | `GET /api/monitor/v1/history` | yes | yes | yes | yes | yes | yes |
| List published app measurements as JSON `api.services` | `GET /api/monitor/v1/services` | yes | yes | yes | yes | yes | yes |
| Read one app’s published measurements as JSON `api.service` | `GET /api/monitor/v1/services/{name}` | yes | yes | yes | yes | yes | yes |
| Read system facts as JSON `api.system` | `GET /api/monitor/v1/system` | yes | yes | yes | yes | yes | yes |
| Read scheduled jobs as JSON `api.jobs` | `GET /api/monitor/v1/jobs` | yes | yes | yes | yes | yes | yes |
| Read the published package inventory as JSON `api.packages` | `GET /api/monitor/v1/packages` | yes | yes | yes | yes | yes | yes |
| Read host and app update history as JSON `api.updates` | `GET /api/monitor/v1/updates` | yes | yes | yes | yes | yes | yes |
| Read published image vulnerability findings as JSON `api.vulnerabilities` | `GET /api/monitor/v1/vulnerabilities` | yes | yes | yes | yes | yes | yes |
| Read deployment history as JSON `api.deployments` | `GET /api/monitor/v1/deployments` | yes | yes | yes | yes | yes | yes |
| List assurance runs as JSON `api.assurance` | `GET /api/monitor/v1/assurance` | yes | yes | yes | yes | yes | yes |
| Read a sanitised assurance run as JSON `api.assurance-run` | `GET /api/monitor/v1/assurance/{suite}/{run}` | yes | yes | yes | yes | yes | yes |
| List published evidence records as JSON `api.records` | `GET /api/monitor/v1/records` | yes | yes | yes | yes | yes | yes |
| Read a published evidence record as JSON `api.record` | `GET /api/monitor/v1/records/{id}` | yes | yes | yes | yes | yes | yes |
| Read traffic measurements as JSON `api.traffic` | `GET /api/monitor/v1/traffic` | yes | yes | yes | yes | yes | yes |
| Read reported costs as JSON `api.costs` | `GET /api/monitor/v1/costs` | yes | yes | yes | yes | yes | yes |
| Read the activity timeline as JSON `api.timeline` | `GET /api/monitor/v1/timeline` | yes | yes | yes | yes | yes | yes |
| Check availability `site.health` | `GET /healthz` | yes | yes | yes | yes | yes | yes |
| Fetch branding assets `site.brand` | `GET /brand/` | yes | yes | yes | yes | yes | yes |
| Fetch static assets `site.static` | `GET /static/` | yes | yes | yes | yes | yes | yes |

## The tests

`internal/web/web_test.go` checks these rules on every change:

- `TestPublicExposure`: no route accepts POST, PUT, PATCH or DELETE; a run ID
  or suite of the wrong shape, a path outside the API and an unknown version
  all answer 404; identity headers and cookies change neither the answer nor
  its ETag, so a shared cache cannot hand one reader's view to another; no
  page or answer holds an address, a host path or a host name.
- `TestCORSOnlyForTheSite`: the API answers the configured website
  (`SITE_ORIGIN`) with its exact origin in `Access-Control-Allow-Origin`,
  on GET and HEAD only, never with credentials and always with
  `Vary: Origin`; any other origin, a page, a preflight and a write get no
  CORS header.
- `TestStaleAndUnavailable`: stale evidence is labelled stale, and with no
  evidence every page still answers, says so, and shows no figure.
- `TestBrokenSnapshotDoesNotBreakPages`: a snapshot that fails its manifest
  is not shown, and the pages still answer.
- `internal/evidence/source_test.go`: a changed, missing, linked, oversized
  or misnamed required file refuses the whole snapshot; a missing or invalid
  optional file is treated as absent. A field outside Monitor's model is
  never passed on.
