# Monitor

Monitor is the component of Backbar that reads and shows evidence, and never decides or changes anything. It is a Gas app, and
Machine’s `design-docs/how-it-fits-together.md` describes the whole platform.

Monitor shows what the shared server measures about itself, and the results
of the checks run against it, each with the time it was measured and where it
came from. It runs on its own address (monitor.<domain>) and serves
versioned JSON at `/api/monitor/v1/` and pages at `/` from the same
model, lets one website read the API from a browser (`SITE_ORIGIN`), reads only the snapshot folder the host's
collector writes (`backbar-dev/monitor-collector`), and is public with no
sign-in. `design-docs/` sets out its decisions, its view matrix and its
privacy; `STRINGS.md` lists its wording, which awaits the owner's approval.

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
vps-app-template and runs on
the vps-scaffold platform. The shared parts come
from Circuit, which Renovate
keeps up to date.

Read the [Backbar engineering handbook](https://github.com/backbar-dev/engineering) for the shared workflow. With [Induction](https://github.com/backbar-dev/cli) installed, run `backbar guide monitor` and `backbar guide engineering`.

## Working on the app

You need Git, Go 1.21 or later and `make`. The `toolchain` line in `go.mod`
names one exact Go release, which Go downloads the first time it runs; every
`make` target, every checking tool and the Dockerfile's build stage use that
release. Docker is needed only to build the image and run `make ci` in full,
and Python with Playwright only to run the browser check.

- Run the app with `make run`, then open
  `http://127.0.0.1:8080/dev/identity` and choose who you are signed in as.
  Enter the roles that person holds in the app, separated by commas, such as
  `user` or `user,admin`. This stand-in for the sign-in service exists only
  in the local build.
- If you work with an AI assistant such as Claude Code, ask it to read
  `AGENTS.md` first; the rules there are the ones CI enforces.
  `docs/RECIPES.md` has worked examples of the usual changes, and
  `docs/SECURITY.md` sets out what keeps the app safe.
- Before each push, run `make generate` and commit what changed, then run
  `make ci`, which runs everything CI runs and lists anything it skipped.

## Keeping the app up to date

Renovate proposes each new version of `vps-app-kit` as a pull request. Patch
releases merge on their own once CI passes; minor and major releases, and the
CI workflow, wait for you to merge them. If such a pull request fails because
a generated file changed, run `make generate`, commit, and push to its
branch. If the repository is under your own account rather than the
organisation that holds the server's apps, install the Renovate GitHub app
(github.com/apps/renovate) on it; otherwise ask the platform owner to add it
to the update bot.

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

CI publishes the image on every push to `main`. The platform owner puts it
on the server; `docs/DEPLOYING.md` sets out what you send them and what they
do with it.
