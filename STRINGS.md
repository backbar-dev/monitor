# Strings awaiting the owner's approval

Every user-facing string Monitor adds to the Gas template is listed below, with the strings the collector (backbar-dev/monitor-collector) publishes that Monitor shows. All of them are drafts until the owner says yes.

Status: **draft, not approved.**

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
- This page lists each time a new release went live on the server, with the outcome its deploy recorded.
- Went live
- Outcome
- Sites answering
- Release
- Interruption
- Live, and every site answered
- Rolled back to the previous release
- Live, but a site did not answer
- The containers did not start
- Containers recreated
- No outcome recorded
- Withheld
- Interruption is shown only where a load probe measured it during the deploy. No deploy is described as uninterrupted without that measurement. This server does not publish its release identifiers.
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
