# Conventions

## How a feature is put together

A feature usually touches four places, in this order.

1. **The store.** Add a file under `internal/store/` for the new concern,
   with a migration if the schema changes. Functions take a `context.Context`
   and return plain structs. Write a test in `store_test.go` style, against a
   temporary database.
2. **The route.** Register it in `Routes` in `internal/web/server.go` with
   its access level, then run `make generate`.
3. **The handler.** Add it to `internal/web/handlers.go`, or to a new file
   named after the area of the site. Use `gateway.From(r.Context())` if it
   needs an identity. Render a page with `s.render`.
4. **The template.** Define `content` in `templates/<name>.html`. Each page
   includes shared templates from `templates/_<name>.html`.

## Forms

Keep forms usable without JavaScript. Give each form a `method` and an
`action` and validate input on the server. For a filtered list, follow
`packages.go`. Return the full page on a normal visit or history restore.
Use `s.renderPartial` for the requested htmx results only.

## Times and text

- Store times as RFC 3339 strings in UTC. Show them in the app's time zone
  with the `date` template function. The time zone is the `TZ` setting in
  the `Dockerfile` (UTC unless you change it, such as to `Europe/London`);
  `make run` uses your computer's zone unless you set `TZ`.
- Store text as the person typed it, trimmed. Escaping happens in the
  template, never before saving.

## Tests

- Store tests use a temporary SQLite file.
- Web tests build the server with a temporary store and send requests with
  the `Remote-*` headers set, as `web_test.go` does. Test each route as
  someone who should be admitted and as someone who should not.
- `e2e/browser_check.py` opens the listed pages in a browser and fails on
  anything the CSP blocks. Add each new page to its `PAGES` list.

## Layout

Monitor uses a sidebar on wide screens and a horizontally scrolling navigation
row on narrow screens. Panels become a single column at phone width. Check a new page at
390 pixels wide; the browser check fails on any page that scrolls sideways.
Tables may scroll within their own container. See `docs/DESIGN.md` for the
shared Label layout and review guidance.
