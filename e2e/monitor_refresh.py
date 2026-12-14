"""Check the dev server against internal/evidence/testdata/evidence."""
import sys
from playwright.sync_api import sync_playwright


def check_gaps(browser, base):
    page = browser.new_page()
    page.add_init_script("""window.EventSource = class extends EventTarget {
        constructor() { super(); window.testFeed = this; }
        close() {}
    }""")
    page.goto(base + "/")
    page.locator("[data-monitor-feed-toggle]").wait_for()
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
    for metric, lengths in [("cpu_percent", [2, 2, 2, 2]), ("memory_bytes", [5, 2, 2])]:
        chart = page.locator(f'figure[data-monitor-metric="{metric}"]')
        assert chart.locator("polyline").evaluate_all(
            "(lines) => lines.map(line => line.points.length)") == lengths
        assert chart.locator("polygon").count() == len(lengths)
    page.close()


def check(browser, base, width):
    page = browser.new_page(viewport={"width": width, "height": 844})
    page.goto(base + "/")
    page.locator("[data-monitor-feed-rows] tr").nth(1).wait_for(state="attached", timeout=8000)
    assert "connected" in page.locator("[data-monitor-feed-status]").inner_text()
    for metric in ["cpu_percent", "memory_bytes"]:
        chart = page.locator(f'figure[data-monitor-metric="{metric}"]')
        chart.locator("polyline").first.wait_for(state="attached", timeout=6000)
        # A lone cold-start reading can precede the first continuous run.
        assert chart.locator("polyline").last.evaluate(
            "(line) => line.points.length >= 2 && line.nextElementSibling.tagName === 'circle'")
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
    print(width, "SSE, spacing and Resources focus passed")


if __name__ == "__main__":
    with sync_playwright() as pw:
        chromium = pw.chromium.launch()
        for w in [390, 1280]:
            check(chromium, sys.argv[1].rstrip("/"), w)
        check_gaps(chromium, sys.argv[1].rstrip("/"))
        chromium.close()
