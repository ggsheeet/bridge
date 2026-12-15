/*
 * Visit beacon for /celebraciones/navidad. It sends up to three events per page
 * load: entry (once per tab), scroll (once), and end (once). It sends nothing
 * else and sets no cookies. The journey controller lives in journey.js.
 * Storage failures fall back to memory. Every part runs in its own guard, so
 * an error here never reaches the page.
 */
(function () {
  "use strict";

  var ENDPOINT = "/v";
  var ENTRY_KEY = "bridge_entry_sent";
  var VIA_KEY = "bridge_via";
  var SCROLL_PX = 40;

  var via = "direct";
  var entryDone = false; // memory fallback for the sessionStorage flag
  var scrollDone = false;

  function storageGet(key) {
    try {
      return window.sessionStorage.getItem(key);
    } catch (err) {
      return null;
    }
  }

  function storageSet(key, value) {
    try {
      window.sessionStorage.setItem(key, value);
    } catch (err) {
      // Memory fallback only.
    }
  }

  // readVia takes via from the query, keeps it in memory and sessionStorage,
  // then removes it from the address bar. A reload still has the value in
  // sessionStorage.
  function readVia() {
    var params = null;
    try {
      params = new URLSearchParams(window.location.search);
    } catch (err) {
      params = null;
    }

    var fromQuery = params ? params.get("via") : null;
    if (fromQuery !== null) {
      via = fromQuery === "url" ? "url" : "direct";
      storageSet(VIA_KEY, via);
    } else {
      via = storageGet(VIA_KEY) === "url" ? "url" : "direct";
    }

    try {
      if (params && params.has("via")) {
        params.delete("via");
        var qs = params.toString();
        window.history.replaceState(
          window.history.state,
          "",
          window.location.pathname + (qs ? "?" + qs : "") + window.location.hash
        );
      }
    } catch (err) {
      // The address bar keeps via. Harmless.
    }
  }

  // send returns true when the beacon was queued. It sends nothing for
  // automated browsers (navigator.webdriver).
  function send(e) {
    try {
      if (navigator.webdriver === true) {
        return false;
      }
      return navigator.sendBeacon(ENDPOINT, new URLSearchParams({ e: e, via: via })) === true;
    } catch (err) {
      return false;
    }
  }

  function entryAlreadySent() {
    return entryDone || storageGet(ENTRY_KEY) === "1";
  }

  function sendEntry() {
    if (entryAlreadySent()) {
      return;
    }
    if (send("entry")) {
      entryDone = true;
      storageSet(ENTRY_KEY, "1");
    }
  }

  function onVisibility() {
    if (document.visibilityState !== "visible") {
      return;
    }
    document.removeEventListener("visibilitychange", onVisibility);
    sendEntry();
  }

  function startEntry() {
    if (entryAlreadySent()) {
      return;
    }
    if (document.visibilityState === "visible") {
      sendEntry();
    } else {
      document.addEventListener("visibilitychange", onVisibility);
    }
  }

  function onScroll() {
    var y = window.scrollY || (document.documentElement && document.documentElement.scrollTop) || 0;
    if (y <= SCROLL_PX) {
      return;
    }
    window.removeEventListener("scroll", onScroll);
    if (!scrollDone) {
      scrollDone = true;
      send("scroll");
    }
  }

  // watchEnd sends end once the element with class closing is at least half visible.
  function watchEnd() {
    if (typeof window.IntersectionObserver !== "function") {
      return;
    }
    var el = document.querySelector(".closing");
    if (!el) {
      return;
    }
    var observer = new window.IntersectionObserver(
      function (entries) {
        for (var i = 0; i < entries.length; i++) {
          if (entries[i].isIntersecting && entries[i].intersectionRatio >= 0.5) {
            observer.disconnect();
            send("end");
            return;
          }
        }
      },
      { threshold: [0.5] }
    );
    observer.observe(el);
  }

  try {
    readVia();
    startEntry();
    window.addEventListener("scroll", onScroll, { passive: true });
    if (document.readyState === "loading") {
      document.addEventListener("DOMContentLoaded", watchEnd);
    } else {
      watchEnd();
    }
  } catch (err) {
    // Analytics must never break the page.
  }
})();
