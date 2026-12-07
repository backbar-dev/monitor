---
title: Access matrix
summary: What each kind of reader may see in Monitor, which holds no records, and the tests that check it.
---

Monitor holds no records, so the kit's record matrix (`testkit`) has nothing
to check. This page sets out its views instead. The rows come from the brief's
matrix, which is provisional until the owner approves it.

| Action | Visitor not signed in | Member | Demonstration administrator | Operator |
|---|---|---|---|---|
| Read the public summary, history, services, assurance and deployments APIs and pages | yes | yes | yes | yes |
| Read a sanitised assurance run by its ID, with each rule's ID, title and result | yes | yes | yes | yes |
| Read each backed-up service's last successful backup and each deploy's release identifier | yes | yes | yes | yes |
| Read per-app summaries, synthetic deployment history, simulated alerts and capacity planning, each labelled as simulated | no | no | yes | yes |
| Read per-container diagnostics and audit status | no | no | no | yes, outside the public demonstration |
| Read restricted evidence, raw scanner output or raw logs | no | no | no | no, through Monitor |
| Start a scan, a load test or a deployment | no | no | no | no |

The owner decided on 2026-12-07 that each CIS rule's ID, title and result
are public, since anyone can run the same scan, and that the demonstration
publishes backup age and release identifiers; raw scanner output, paths and
settings stay with operators. Only the first three rows are built in this
milestone. Every route is public
and read-only, so every reader sees exactly the same answer. The fourth and
fifth rows need roles and a separate operator environment, which are not
built. Monitor cannot reach the fifth row's evidence at all, because the
collector never publishes it, and no route in the sixth row exists.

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
  or misnamed file refuses the whole snapshot, and a field outside Monitor's
  model is never passed on.
