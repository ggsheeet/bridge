// Scroll journey controller (T2.1 spike). Separate from analytics.
// Passive scroll listener only; never prevents default on wheel or touch.
(function () {
  "use strict";

  var root = document.documentElement;
  var journey = document.getElementById("journey");
  if (!journey) return;

  var scene = journey.querySelector(".scene");
  var layers = journey.querySelectorAll(".layer");
  var chunks = journey.querySelectorAll(".chunk");
  var cue = journey.querySelector(".cue");

  // Shared state for the scroll path. Measured values are cached here and
  // refreshed only on load and ResizeObserver, never in the scroll handler.
  var state = {
    probe: null,
    onScroll: null,
    ro: null,
    ticking: false,
    dead: false,
    top: 0,
    trackH: 0,
    vh: 0,
    track: 11.5 // viewport-heights of pinned scroll; from data-track
  };

  function reducedMotion() {
    try {
      return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    } catch (e) {
      return false;
    }
  }

  // Reduced motion without class "js": reveal each chunk once, opacity only.
  function revealOnce() {
    if (!chunks.length || !("IntersectionObserver" in window)) return;
    try {
      if (scene) scene.hidden = true;
      root.classList.add("rm-pending");
      var io = new IntersectionObserver(function (entries) {
        entries.forEach(function (entry) {
          if (entry.isIntersecting) {
            entry.target.classList.add("is-in");
            io.unobserve(entry.target);
          }
        });
      }, { threshold: 0 });
      for (var i = 0; i < chunks.length; i++) io.observe(chunks[i]);
    } catch (e) {
      root.classList.remove("rm-pending");
    }
  }

  // Any failure on the scroll path: drop class "js" so chunks fall back to
  // the stacked layout, and stop all scroll work.
  function giveUp() {
    state.dead = true;
    root.classList.remove("js");
    if (state.onScroll) window.removeEventListener("scroll", state.onScroll);
    if (state.ro) state.ro.disconnect();
    if (state.probe && state.probe.parentNode) {
      state.probe.parentNode.removeChild(state.probe);
    }
    if (scene) scene.hidden = true;
  }

  // Reads layout. Called on load and from ResizeObserver only.
  function measure() {
    var vh = state.probe.offsetHeight;
    if (!vh) throw new Error("svh probe has no height");
    var trackH = journey.offsetHeight;
    if (!(trackH > vh)) throw new Error("track shorter than viewport");
    state.vh = vh;
    state.trackH = trackH;
    state.top = journey.getBoundingClientRect().top + window.pageYOffset;
  }

  function refresh() {
    if (state.dead) return;
    try {
      measure();
      update();
    } catch (e) {
      giveUp();
    }
  }

  // Runs in one requestAnimationFrame per frame. Writes --p and --y only.
  function update() {
    state.ticking = false;
    if (state.dead) return;
    try {
      var scroll = window.pageYOffset;
      var y = (scroll - state.top) / state.vh; // viewport-heights into #journey
      if (y < 0) y = 0;
      if (y > state.track) y = state.track;
      var p = y / state.track; // 0 to 1 across the pinned range
      if (p < 0) p = 0;
      if (p > 1) p = 1;

      var ps = p.toFixed(4);
      var ys = y.toFixed(4);
      var i;
      for (i = 0; i < layers.length; i++) {
        layers[i].style.setProperty("--p", ps);
        layers[i].style.setProperty("--y", ys);
      }
      for (i = 0; i < chunks.length; i++) {
        chunks[i].style.setProperty("--p", ps);
        chunks[i].style.setProperty("--y", ys);
      }
      if (cue) cue.classList.toggle("is-gone", y > 0);
    } catch (e) {
      giveUp();
    }
  }

  function init() {
    if (!scene || !layers.length || !chunks.length) throw new Error("markup");
    if (!("ResizeObserver" in window)) throw new Error("no ResizeObserver");

    // Track length from the markup, read once. Falls back to 11.5.
    var track = parseFloat(journey.getAttribute("data-track"));
    state.track = isFinite(track) && track > 0 ? track : 11.5;

    // Timing from the markup, read once.
    for (var i = 0; i < chunks.length; i++) {
      var start = parseFloat(chunks[i].getAttribute("data-start"));
      var len = parseFloat(chunks[i].getAttribute("data-len"));
      if (!isFinite(start) || !isFinite(len) || len <= 0) {
        throw new Error("bad chunk timing");
      }
      chunks[i].style.setProperty("--s", String(start));
      chunks[i].style.setProperty("--l", String(len));
    }

    // Hidden element one svh tall, used for the viewport unit.
    state.probe = document.createElement("div");
    state.probe.className = "svh-probe";
    state.probe.setAttribute("aria-hidden", "true");
    document.body.appendChild(state.probe);

    measure();

    state.onScroll = function () {
      if (state.ticking || state.dead) return;
      state.ticking = true;
      window.requestAnimationFrame(update);
    };
    window.addEventListener("scroll", state.onScroll, { passive: true });

    state.ro = new ResizeObserver(refresh);
    state.ro.observe(journey);

    if (document.readyState === "complete") {
      refresh();
    } else {
      window.addEventListener("load", refresh, { once: true });
    }
    update();
  }

  if (!root.classList.contains("js")) {
    if (reducedMotion()) revealOnce();
    return;
  }

  try {
    init();
  } catch (e) {
    giveUp();
  }
})();
