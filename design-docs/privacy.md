---
title: Privacy, retention and deletion
summary: What the app holds about people, who can see it, where it is kept, how long it is kept and how it is deleted.
weight: 5
---

The app's privacy policy is published at `/privacy`. This page restates the
same rules, and the two change together.

Monitor holds no personal information. Its pages and API show figures about
the server only, and nobody signs in.

## What the app holds

| Information | About whom | Who can see it |
|---|---|---|
| Measurements of the server, and the results of checks run against it | Nobody | Anyone |
| Each app's version, limits and the allowlisted part of its declaration | Nobody | Anyone |
| Evidence records the operator publishes: drills, benchmarks, costs, the availability checker's history and security claims | Nobody | Anyone |
| The operational timeline: deploys, scheduled jobs and the kinds of action a person took, never who took it | Nobody | Anyone |
| Request counts and response times per app, from the proxy's log | Nobody; no address, path, browser or name is read | Anyone |

Request figures are counted on the host and published per app only. An app
with fewer requests than the low-volume threshold in a window is counted
with other requests, and a figure from fewer requests than the threshold is
not published, so one visitor's activity cannot be picked out. The
interventions ledger names the person who acted; the collector publishes
only the kind of action and its time.

## Where it is kept

Monitor reads the host collector's snapshot folder, read-only, and keeps no
copy. Its own database holds only the kit's migration table. No outside
service receives anything; the [connections](connections.md) page is
generated from `backbar.yaml`.

## How long it is kept

The collector keeps its five newest snapshots, and each assurance run for a
year, as its README describes. Monitor keeps nothing of its own.
