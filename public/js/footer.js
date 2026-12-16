// Footer walk (T3.1). When the navy ground is about 30% visible, mark it
// .is-walked once so the footprints fade in. Reads and writes nothing else.
(function () {
  'use strict';
  var ground = null;
  try {
    ground = document.querySelector('#cta .ground');
    if (!ground) {
      return;
    }
    if (!('IntersectionObserver' in window)) {
      ground.classList.add('is-walked');
      return;
    }
    var io = new IntersectionObserver(function (entries) {
      var seen = entries.some(function (e) {
        return e.intersectionRatio >= 0.3;
      });
      if (seen) {
        ground.classList.add('is-walked');
        io.disconnect();
      }
    }, { threshold: [0.3] });
    io.observe(ground);
  } catch (err) {
    // Never leave the prints hidden if the walk cannot start.
    if (ground) {
      ground.classList.add('is-walked');
    }
  }
})();
