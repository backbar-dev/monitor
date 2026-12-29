"""Check listed pages at desktop and phone widths, including the dev-only /elements.

Fail on CSP violations, console errors, failed requests and page overflow.
Add each new page to PAGES.

    make run
    python3 e2e/browser_check.py http://localhost:8080

Needs: pip install playwright && playwright install chromium
"""

import sys

from playwright.sync_api import Error as PlaywrightError
from playwright.sync_api import TimeoutError as PlaywrightTimeout
from playwright.sync_api import sync_playwright

BASE = (sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8080").rstrip("/")
DETAIL_PAGES = {
    "/system/": "System and scheduled work",
    "/packages/": "Packages",
    "/updates/": "Update history",
    "/vulnerabilities/": "Image vulnerabilities",
}
PAGES = [
    "/",
    "/resources/",
    "/resources/?window=1h",
    "/services/",
    "/assurance/",
    "/deployments/",
    "/method/",
    "/privacy",
    "/elements",
]
PAGES.extend(DETAIL_PAGES)
# Pages that must refuse, and show the app's error page while doing so.
REFUSED = {"/assurance/cis-host/not-a-run/": 404}
PAGES += list(REFUSED)
WIDTHS = [1280, 390]


def detail_problem(page, path):
    """Exercise CI's empty server, the older fixture and a populated snapshot."""
    main = page.locator("main")
    api = "/api/monitor/v1" + path.rstrip("/")
    response = page.request.get(BASE + api)
    if response.status != 200:
        return f"{api} answered {response.status}"
    evidence = response.json()
    if evidence["snapshot"]["id"] is None:
        if not main.get_by_text("Monitor has no evidence to show").is_visible():
            return "missing warning for an unverified snapshot"
    elif evidence["data"] is None:
        if not main.get_by_text("This server does not publish these details.", exact=True).first.is_visible():
            return "missing message for unpublished details"
    elif not main.locator(f'a[href="{api}"]').first.is_visible():
        return "missing link to the published reading"


def main():
    problems = []
    with sync_playwright() as p:
        browser = p.chromium.launch()
        for width in WIDTHS:
            for path in PAGES:
                ctx = browser.new_context(viewport={"width": width, "height": 900})
                page = ctx.new_page()
                seen = []
                page.on("console", lambda m: seen.append(f"console {m.type}: {m.text}") if m.type in ("error", "warning") else None)
                page.on("pageerror", lambda e: seen.append(f"page error: {e}"))
                page.on("requestfailed", lambda r: seen.append(f"request failed: {r.url} ({r.failure})"))
                resp = page.goto(BASE + path)
                page.wait_for_load_state("networkidle")
                want = REFUSED.get(path, 200)
                if resp is None or resp.status != want:
                    seen.append(f"status {resp.status if resp else 'none'}")
                overflow = page.evaluate("document.documentElement.scrollWidth > window.innerWidth")
                if overflow:
                    seen.append("the page scrolls sideways")
                if path == "/":
                    details = page.get_by_role("navigation", name="Server details")
                    for target in DETAIL_PAGES:
                        if not details.locator(f'a[href="{target}"]').is_visible():
                            seen.append(f"no visible link to {target}")
                if path in DETAIL_PAGES:
                    heading = page.locator("main").get_by_role("heading", level=1, name=DETAIL_PAGES[path], exact=True)
                    if not heading.is_visible():
                        seen.append(f"missing heading {DETAIL_PAGES[path]!r}")
                    problem = detail_problem(page, path)
                    if problem:
                        seen.append(problem)
                if want != 200:
                    # The browser logs the page's own refusal; that is the point.
                    seen = [s for s in seen if f"status of {want}" not in s]
                    if not page.locator("main h1").count():
                        seen.append("the refusal is not the app's error page")
                problems += [f"{path} at {width}px: {s}" for s in seen]
                ctx.close()

        problems += check_wide_table(browser)
        browser.close()

    for line in problems:
        print("FAIL", line)
    if problems:
        sys.exit(1)
    print(f"ok: {len(PAGES) * len(WIDTHS)} page views")


def check_wide_table(browser):
    """A table wider than a phone scrolls inside its .table-wrap, and never
    makes the page scroll sideways, even with a visually hidden label in a
    header cell. Such a label is positioned absolutely, and without a
    positioned wrapper it escapes the wrapper's scrolling and widens the
    page (clean-room round 4)."""
    ctx = browser.new_context(viewport={"width": 390, "height": 900})
    page = ctx.new_page()
    page.goto(BASE + "/elements")
    page.wait_for_load_state("networkidle")
    widened = page.evaluate(
        """() => {
            const table = document.querySelector('.table-wrap table');
            if (!table) return false;
            table.style.minWidth = '60rem';
            const label = document.createElement('span');
            label.className = 'visually-hidden';
            label.textContent = 'Actions';
            const th = document.createElement('th');
            th.scope = 'col';
            th.appendChild(label);
            table.querySelector('thead tr').appendChild(th);
            return true;
        }"""
    )
    problems = []
    if not widened:
        problems.append("/elements has no table inside .table-wrap to check")
    elif page.evaluate("document.documentElement.scrollWidth > window.innerWidth"):
        problems.append("/elements at 390px: a wide table with a visually hidden header label makes the page scroll sideways")
    ctx.close()
    return problems


if __name__ == "__main__":
    try:
        main()
    except PlaywrightTimeout as e:
        first = str(e).splitlines()[0]
        sys.exit(f"FAIL the browser waited too long: {first}\n"
                 f"Check that the app is running at {BASE} with the fixture, and that every page in PAGES "
                 "and every element the checks wait for still exists.")
    except PlaywrightError as e:
        first = str(e).splitlines()[0]
        sys.exit(f"FAIL the browser could not finish: {first}\nCheck that the app is running at {BASE} (make run).")
