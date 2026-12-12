// Update a completed response in place. Static markup remains valid before
// this deferred asset runs and if it never arrives.
(function () {
  const snapshot = document.querySelector("[data-fresh-for-ms]");
  if (!snapshot) return;
  const notice = snapshot.querySelector('[role="status"]');
  const freshFor = Number(snapshot.dataset.freshForMs);
  if (!notice || !Number.isFinite(freshFor) || freshFor < 0) return;

  // The server owns the age and cutoff. A different or corrected device
  // clock cannot affect elapsed browser time since the response arrived.
  const navigation = performance.getEntriesByType("navigation")[0];
  const deadline = (navigation?.responseStart || 0) + freshFor;
  const listeners = new AbortController();
  let timer;

  function check() {
    clearTimeout(timer);
    const left = deadline - performance.now();
    if (left < 0) {
      listeners.abort();
      snapshot.dataset.expired = "";
      notice.textContent = "These figures are out of date. Refresh this view to check for a newer snapshot.";
      return;
    }
    timer = setTimeout(check, Math.min(Math.ceil(left) + 1, 2147483647));
  }

  const options = { signal: listeners.signal };
  document.addEventListener("visibilitychange", check, options);
  window.addEventListener("pageshow", check, options);
  window.addEventListener("focus", check, options);
  check();
})();

// The app's behaviour. Alpine's CSP build cannot evaluate expressions written
// in the HTML, so every component is defined here with Alpine.data and the
// templates refer to it by name (x-data="counter"). Attributes may name a
// property or call a method, nothing more.
document.addEventListener("alpine:init", () => {
  // The masthead menu on narrow screens.
  Alpine.data("menu", () => ({
    open: false,
    toggle() { this.open = !this.open; },
    get expanded() { return this.open ? "true" : "false"; },
    get menuClass() { return this.open ? "is-open" : ""; },
  }));

  // Characters left in a text box. The limit comes from data-max on the
  // component's own element, read once in init: inside a getter, $el is the
  // element doing the reading, not the component.
  Alpine.data("counter", () => ({
    text: "",
    max: 0,
    init() {
      this.max = Number(this.$el.dataset.max) || 0;
      // Keep what the page was rendered with, such as a refused form shown
      // again: x-model would otherwise replace it with the empty default.
      const box = this.$el.querySelector("textarea, input[type=text]");
      if (box) { this.text = box.value; }
    },
    // Characters as the server counts them (Unicode code points), so an emoji
    // counts once, not twice. The server decides; this only informs.
    get remaining() {
      const left = this.max - Array.from(this.text).length;
      if (left < 0) {
        return -left === 1 ? "1 character over the limit" : -left + " characters over the limit";
      }
      return left === 1 ? "1 character left" : left + " characters left";
    },
    clear(event) {
      if (event.detail && event.detail.successful) { this.text = ""; }
    },
  }));

  // A dialog that asks before something that cannot be undone. A button
  // with x-on:click="ask" opens the <dialog x-ref="dialog"> inside the
  // component, and x-on:click="cancel" closes it. The confirming button is
  // an ordinary submit button in a form inside the dialog.
  Alpine.data("confirm", () => ({
    ask() { this.$refs.dialog.showModal(); },
    cancel() { this.$refs.dialog.close(); },
  }));
});
