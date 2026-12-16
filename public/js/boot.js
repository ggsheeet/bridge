// Blocking head script. Adds class "js" whenever this script runs.
// Adds class "reduce" when prefers-reduced-motion is requested (no zoom or sway; opacity only).
(function () {
  var root = document.documentElement;
  try {
    root.classList.add("js");
    var reduce = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduce) {
      root.classList.add("reduce");
    }
  } catch (e) {
    // Keep "js" (set above); journey.js falls back to the stacked layout if it cannot measure.
  }
})();
