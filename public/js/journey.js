// Native scrolling drives the illustration. Only resize/load read layout.
(function () {
  "use strict";

  const root = document.documentElement;
  const journey = document.getElementById("journey");
  if (!journey || !root.classList.contains("js")) return;

  const stage = journey.querySelector(".stage");
  const cue = journey.querySelector(".cue");
  const scene = journey.querySelector(".scene");
  const steps = journey.querySelectorAll(".chunk, .hero, .layer-manger, .layer-flood");
  const track = Number(journey.dataset.track);
  const compact = window.matchMedia("(max-height: 540px), (max-width: 339px)");
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
  let observer, frame, top, unit, previous;

  function showStory() {
    unit = 0;
    root.classList.remove("js");
    journey.classList.remove("is-flood");
    scene.style.removeProperty("--p");
    scene.style.removeProperty("--view");
    scene.style.removeProperty("--pan");
    steps.forEach(step => step.style.removeProperty("--y"));
  }

  function fallback() {
    showStory();
    journey.classList.remove("is-ready");
    if (observer) observer.disconnect();
    window.removeEventListener("scroll", schedule);
    window.removeEventListener("resize", measure);
    window.removeEventListener("load", measure);
    reduced.removeEventListener("change", measure);
    cancelAnimationFrame(frame);
  }

  function paint() {
    frame = null;
    if (!unit) return;
    try {
      const y = Math.max(0, Math.min(track, (window.scrollY - top) / unit));
      if (y === previous) return;
      previous = y;
      // Arrive before the paper covers the scene, not at the end of the verse.
      const p = Math.min(1, y / 9.82);
      // Reduced motion gets still compositions, cut between paragraphs.
      const view = reduced.matches ? Math.min(1, Math.floor(y + .05) / 9) : p;
      // Pan the landscape together, easing to rest at both ends. The SVG
      // curves and their highlights stay exactly as drawn throughout.
      const sway = reduced.matches ? 0 : Math.sin(2 * Math.PI * p) * Math.sin(Math.PI * p);
      scene.style.setProperty("--pan", `${(sway * 6).toFixed(4)}vw`);
      scene.style.setProperty("--view", view.toFixed(5));
      scene.style.setProperty("--p", p.toFixed(5));
      const position = y.toFixed(5);
      steps.forEach(step => step.style.setProperty("--y", position));
      cue.classList.toggle("is-gone", y > .02);
      journey.classList.toggle("is-flood", y >= 10);
    } catch {
      fallback();
    }
  }

  function schedule() {
    if (unit && !frame) frame = requestAnimationFrame(paint);
  }

  function measure() {
    try {
      // The stage itself measures 100svh, independent of the mobile URL bar.
      previous = null;
      if (compact.matches) return showStory();
      root.classList.add("js");
      unit = stage.getBoundingClientRect().height;
      top = journey.getBoundingClientRect().top + window.scrollY;
      if (!unit || !Number.isFinite(track) || track <= 0) return fallback();
      schedule();
    } catch {
      fallback();
    }
  }

  try {
    journey.style.setProperty("--track", track);
    journey.querySelectorAll(".chunk").forEach(chunk => {
      chunk.style.setProperty("--s", chunk.dataset.start);
      chunk.style.setProperty("--l", chunk.dataset.len);
    });
    observer = new ResizeObserver(measure);
    observer.observe(stage);
    reduced.addEventListener("change", measure);
    window.addEventListener("resize", measure);
    window.addEventListener("load", measure, { once: true });
    window.addEventListener("scroll", schedule, { passive: true });
    journey.classList.add("is-ready");
    measure();
  } catch {
    fallback();
  }
})();
