# Monitor

Monitor is the component of Backbar that reads and shows evidence, and never decides or changes anything. It is a Gas app, and
[How it fits together](https://github.com/backbar-dev/machine/blob/main/design-docs/how-it-fits-together.md) describes the whole platform.

Monitor shows what the shared server measures about itself, and the results
of the checks run against it, each with the time it was measured and where it
came from. It runs on its own address (monitor.<domain>) and serves
versioned JSON at `/api/monitor/v1/` and pages at `/` from the same
model, lets one website read the API from a browser (`SITE_ORIGIN`), reads only the snapshot folder the host's
collector writes (`backbar-dev/monitor-collector`), and is public with no
sign-in. `design-docs/` sets out its decisions, its view matrix and its
privacy practices. [Monitor wording](STRINGS.md) records the text used in the interface.

To run it locally against the fixture snapshot:

```sh
EVIDENCE_DIR=internal/evidence/testdata/evidence make run
```

then open `http://127.0.0.1:8080/`. To see the evidence pages
(an app's page, Backbar at work, What this costs, Can one small server
cope?, the drills, How the club's data is protected and Checked from
outside the server) with fixture records of every kind, run with
`EVIDENCE_DIR=internal/evidence/testdata/observatory` instead. Every record
in that folder is a fixture, named `fixture-…`, and describes no real check. The theme follows your
device, light or dark; `TestThemeContrast` checks both themes against WCAG
2.2 AA.

The app was started from
[Gas](https://github.com/backbar-dev/gas) and runs on
the vps-scaffold platform. The shared parts come
from [Circuit](https://github.com/backbar-dev/circuit), which Renovate
keeps up to date.

## Working on the app

Use Git, `make` and the Go toolchain named in [go.mod](go.mod). Docker
runs the image checks in `make ci`. The browser check uses Python and Playwright.

- Open the fixture preview above to see the public pages. You can read
  them without choosing an identity.
- Read [AGENTS.md](AGENTS.md) and [the security rules](docs/SECURITY.md).
  The [recipes](docs/RECIPES.md) trace a reading and link to the Gas examples.
  With the [Backbar CLI](https://github.com/backbar-dev/cli), run
  `backbar guide monitor` for the component and `backbar guide engineering`
  for the [shared workflow](https://github.com/backbar-dev/engineering).
- Before each push, run `make generate` and commit what changed, then run
  `make ci`, which runs everything CI runs and lists anything it skipped.

## Keeping the app up to date

Updating Circuit in `go.mod` changes the library the app uses. To run the
GitHub checks from the same release, set the Circuit `uses:` lines in
`.github/workflows/ci.yml` and `.github/workflows/mutation.yml` to that
release’s full commit SHA.

Renovate proposes updates and can merge patch releases of Circuit’s Go
module once CI passes. Review and merge minor and major releases and
changes to either workflow. If CI reports a generated file has changed,
run `make generate` on the update branch, commit the changes and push them.

For a repository under your own account, install the [Renovate GitHub
app](https://github.com/apps/renovate). For a repository in the server
organisation, ask the platform owner to add it to the update bot.

## Commands

| Command | Does |
|---|---|
| `make run` | Runs the app locally with the dev sign-in stand-in |
| `make test` | Vets and tests the code |
| `make lint` | Runs formatting, staticcheck, govulncheck and the platform's checks |
| `make ci` | Runs everything CI runs: lint, the race tests and `make check-generated`, then gitleaks, the image, the locked-down probe and kitgate when Docker is running, and kitmutate |
| `make generate` | Regenerates the stylesheet, the Caddy snippet, the connections page and the records page |
| `make check-generated` | Fails when `make generate` would change a committed file, as CI does; if it fails, check the diff it prints and commit it |
| `make pack` | Copies the brand pack that `brand/brand.yaml` names into `brand/pack/`; run `make generate` after it |
| `make image` | Builds the container image |

## Deploying

CI publishes Monitor’s image on `main`. The platform owner
[installs Monitor and then enables the host collector](docs/DEPLOYING.md).
[Check for a new reading](docs/RECIPES.md#trace-a-reading-through-monitor)
before relying on the figures.
