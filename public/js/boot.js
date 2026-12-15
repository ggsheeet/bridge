// Blocking head script. Adds class "js" only when JS runs and reduced motion is not requested.
(function () {
  try {
    var reduce = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (!reduce) {
      document.documentElement.classList.add("js");
    }
  } catch (e) {
    // Leave the class off; the stacked layout is the fallback.
  }
})();
