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

## Where it is kept

Monitor reads the host collector's snapshot folder, read-only, and keeps no
copy. Its own database holds only the kit's migration table. No outside
service receives anything; the [connections](connections.md) page is
generated from `app.yaml`.

## How long it is kept

The collector keeps its five newest snapshots, and each assurance run for a
year, as its README describes. Monitor keeps nothing of its own.
