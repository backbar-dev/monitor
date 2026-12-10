# Monitor design

Monitor presents server measurements and evidence. Its engineering pattern is
maintained in Label. General design guidance belongs there, rather than in a
second app-specific style guide.

- [Shared principles and the whitespace/UX review](https://github.com/uppertoe/vps-site-brands/blob/v0.4.0/design-docs/design-principles.md)
- [Shared elements and their markup](https://github.com/uppertoe/vps-site-brands/blob/v0.4.0/ui/COMMON.md)
- [Engineering pattern](https://github.com/uppertoe/vps-site-brands/blob/v0.4.0/ui/README.md)
- [Structure, pack support and the showcase trial](https://github.com/uppertoe/vps-site-brands/blob/v0.4.0/design-docs/label-structure.md)

These links name the Label release pinned in `go.mod`. Keep the documentation
links and generated stylesheets aligned with that dependency.

## What Monitor owns

Monitor owns its labels, routes, evidence interpretation and page composition.
Keep the real data sources, provenance and timestamps intact when changing
presentation. A recent collection does not mean a check passed. Show failures
beside audit names so the first visible table columns on a phone retain them.
Missing values stay explicit. Collector cost refers to the previous collection.

The app currently uses its own palette from `brand/brand.yaml`, not a named pack.
The engineering pattern supplies responsive navigation, metric grids, tables and
chart panels. The owner accepted the visual design and wording on 10 December
2026. Preview evidence is synthetic; deployment is tracked separately.

## Assets and adoption

Load `brand.css`, `app.css`, Label's `common.css`, then `engineering.css`.
`bb-engineering` on the body opts in. `brand/gen` copies both Label stylesheets
unchanged into the embedded, fingerprinted assets. Do not edit those copies.
The exact-copy test and `make check-generated` cover both files. Generate them
from the published Label version pinned in `go.mod`.

The existing app stylesheet still supplies components that have not been moved
to Label, including warnings, badges and chart drawing. Primary/destructive
controls and forms keep their existing contracts. The `/elements` page contains
legacy app elements; it is not the proposed Label showcase and does not prove
that every pack or pattern is supported.

## Review a page change

Use Label's review recipe, then check Monitor's real templates with synthetic
fresh, stale, missing and failed evidence. Review light and dark at phone,
tablet and wide widths. Keep table scrolling local, verify the active time-window
marker, and inspect enlarged/respaced text and keyboard focus. Run the affected
rendering/state regressions and asset-copy checks. Save the source revision and
observations in the development trial; screenshots alone do not establish a
usability improvement or release acceptance.
