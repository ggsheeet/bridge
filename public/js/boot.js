// Reserve the track before first paint. If the controller never loads,
// drop back to the complete, stacked reading layout.
document.documentElement.classList.add("js");
document.addEventListener("DOMContentLoaded", function () {
  if (!document.querySelector("#journey.is-ready")) {
    document.documentElement.classList.remove("js");
  }
});
