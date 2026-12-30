# Monitor wording

This file records wording from the Monitor interface and its collector
(`backbar-dev/monitor-collector`). Dated entries preserve earlier decisions.

The engineering dashboard wording below was accepted by the owner on 10 December
2026. Earlier sections retain their own approval records.

## 30 December 2026 · Scheduled work and access

- Skipped
- The host reported no counts for 30 December 2026 UTC.

## 30 December 2026 · Recorded values

- Applied commit · Origin unknown
- The server did not report which settings it applied.

## 30 December 2026 · App images

- Search app image changes for requests
- This snapshot lists no app image changes. Recording began on 30 December 2026, 01:19 UTC.
- Application update history is unavailable.

## 30 December 2026 · Update history

- 1 update history entry. · Showing 1–4 of 4 update history entries.
- Package changes (16)

## 30 December 2026 · Host maintenance

- Job completed · Settings may be unchanged.
- Check the settings in use · Last successful run
- The last applied commit differs from the deployed commit.

## 30 December 2026 · Earlier audits and the current profile

- Rules outside the current profile · Outside the current profile
- The latest profile leaves these rules out of the scan. Earlier reports may include them.
- Read the entry in this run · How the current profile handles this rule
- Download run and current rules (JSON) · Current rule reference
- Settings and guidance may have changed since this run.

## 29 December 2026 · Links from the dashboard

- Open this report · All audit reports · Hardening reports
- The dashboard links a service name to its inventory, a date to that run and a rule to its finding.

## 29 December 2026 · Deployment outcomes and service scope

- Recorded at · Deployment failed · Full deployment history
- The server switched to the new release, but the deployment stopped before it was complete. Some or all apps may still run the version before it.
- Checks failed after rollback · The server restored the previous release, but a site still failed its checks.
- Collector 0.4.1 can report successful checks after a rollback. The sites may have answered on the previous release.
- Sites answered. The release is unconfirmed. · Release unconfirmed
- Older CIS reports can count rules left out of the scan as accepted exceptions. Check each finding before treating it as a test result.
- Not applicable appears for a missing service check only when the inventory explicitly excludes it.

## 29 December 2026 · Reading an audit with its rule reference

- Requirement · Why it matters · Finding · How the rule is handled · How to address a failure
- Tested on GitHub, not on this server. · Tested on this server.
- Rules left out · Back to the run results · Service · Rule reference
- The profile leaves these rules out of the audit. They have no result and do not count as exceptions.
- Download full results and rules (JSON) · Download all results (JSON)
- The rule reference is unavailable for this run.

## 29 December 2026 · Finding a rule in an audit

- Audit reports · Browse audit reports · How to read this audit
- Section · All sections · Back to results · Previous rule · Next rule
- Service · All services · Run totals · Checks for …
- Some changes have no service name. Open each run to compare its results.
- This setting is switched off on this server.
- This service is missing from the run. · See all results
- Rule … of … · Underlying result · Finding · Accepted exception
- This rule is outside the current results. Choose a rule below or change the filters.

## 29 December 2026 · Service readings and reports

- The service list and app pages use the purpose published in the inventory.
- Version or image · Revision · Digest · Container health · Checked · Unavailable
- The collector supplies the reason for an unavailable reading and any backup note.
- Not yet checked · Monitor has no published report for these categories.
- A deployment shows its outcome and the sites that answered. It has no measured interruption time.

## Dashboard and detail pages

- The container count on the dashboard covers named services. The service
  inventory also shows containers outside the catalogue.
- The detail pages link to Overview, Resources, Services, Activity, Checks and Method.
- Running across … named services
- … of … containers running across … named services
- This snapshot leaves out … application changes.
- No changes are listed for this period.
- Recorded in the release history
- This scan has no result for this image. Severity counts are unavailable.
- Fixed versions · Not published
- The Lynis hardening index is … out of ….
- Open a hardening check to see each result and any published explanation.

## App declarations, updated 29 December 2026

- The collector read these requirements from the app image. They do not show which permissions the server has granted.
- Data class
- Outside services · None listed · Not recorded
- Email access requested
- Member groups
- Public paths
- Webhooks
- The app requests access to these outside services.
- The collector did not find a declaration for this app.

## Engineering dashboard, approved 10 December 2026

This section supersedes the wording of the layout, overview and resource
summaries listed below for the accepted design. The owner requested structured
engineering displays and accepted the resulting visual design and wording.

| Area | Accepted wording |
|---|---|
| Navigation | Server; Evidence; Reference; Availability; Public server evidence; View the JSON API; Measurement method; Skip to content; Contact. |
| Overview | Server telemetry; Overview; Resources, backups and the latest checks.; Resource history; Latest measurements; Sources and definitions. |
| Snapshot | Snapshot current; Collected …; the timestamp remains visible. Existing stale and unavailable warnings stay in full. |
| Metrics | CPU busy; Response time · p95; CPU capacity; Sample interval; Previous collection · CPU; Previous collection · peak memory; Collector cost; Not yet measured; available from the second run. |
| Measurement details | About these measurements; Every figure is measured on the shared server. Missing values remain explicit. CPU is the busy share of all cores together, so 100% means every core was busy. The collector's own cost is published from its second run onwards. |
| Audits | Audit results; All runs; Freshness; Failed: … · Errors: …; Result categories and provenance; A current run can contain failing checks.; View each check’s provenance and history. |
| Availability | External availability; Check history; Result; Last reported. The real measurement's label and value are preserved. |
| Evidence links | Explore the evidence; Load tests; Activity history; Data protection; Recovery drills; Costs. |
| Resources | Capacity and utilisation; Memory, CPU, load, swap, disk and containers over time.; Latest; Lowest; Highest; Sampling method. Existing missing-sample and aggregation explanations remain. |

## `internal/web/templates/layout.html`

`…` marks a value filled in when the page is drawn.

- This is a prototype. It is not yet approved to hold the sensitive information it is built for, so please do not enter any real details.
- Menu
- Overview
- Resources
- Apps
- Assurance
- Deployments
- Method
- …. For help, you can contact
- How the figures are measured
- The evidence as JSON
- Privacy

## `internal/web/templates/_monitor.html`

`…` marks a value filled in when the page is drawn.

- These figures were collected …, at ….
- These figures are out of date. The collector last published them …, at …, and new figures are expected every … seconds. Monitor shows the last figures it has rather than estimates.
- Monitor has no evidence to show at the moment. …
- of …
- Current
- Out of date
- Not yet checked

## `internal/web/templates/overview.html`

`…` marks a value filled in when the page is drawn.

- The server, as measured
- Every figure on these pages was measured on the shared server itself, and each one shows when it was measured. A figure that nothing measures yet is shown as not yet measured, never as an estimate.
- Now
- The server has …. CPU is the busy share of all cores together, so 100% means every core was busy.
- The resources page shows the last hour, day and week.
- On its previous run, the collector that gathers these figures used … ms of CPU time and at most … MiB of memory.
- The collector's own cost is published from its second run onwards.
- Checks run against the server
- Each kind of check is listed on its own, with its own date. Monitor never adds them into a single score.
- Check
- State
- Last completed
- Pass
- Fail
- Error
- Not checked
- Not applicable
- Accepted exception
- No run yet
- See each check's provenance and history

## `internal/web/templates/resources.html`

`…` marks a value filled in when the page is drawn.

- Resources
- These charts show the server's memory, CPU, load, swap, disk and containers over time, from the collector's own samples.
- Last hour
- Last day
- Last week
- Latest …. Lowest …, highest ….
- No sample in this window has a value.
- … to …. Each point is the mean of the samples taken ….Each point is one sample, taken …. … of … points have no sample, and are left as gaps.
- The collector has not kept enough samples for this window yet.

## `internal/web/templates/services.html`

`…` marks a value filled in when the page is drawn.

- Apps
- This page shows each app on the server, by its catalogue name, with the memory its containers use and how often they have restarted.
- App
- State
- Containers running
- Memory
- Restarts
- Stopped for lack of memory
- Running
- Not running
- Not on this server
- … of …
- Other containers
- … Containers that are not in the catalogue are counted together as other containers, by number and total memory only.
- The collector could not read the containers on its last run, so no app figures are shown.

## `internal/web/templates/assurance.html`

`…` marks a value filled in when the page is drawn.

- Assurance
- Each check below ran against a named target, at a recorded time. The checks are kept apart, each with its own results, and are never added into a single score.
- Checked:
- Last completed:
- Last collected:
- The server's configuration changed after this run began, so the run may not describe the server as it is now.
- This check is expected at least every … seconds, and its last completed run is older than that.
- The newest results for this check were refused when they were collected. … The last run that was accepted is shown instead.
- See every result in this run
- Earlier runs (… in all)
- Superseded
- The collector has looked for results for this check, and has found none it could accept. …This check has not run against this server yet. When it does, its results will appear here with the date it ran.

## `internal/web/templates/run.html`

`…` marks a value filled in when the page is drawn.

- Back to every check
- This run's results are published exactly as the collector recorded them. The run never changes once published, and its address stays the same.
- The server's configuration changed after this run began, so the run may not describe the server as it is now.
- This run did not complete. Its results are incomplete and are shown as recorded.
- Where the results come from
- Run:
- Checked:
- Tool:
- Benchmark:
- …, content …
- Tailoring:
- SHA-256
- Not recorded
- Component:
- …, commit
- Started:
- …Not recorded
- Completed:
- Collected:
- Source:
- … The hash lets an operator match this run to the original kept on the server. It is not a certification, and it does not prove the results were not changed.
- Results
- … of … rules that were evaluated passed. …
- Every result
- Rule or check
- Result
- Why it is accepted
- Found: …
- …Recorded in the scaffold's register
- No result in this run has that category.
- This run as JSON

## `internal/web/templates/deployments.html`

`…` marks a value filled in when the page is drawn.

- Deployments
- Each row shows a deployment attempt, its outcome and how many sites answered.
- Recorded at
- Outcome
- Sites answering
- Release
- Live, and every site answered
- Rolled back to the previous release
- Live, but a site did not answer
- The containers did not start
- Containers recreated
- No outcome recorded
- Withheld
- This server does not publish its release identifiers.
- No deployment is recorded yet.
- This server does not yet record its deployments for Monitor.
- The collector could not read the deployment record on its last run.

## `internal/web/templates/method.html`

`…` marks a value filled in when the page is drawn.

- How the figures are measured
- Monitor reads one folder that a small collector on the server writes. Monitor cannot reach the server's own files, start a check or run a command.
- Collection
- The collector runs every 30 seconds at the lowest priority. It reads the kernel's memory, CPU and load figures, measures each disk, and reads each container's memory from the kernel's control groups. It never uses the Docker socket. It then reads the results that the server's own scheduled checks have already written. It writes a new snapshot of the figures, and Monitor checks every file in the snapshot against its recorded hash before using it.
- A snapshot counts as current for three collection intervals. After that, every page says the figures are out of date and shows the last ones it has. If the newest snapshot fails its check, Monitor keeps showing the previous one and says so.
- Units
- Memory is in mebibytes. Available memory is the kernel's estimate, which counts reclaimable cache as available. An app's memory is what its containers use, less the file cache the kernel would reclaim first, as
- docker stats
- reports it.
- CPU is the busy share of all cores together over the interval between two readings, so 100% means every core was busy. Load is divided by the number of cores, so 1 per core means as much work was waiting as the cores could run.
- The history keeps each sample for an hour, the mean of each five minutes for a day, and the mean of each hour for a week. A period with no sample is drawn as a gap.
- Traffic
- Requests, response times and failed requests will come from the proxy's access log. The collector does not read that log yet, so these figures are shown as not yet measured.
- Checks
- Each result is one of six categories: pass, fail, error, not checked, not applicable or accepted exception. An accepted exception keeps the result the check found, and names the section of the scaffold's register that accepts it. A count is never moved from one category to another, and checks of different kinds are never added together.
- Scanner messages, the server's name and addresses, file paths and the settings a check found stay on the server for its operators.
- What is kept private
- No page or API answer holds an IP address, a visitor's activity, a server name or address, an account name, a file path or a secret. An app outside the catalogue is counted with the other containers, by number and memory only.
- The collector's own cost
- Each snapshot records the CPU time and peak memory of the collector's previous run, and the overview shows them, so the cost of measuring is published beside the measurements.
- The API
- The same figures are available as versioned JSON, with units, times and freshness, at
- /api/monitor/v1/summary
- /history
- /services
- /deployments
- and
- /assurance
- . A run's results are at
- /api/monitor/v1/assurance/
- followed by the check and the run.

## `internal/web/templates/privacy.html`

`…` marks a value filled in when the page is drawn.

- Privacy
- Monitor holds no information about the people who read it. Its pages and its API show figures about the server only, and Monitor does not ask anyone to sign in.
- The server's proxy records each request in its access log, as it does for every site on the server. Monitor does not read that log.
- If you have a question about your information, you can contact

## Backups, on the overview (`overview.html`)

- Backups
- Service · Last successful backup · Within its limit
- … h ago
- Yes, within … h
- No, the limit is … h
- This server does not publish its backup times.
- The collector could not read the backup records on its last run.

## `internal/web/format.go` and `handlers.go`

- Overview cells: Memory available · CPU busy, all cores · Load per core · Containers running · Disk in use, … · Requests per second · Response time, 95th percentile · Requests that failed · "… of …" after a value
- Page titles: Overview · Resources · Apps · Deployments · Assurance · How the figures are measured · Privacy · Assurance run
- Result categories: Pass · Fail · Error · Not checked · Not applicable · Accepted exception
- A metric with no value: Not yet measured · Not published · Unavailable
- Ages: less than a minute ago · 1 minute ago · … minutes ago · 1 hour ago · … hours ago · … days ago
- Units: … MiB · … GiB · …% · under 1% · 1 core · … cores · … ms · … h
- Targets: The live demonstration server · The live server · A fresh test machine built with the scaffold · A CI build · A synthetic check against the deployed release · Not recorded
- Chart labels: Memory available · CPU busy, share of all cores · Load per core · Swap in use · Disk in use · Containers running
- Chart steps: every … seconds · every … minutes · every … hours
- API refusals (JSON): window must be 1h, 24h or 7d · no such run

## `internal/evidence/source.go` (shown in the freshness message)

- No evidence folder is configured.
- The collector has not published any evidence yet.
- The newest evidence could not be verified, so the previous snapshot is still shown.
- The newest evidence could not be verified, so none is shown.

## Published by the collector and shown by Monitor

Suite titles: Ubuntu CIS host · Live-state checks · Scaffold conformance · Docker host benchmark · Container policy · Authentication (Interlock) · OpenSCAP scan

Live-state check titles:

- The loaded audit rules match the rules on disk, and are locked
- The audit rules on disk match their sources
- Every kernel setting on disk is the running value
- The running SSH server enforces the scaffold's policy
- The sign-in stack locks out repeated failures
- Scheduled jobs run with no credential failures
- A test account is locked after repeated wrong passwords
- A console session opens and closes
- Every AppArmor profile is enforced
- The sign-in banner names no operating system
- The firewall denies by default and accepts no discovery traffic
- The administrator account signs in with its key
- The deploy account can run only the deploy wrapper
- SSH refuses password sign-in
- SSH refuses root sign-in
- Containers cannot reach the host itself
- Containers reach only the allowlisted outside services

Conformance titles: Timer … is installed, enabled and on schedule · The host layer matches the deployed scaffold

Exception: Expected by the scaffold's results register (the rule map's own section titles come from the scaffold's register and are not new).

Withheld notes:

- Scanner messages, target names and addresses, paths and settings found are kept on the host for operators.
- Each check's detail and the host's marker files are kept on the host for operators.
- Each check's detail is kept on the host for operators. The completion time is when the results were written.
- … checks with unrecognised names were left out. · … lines that were not results were left out.

Score note: Rules that do not apply, rules not checked and accepted exceptions are left out of both numbers, and are listed with their results.

Refusal reasons:

- The results were larger than the collector accepts.
- The results were not in the expected format.
- The collector was not allowed to read the results.
- The results could not be read.
- The run could not be stored.

Gaps:

- The kernel's memory figures could not be read.
- The kernel's CPU counters could not be read.
- The CPU counters did not advance between two readings, so no share could be worked out.
- The load average could not be read. · The core count could not be read.
- This filesystem does not count inodes. · The filesystem could not be measured.
- Container metadata could not be read.
- No running container's memory could be read. · The app has no container on this host. · No other container is running.
- Request aggregates from the proxy's log are not collected yet.
- No successful backup is recorded.
- No load probe ran during this deploy.

Accounting notes:

- Available memory is the kernel's MemAvailable estimate, which counts reclaimable cache as available. App memory is each container's cgroup usage less its inactive file cache, as docker stats reports.
- CPU is the busy share of all cores together over the interval between two readings, so 1 means every core was busy.

Deployment outcomes (shown through Monitor's own labels): Live, and every site answered · Rolled back to the previous release · Live, but a site did not answer · The containers did not start · Containers recreated · No outcome recorded · Withheld

## Observatory's evidence pages (added 2026-12-07, approved by the owner, 2026-12-07)

These pages read the evidence records, the operational timeline and the traffic figures. `…` marks a value filled in when the page is drawn.

### `internal/web/templates/app.html`

- Apps
- App
- This page shows what the app uses, what it runs, what it declares it may do and the evidence recorded about it.
- Running
- State
- Not running
- Not on this server
- Unavailable
- … of … containers
- Running since
- Not recorded
- Version
- Withheld
- image
- Last backup
- … ago
- limit … h
- What the app declares
- The app's image carries this declaration, and the server checks it before the app is deployed.
- Data the app holds
- Outside services
- None
- Sends email
- Roles
- Groups it reads
- Pages open to anyone
- Signed deliveries accepted
- The app may call these outside services, and the server refuses any other:
- The app declares no outside service, so it cannot call one.
- The app's declaration was not in the expected format, so none of it is shown.
- The app's image carries no declaration.
- The collector that published these figures does not record declarations.
- Limits
- Read-only file system
- Cannot gain privileges
- Every capability dropped
- The collector that published these figures does not record limits.
- Update history
- When
- What
- Outcome
- Evidence
- The update history is not recorded yet.
- Evidence about this app

### `internal/web/templates/record.html`

- Evidence record
- Outcome
- Recorded
- Not recorded
- Observed
- Source
- Where
- Release
- version not recorded
- Category
- This record was made against a different release from the one the app runs now.
- The release this record was made against cannot be compared with the one running now, because the running release is not published.
- A newer record supersedes this one. Both are kept.
- Method
- Results
- Not counted. This check did not count results.
- Figures
- From the output
- Evidence
- Corrections
- …: … was corrected, because …

### `internal/web/templates/_records.html`

- A different release
- Release cannot be compared
- Superseded
- , a record of that moment
- , past its freshness limit
- Not yet checked
- Claim
- Outcome
- Results
- Observed
- Where
- Release
- … passed, … failed, … errors
- Not counted
- Not recorded
- , version not recorded
- No evidence record has been published yet.
- : withheld. …
- SHA-256
- (… that day
- , from …
- release
- Drill record
- Rejected build record
- Signed identity check
- Enforced
- Warns only
- The app logs an unsigned identity but still accepts it.
- Off
- The app does not check the sign-in service's signature.
- Not reported

### `internal/web/templates/security.html`

- How the club's data is protected
- Each claim below is one check, with what it covered, how it was made, when, against which release and what it found. The claims are listed in eight categories and are never added into a single score.
- Not yet checked. No claim in this category has been published.

### `internal/web/templates/drills.html`

- Could the club survive losing its server?
- A recovery drill rebuilds the club's server on a disposable machine from its backups and checks that the apps work. Every attempt is listed, including the attempts that failed.
- Drill
- Outcome
- Run
- Figures
- Not measured
- A drill runs on a disposable server, never on the club's own, so the club's apps stay available throughout. A figure that a drill did not measure is shown as not measured.
- Recovery drills are not recorded yet.

### `internal/web/templates/timeline.html`

- Backbar at work
- This page lists the work done on the club's server, newest first: deploys, backups, host maintenance, updates that were held back, recovery drills and builds the platform refused. Failures stay listed beside the successes.
- collected.
- unavailable on the last run.
- not recorded. …
- The collector on this server does not publish its operational timeline yet, so only drills and refused builds are listed.
- When
- What
- Outcome
- Evidence
- The work done on the server is not recorded yet.

### `internal/web/templates/costs.html`

- What this costs
- Each line comes from an invoice or a provider's billing for the month. The ordinary cost of running the club is kept apart from the extra cost of testing it in public, so the testing never makes an ordinary installation look dearer than it is.
- The ordinary ledger has no lines for this month.
- Amounts are shown in each invoice's own currency. A month's total is shown only when every line in that ledger is recorded in one currency. Backbar itself is free, open-source software.
- The costs are not recorded yet.
- Running the club
- Testing the demonstration in public
- Line
- Amount
- Source
- Not recorded
- Total
- Not totalled
- Every line is recorded.
- One line is
- … lines are
- not recorded yet.
- The lines are in different currencies: ….

### `internal/web/templates/load.html`

- Can one small server cope?
- Two kinds of evidence answer this, and they are kept apart. Benchmark runs put a measured, synthetic load on an identical disposable server. Live traffic is the real use of the club's own server.
- Benchmark runs on a disposable server
- Each run used synthetic members on a disposable server built like the club's, never the club's own server. Each run's record names its request mix, think time, duration and hardware.
- No benchmark run has been published yet.
- Live traffic on the club's server
- Requests through the server's proxy over the last 24 hours, up to …. An app with fewer than … requests in the window is counted with other requests, and a figure from fewer requests than that is not published.
- App
- Requests
- Per minute
- Failed
- p50
- p95
- p99
- No 24-hour window of traffic is published yet.
- The collector could not read the proxy's log on its last run, so live traffic is unavailable.
- Live traffic is not measured yet. …
- Live traffic is not measured yet. The collector on this server does not read the proxy's log.
- Other requests
- All requests

### `internal/web/templates/outside.html`

- Checked from outside the server
- An independent availability checker, which runs away from the club's server, asks the club's site for a page at a fixed interval and records whether it answered. The server cannot hide its own outages from this record.
- The latest record
- The checker has not reported within its expected interval, so this record is out of date. Its last figures are shown, not current ones.
- The full record, with its method and evidence
- Earlier records
- The independent availability checker's history is not recorded yet.

### The pages' headings in the menu and on the overview (`layout.html`, `overview.html`)

- Load
- At work
- Protection
- Drills
- Costs
- Checked from outside the server
- An independent availability checker last reported ….
- See the checker's history
- More evidence
- Can one small server cope?
- Backbar at work
- How the club's data is protected
- Could the club survive losing its server?
- What this costs
- Signed identity check (a column on the apps page)

### Words chosen in code (`internal/web/records.go`, `internal/web/observatory.go`)

- A record's outcome: Passed; Failed; Passed, but out of date; Result unknown; Not yet checked; Refused as intended; Not refused.
- Where a record was made: The live server; The demonstration; A disposable drill server; Continuous integration; A local development machine.
- Its traffic: Real use; Synthetic, made by the test; No traffic.
- Information an app holds: No personal information; Personal information; Health information.
- Yes; No; Not recorded; Not measured; No limit set.
- The eight categories and what each covers: Host hardening (The CIS baseline and its documented exceptions.); Container isolation (Containment test results.); Authentication (The sign-in service's stateful and exhaustive policy tests.); Application authorisation (Record ownership and role regression tests.); Supply chain (Image digests, signatures and dependency scans.); Cryptographic readiness (The algorithm inventory and active negotiation checks.); Secrets management (Encryption, scanning and rotation tests.); Recovery (Backup verification and destructive rebuilds.).
- Timeline events: Deployment; Backup; Backup check; Restore drill; Host maintenance; Security updates; Vulnerability scan; CIS host scan; Conformance check; App updated; A person acted on the server.
- Timeline outcomes: Succeeded; Failed; Rolled back to the previous release; Held for a person; Recorded.
- What a person did (from the interventions ledger): A person confirmed an upgrade step and let the host update go ahead. A person retried a host update that had failed. A person held back the automatic host updates. A person deployed a release by hand. A person rolled back a release by hand. A person ran the host configuration by hand. A person released the host configuration lock by force. The server was reset from outside after it stopped responding.
- How a cost was taken: The month's invoice; Metered billing for the month; A yearly charge, divided by twelve; Free, open-source software.
- Timeline sources: Deploys; Scheduled jobs; Interventions; App versions.

### Added with the demonstration fixture (approved by the owner, 2026-12-07)

- The app's main container is not running, so its declaration is not shown. The container stopped at ….
- Last seen running

### Where each cost figure came from (`costs.html`, `records.go`): approved by the owner, 2026-12-08

Drafted by the coordinator, relayed by lead-demo, and approved by the owner
exactly as drafted on 2026-12-08. They replace "How a cost was taken" and the costs page's lede
and note above. `<date>` is each record's read time, such as 8 December 2026.

- Each line comes from billing data, a spend ledger or a published price, as its source says.
- These figures come from billing data and published prices, not from invoices. Backbar's maintainer can replace each figure with its invoice. Amounts are shown in each line's own currency.
- The month has not ended, so there is no total yet.
- No charge; No cost.
- The month's invoice.
- Metered billing for the month, read on <date>.
- A yearly charge, divided by twelve, read on <date>.
- Backbar is free, open-source software.
- This figure comes from the drill servers' spend ledger, read on <date>.
- This figure comes from the AWS bill, read on <date>, and covers only the demonstration's own bucket and tagged resources.
- This figure comes from the provider's billing data, read on <date>, and is not an invoice.
- GitHub does not charge for Actions on public repositories, according to its published pricing, read on <date>.
- This figure is one twelfth of the registrar's published yearly price, read on <date>, and is not an invoice.
- This figure is the provider's published list price, read on <date>, and is not an invoice.
- Not recorded. The demonstration's share of the AWS bill cannot be separated from the other servers on the same account. (A reason, carried in the cost record itself.)
- Not recorded. The demonstration has no off-site backups yet, so it has no backup storage to pay for. (A reason, carried in the cost record itself.)
- Not recorded. The demonstration sends no email outside the server, so it has no email charges. (A reason, carried in the cost record itself.)
- The monitoring line: the value "No charge", with the note "The availability checker runs on hardware that Backbar's maintainer already owns, so it adds no cost."

### The availability record's words (written by Machine's availability-fetch role): approved by the owner, 2026-12-08

- Subject: The public pages, checked from outside the server.
- Method: An independent availability checker, run away from the server, asks for the public pages at a fixed interval and records whether every one answered. The figures cover the period shown, at most the last 30 days; a check that is missing from the checker's history counts as not checked, never as answered.
- Measures: Period covered; Checks expected; Checks made; Checks not answered; Share of expected checks made; Share of expected checks answered; Longest run of checks not answered; Check interval.

## Local measurement panels on Overview and Apps

These panels appear only on loopback with `?live=1`. The following wording
covers the local demonstration.

- Live measurements. Monitoring traffic. Club activity. Monitor process.
- Recent measurement values. Recent live measurements, newest first. Measurement time (UTC).
- Successful Club GETs. Club rate. Mean handling time. Interval. Monitor process CPU. Go runtime memory. All live streams.
- Live measurements are off. Connecting to live measurements. Live measurements are connected. Measurements are updating by periodic refresh.
- Live measurements are [stale, unavailable, disconnected or paused]. Any values shown are previous measurements.
- Club measurements unavailable. Waiting for a complete interval. No requests to time. Handling time unavailable. Stream traffic unavailable.

- Live activity. Start live measurements. Stop live measurements.
- The app inventory above is a collector snapshot. Refresh the page to check for a newer inventory.
- Last sample [measurement time] UTC.
- Successful Club GET requests. The rate includes public assets and excludes Monitor requests.
- Monitor stream traffic. This counts event data only. It excludes headers and transport overhead.
- [Rate] GETs/s over [interval] ms. Mean handling time [duration] ms.
- [Rate] B/s across all live streams. [Count] bytes written over [interval] ms.

## Dashboard and Apps inventory

- Age at page load [seconds] s. Latest recorded container [start or stop] · [service] · [time].
- [Service] was not running at collection. Check [service] in Apps.
- [Service] backup overdue at collection. Last success [age] earlier. Limit [hours]. View backups.
- The collector groups containers by service. Each row shows the state and resources of one group.
- Example sites in this group. The collector reports resources for their shared service.
- Containers outside the catalogue are counted together. Sites sharing a service share its resource figures.
- State, containers running, memory, restarts, stopped for lack of memory and signed identity check. Other containers show only containers running and combined memory.

### Running at collection

- [Count] containers · [count] in named services and [count] in Other containers.
- Running service groups · [count]. Running applications in the catalogue · [count]. Each running application counts once, including when it uses several containers.
- The collector counted every running service group as an app. An application-only count is unavailable.
- The collector did not confirm how applications were counted.
- These rows match the Overview total for this snapshot. Running state does not verify health. Other containers have no public breakdown.
- Container totals could not be reconciled. Check the snapshot time, service rows and Overview before using the count.

### What changed

- Service readings from [earlier time] to [current time].
- Containers running changed from [running] of [total] to [running] of [total]. The restart counter changed from [earlier value] to [current value].
- The comparable container counts and restart counters were unchanged.
- Some services or counters could not be compared. No service has two comparable readings.
- Current service readings are unavailable. No comparable earlier service reading is available.
- The snapshot is stale. Current changes are unknown.

### Overview refresh

- Sample age [seconds] s
- Refresh unavailable. Monitor will try again at the next check.
- Snapshot stale
