"""Check the dev server against internal/evidence/testdata/evidence."""
import sys
from playwright.sync_api import expect, sync_playwright


def check_first_reading(browser, base):
    page = browser.new_page(viewport={"width": 320, "height": 740})
    dashboard = base + "/api/monitor/v1/dashboard"
    # Keep the public deep link while the first usable reading is pending.
    page.route(dashboard, lambda route: route.fulfill(json={"data": None}), times=1)
    url = base + "/#ubuntu/resources"
    page.goto(url)
    page.locator("#age", has_text="Refresh unavailable").wait_for()
    assert not page.locator('nav[aria-label="Monitor"] a').count()
    expect(page.get_by_role("navigation", name="Server details").get_by_text("Packages")).to_be_visible()
    page.get_by_role("button", name="Pause").click()
    page.get_by_role("button", name="Resume").click()
    page.locator('nav a[href="#ubuntu"][aria-current="page"]').wait_for()
    page.locator('main a[href="#ubuntu/resources"][aria-current="page"]').wait_for()
    assert page.url == url

    # An interrupted collection can leave usable readings in the dashboard.
    sample = page.request.get(dashboard).json()
    sample["snapshot"]["problem"] = "The newest evidence could not be verified, so the previous snapshot is still shown."
    page.route(dashboard, lambda route: route.fulfill(json=sample), times=1)
    notice = page.locator("#sample-problem")
    control = page.locator('button[data-set="hours"]').first
    top = control.bounding_box()["y"]
    page.get_by_role("button", name="Pause").click()
    page.get_by_role("button", name="Resume").click()
    expect(notice).to_have_text(sample["snapshot"]["problem"])
    expect(notice).to_be_visible()
    assert control.bounding_box()["y"] == top
    page.locator('nav a[href="#overview"]').click()
    expect(notice).to_be_visible()
    page.get_by_role("button", name="Pause").click()
    page.get_by_role("button", name="Resume").click()
    expect(notice).to_be_empty()
    page.close()


def check_gaps(browser, base):
    page = browser.new_page()
    page.add_init_script("""window.EventSource = class extends EventTarget {
        constructor() { super(); window.testFeed = this; }
        close() {}
    }""")
    page.goto(base + "/")
    page.locator("#pulse").wait_for()
    page.evaluate("""() => {
        const start = Date.now() - 12000;
        // Missing CPU, skipped sequence, then a pause with consecutive IDs.
        for (const [seq, offset] of [[1,0],[2,1],[3,2],[4,3],[5,4],[7,6],[8,7],[9,11],[10,12]]) {
            const sample = {seq, measured_at: new Date(start + 1000 * offset).toISOString(),
                cpu_percent: seq === 3 ? null : seq, memory_bytes: 123456, interval_ms: 1000};
            window.testFeed.dispatchEvent(new MessageEvent(seq === 1 ? 'snapshot' : 'change',
                {data: JSON.stringify(sample)}));
        }
    }""")
    for label, segments in [("CPU", 4), ("Memory", 3)]:
        page.get_by_role("button", name=label, exact=True).click()
        assert page.locator('#pulse path[vector-effect]').count() == segments
    page.close()


def check(browser, base, width):
    page = browser.new_page(viewport={"width": width, "height": 844})
    assert page.goto(base + "/").status == 200
    page.locator("#pulse .plot").wait_for(timeout=8000)
    assert page.url == base + "/"
    assert page.request.get(base + "/cockpit/", max_redirects=0).status == 404
    page.locator("#pulse rect").nth(1).wait_for(state="attached")
    page.get_by_role("button", name="Pause").click()
    assert page.locator("#clock").inner_text() == "Paused"
    page.get_by_role("button", name="Resume").click()
    page.get_by_role("navigation").get_by_text("Ubuntu").click()
    page.locator('a[href="#ubuntu/resources"]').click()
    page.locator("button[data-set=hours]").first.click()
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    for route in ["overview", "traffic", "access", "ubuntu/checks", "ubuntu/systemd",
                  "ubuntu/updates", "ubuntu/hardening", "ubuntu/workloads",
                  "backbar", "backbar/activity", "apps"]:
        page.evaluate("""route => new Promise(resolve => {addEventListener("hashchange", () => resolve(true), {once:true}); location.hash = route})""", route)
        # Dashboard tabs keep their hash routes. Detail links open the full evidence.
        assert not page.locator('nav[aria-label="Monitor"] a:not([href^="#"])').count(), route
        expect(page.locator('.evidence-nav a[href="/updates/"]')).to_be_visible()
    expect(page.locator('#readings h2 a[href="/services/monitor/"]')).to_be_visible()
    page.goto(base + "/#ubuntu/checks")
    # The fixture's third check failed. It sorts first on the dashboard.
    first = page.locator('#readings a[href*="?rule="]').first
    expect(first).to_be_visible()
    assert first.get_attribute("href").endswith("?rule=3")
    first.click()
    expect(page.locator(".rule-reader")).to_contain_text("aide-check.timer")
    page.locator(".rule-back").click()
    expect(page.locator("a#rule-3")).to_be_in_viewport()
    assert page.url.endswith("#rule-3")
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.goto(base + "/resources/?window=1h")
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
    assert page.goto(base + "/services/").status == 200
    share = page.locator(".bb-share").first
    assert share.is_visible()
    assert share.evaluate("""el => {
        const [running, total] = el.nextElementSibling.innerText.split(" of ").map(Number)
        return total > 0 && el.children.length === Math.min(total, 12)
            && ["flex", "inline-flex"].includes(getComputedStyle(el).display) && el.firstElementChild.offsetHeight === 14
            && (total > 12 || Number(el.dataset.have) === running)
    }""")
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.close()
    print(width, "home, stream and Resources focus passed")


if __name__ == "__main__":
    with sync_playwright() as pw:
        chromium = pw.chromium.launch()
        for w in [390, 1280]:
            check(chromium, sys.argv[1].rstrip("/"), w)
        check_first_reading(chromium, sys.argv[1].rstrip("/"))
        check_gaps(chromium, sys.argv[1].rstrip("/"))
        chromium.close()
