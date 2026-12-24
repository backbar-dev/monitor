# Recipes

## Trace a reading through Monitor

Monitor reads the collector's snapshots. The overview and the evidence API
show the same reading. Start with the [fixture preview](../README.md).
Follow a value from [the source](../internal/evidence/source.go) to
[the response](../internal/web/handlers.go) and [the overview](../internal/web/templates/overview.html).

Check the [last verified snapshot and the empty case](../internal/evidence/source_test.go)
and [the overview's refresh interval](../internal/web/refresh_test.go).

```sh
go test -count=1 ./internal/evidence ./internal/web
```

On an installation, check the collector separately. Monitor can return
HTTP 200 with no data or keep showing a previous reading.

1. Open `/api/monitor/v1/summary`. Check that `data` is present and not
   `null`, `snapshot.freshness.state` is `fresh` and `snapshot.problem`
   is absent. If there is a problem, check the collector’s public output
   and the folder Monitor reads.
2. After another collection, reload the summary without the browser cache.
   Repeat step 1 and confirm that `snapshot.freshness.generated_at` has
   advanced. A later `served_at` only tells you when Monitor answered.
3. On the overview at `/`, compare **Host sample** with the
   reading’s `data.generated_at` to the UTC minute. **Stream** has its
   own clock. The local fixtures stay at their recorded times.

## Using the Gas examples

The links below use the same revision of Gas. Its example names belong to
the starter. In Monitor, use [the local declaration](../backbar.yaml),
[route list](../internal/web/server.go) and [access matrix](../design-docs/access-matrix.md).
Follow the [Monitor rules](../AGENTS.md) when a change affects access,
records or outside services.

After a change run `make test`, `make lint` and `make generate`.
Check the generated files and run `make ci` before pushing.

## Pages and access

### [A page for signed-in people](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#a-page-for-signed-in-people)

### [A page for one role](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#a-page-for-one-role)

### [Pages under one path share one access level](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#pages-under-one-path-share-one-access-level)

### [Who is signed in](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#who-is-signed-in)

## Records and tests

### [A change to the database](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#a-change-to-the-database)

### [Removing the starter's notes](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#removing-the-starters-notes)

### [Records that belong to one person](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#records-that-belong-to-one-person)

### [Records shared one at a time](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#records-shared-one-at-a-time)

### [Submissions from people who are not signed in](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#submissions-from-people-who-are-not-signed-in)

### [Records that belong to another record](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#records-that-belong-to-another-record)

### [A list that everyone reads and administrators keep](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#a-list-that-everyone-reads-and-administrators-keep)

### [Records added for someone else](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#records-added-for-someone-else)

### [Tests outside the access matrix](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#tests-outside-the-access-matrix)

## Services and background work

### [Calling an outside service](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#calling-an-outside-service)

### [Sending email](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#sending-email)

### [Emailing the members of a group](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#emailing-the-members-of-a-group)

### [Receiving a webhook](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#receiving-a-webhook)

### [Something that runs on a schedule](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#something-that-runs-on-a-schedule)

### [Work outside the request](https://github.com/backbar-dev/gas/blob/990eedb7239a5114836adec2ec77ffa17d972697/docs/RECIPES.md#work-outside-the-request)
