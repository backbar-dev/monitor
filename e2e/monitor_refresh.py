"""Check the dev server against internal/evidence/testdata/evidence."""
import sys
from playwright.sync_api import sync_playwright


def check(browser, base, width):
    page = browser.new_page(viewport={"width": width, "height": 844})
    page.goto(base + "/")
    page.locator("[data-monitor-feed-rows] tr").nth(1).wait_for(state="attached", timeout=8000)
    assert "connected" in page.locator("[data-monitor-feed-status]").inner_text()
    gap = page.evaluate("""() => document.querySelector('#more').getBoundingClientRect().top
        - document.querySelector('.helm-checks').getBoundingClientRect().bottom""")
    assert gap >= 16, gap
    page.get_by_role("link", name="Last hour").click()
    method = page.locator("#sampling-load_1m_per_core")
    method.focus()
    page.keyboard.press("Enter")
    method.scroll_into_view_if_needed()
    before = method.bounding_box()["y"]
    old = method.element_handle()
    with page.expect_response(lambda r: r.request.resource_type == "xhr" and r.url == page.url):
        page.evaluate('htmx.trigger(document.getElementById("snapshot-poll"),"visible-again")')
    old.wait_for_element_state("hidden")
    assert method.evaluate("(s) => document.activeElement === s && s.parentNode.open")
    assert abs(method.bounding_box()["y"] - before) <= 2
    page.keyboard.press("Space")
    assert not method.evaluate("(s) => s.parentNode.open")
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.close()
    print(width, "SSE, spacing and Resources focus passed")


if __name__ == "__main__":
    with sync_playwright() as pw:
        chromium = pw.chromium.launch()
        for w in [390, 1280]:
            check(chromium, sys.argv[1].rstrip("/"), w)
        chromium.close()
