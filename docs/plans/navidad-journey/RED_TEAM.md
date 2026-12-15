# RED TEAM — `navidad-journey`

Target: `docs/plans/navidad-journey/PLAN.md`. Reviewed 2026-12-15 11:08 (UTC-6).
Grounding: read-only `explore` pass over the repo, plus a direct look at `draft/section_2.png` and `draft/section_3.png`.

Repo reality today: assets and docs only. There is no `.git`, `go.mod`, Go or templ source, Dockerfile or `fly.toml`. Go is 1.26.8, `templ` CLI is v0.3.1100, and the module cache already holds `a-h/templ@v0.3.1100`. Docker is reachable. `flyctl` is **not** installed. There is no QR decoder (`zbarimg` or similar). `CLAUDE.md` already contains the Appendix A Workflow Config verbatim.

Severity: **block** = do not start the overseer until resolved. **fix-in-plan** = edit PLAN.md first, cheap. **note** = the overseer or builder must know it.

Summary: 2 block, 17 fix-in-plan, 8 note.

---

## BLOCK

### B1. The schedule has no pre-committed fallback, and user-owned inputs are not time-boxed
- **Plan claim:** §1 "Hard deadline: live Wed Dec 16", "nothing goes live until the full journey is done". §9 cut order. §8 "nothing is blocked".
- **Evidence:** Today is Dec 15, 11:08. Nothing is built (no `go.mod`). The critical path is serial and has human gates:
  - git init, templ dependency, font download, `flyctl` install and login, Fly app, volume and cert.
  - DNS propagation at a registrar nobody has identified (§13.2 "Unknown").
  - a real-phone tuning loop on T2, which the plan itself calls the highest risk.
- The §9 cut order trims polish only. It has **no branch for "T2 does not converge on a phone in time"**, and the plan explicitly forbids shipping T1 alone. The QR codes are already printed on gifts, so the failure mode is a dead or ugly link, not a late page.
- §8 says missing assets are "not blocked", but the T6 placeholder test (see F3) **does** block a release with no church values. The CTA is on the "never cut" list. So the church name, address, times, Maps URL and WhatsApp number are a **hard blocker**, with no deadline attached.
- **Required plan change:**
  1. Add a §9 "Ship decision" subsection with a clock: a fixed time on Dec 16 (the user picks it) at which the user chooses between (a) the full journey if M3 passes on a real phone, or (b) shipping T1's stacked page with the scene as a static hero. Also state that (b) needs the user's explicit opt-in. The user must reconfirm "no staged release" knowing this, because the plan currently treats it as settled.
  2. Add a deadline table for user inputs. Church values, manger/cross/footprint SVGs, map and OG image are due **Dec 15 EOD**. The fallback is a CTA without church details only if the user explicitly approves.
  3. State who owns DNS today and when the registrar login is available (see F9).

### B2. §7.3 "stay navy through C1–C9" contradicts the draft, and no one approved that deviation
- **Plan claim:** Human gate: "any visual deviation from `draft/`". §3 calls `draft/section_3.png` "cream text block" and says draft screenshots are the visual source of truth. §12 treats the storyboard as approved ("User answered yes").
- **Evidence:** `draft/section_3.png` is a **cream page with dark text** that holds C2–C9, with a solid brown manger in the bottom-right corner. `draft/section_2.png` shows the **glow at the top and the gold beam on the right**, with text left on near-black.
- §7.3 instead keeps C1–C9 on a **navy** stage, with light-on-dark text and the glow confined to the lower ~55%. It places the manger "inside the light on the horizon".
- That is a deliberate palette and composition change for 8 of the 10 chunks. The storyboard approval covers wording and order. It does not cover replacing the cream reading block.
- **Required plan change:** Add a §3 or §7.3 "Declared deviations from draft" table. It must list at least: navy stage for C2–C9 (draft: cream), glow position, manger inside the light (draft: corner silhouette), portrait recomposition, and the gold-beam-as-road mapping. Mark each **pending user approval**. The user must answer before T2 starts. If the user rejects the navy stage, §7.3's contrast strategy has to be redesigned. Dark text on a cream scene cannot also be "light getting closer".

---

## FIX-IN-PLAN

### F1. The no-JS / `html.js` fallback cannot be implemented as written under the CSP
- **Claim:** §7.1 "no `html.js` class → stage is static". §4 "no inline `<script>`".
- **Evidence:** Setting `html.js` is normally done by a tiny inline script in `<head>`, which the CSP forbids. With a `defer`red external script, the page first paints the stacked layout and then jumps to the sticky stage. That means a visible flash and layout shift, which hurts Lighthouse CLS and the experience.
- `@media (scripting: enabled)` is not available on older iOS Safari, and the audience is QR to phone.
- **Required change:** Pick one mechanism in §7.1:
  - (a) Default CSS = journey layout. A `<noscript><link rel="stylesheet" href="…stacked.css"></noscript>` switches to stacked. This is CSP-safe. Or
  - (b) A tiny **blocking** external `<script src>` in `<head>` that only sets the class.
  Also state what happens when JS loads but throws. The class is set, then the controller dies, so chunks stay at opacity 0. The controller must wrap init in try/catch and remove the class on failure.

### F2. The "only `transform`/`opacity` is cheap" performance model is wrong for SVG-internal layers
- **Claim:** §7.2/§7.3 and §11. The scene is **one inline `<svg>` with layers**. Parallax is `transform` scale on those layers via `--p` expressions.
- **Evidence and hazards:**
  - Child elements inside an `<svg>` are generally not promoted to compositor layers. In Safari and some Chrome paths, a transform change repaints the SVG each frame. That is the exact weak point of "iPhone and mid-range Android smooth".
  - `transform-origin` and `transform-box` on SVG children behave differently across Safari and Chrome. "Scale about the vanishing point" is where this will bite.
  - Writing a custom property on the **stage** invalidates style for the **entire descendant subtree** every frame. The plan's mitigation ("one write per frame") does not address the size of that subtree.
  - "Bloom" and blur filters, if animated, are very expensive.
- **Required change:** Specify layers as **separate absolutely positioned HTML elements**, each containing its own static SVG or image, so each can be composited. Scale them with `transform` on that element. Keep `--p`/`--y` on the elements that use them (or per-layer), not on one giant ancestor. Ban animated `filter`, `blur` and `mix-blend-mode` in the scene. Bake glows as static radial gradients and animate only their opacity or scale. Add a **T2 spike gate**: before building the full scene, a 30-minute prototype of 3 stacked layers, run on a real phone, must hold smooth scrolling.

### F3. The placeholder `[[` test breaks `go test ./...` from T0 onward and does not actually gate a deploy
- **Claim:** §5 and T6 "a test must fail the release build if any `[[` survives". T0–T5 acceptance requires `go test` clean.
- **Evidence:** While placeholders exist (that is the whole design), the test fails, so `go test ./...` can never be clean before T6. `docker build .` does not run tests, so a placeholder build still deploys.
- **Required change:**
  - Gate the test behind a build tag, for example `//go:build release`.
  - Run `go test -tags release ./internal/content ./internal/web` in the Dockerfile's builder stage, or as a deploy checklist item.
  - Scan the **rendered HTML** (text and `href`s such as `wa.me/[[…]]`), not only the Go struct.
  - Validate the WhatsApp number: digits only, with country code and no `+`.

### F4. Chunk crossfade makes two chunks overlap at partial opacity
- **Claim:** §7.2 "Slots are adjacent, so one chunk fades out as the next fades in", with varied left/centre/right alignment, over the same upper area. M3 "all text legible at every scroll position".
- **Evidence:** In the overlap window (s+0.8L…s+L, s'…s'+0.2L) two paragraphs sit at partial opacity in the same text area. That is unreadable overlap, and the rule cannot hold at those positions.
- **Required change:** Make the fade-out end before the next fade-in starts (a gap of ≥ 0.05–0.1 viewport-height, for example fade-out s+0.7L…s+0.85L, fade-in at s'+0.0…0.15L). Or require that overlapping chunks occupy non-overlapping regions. State the formula explicitly in §7.2.

### F5. Chunk length vs the allowed text region and viewports
- **Claim:** §7.3 "text lives in the upper area", sized for phones. §9 QA includes a landscape phone and 360 px.
- **Evidence:** C4 is ~230 characters and C9 ~140. At 360×640 with Lateef's tall line-height, the "upper dark area" is roughly 40–45% of the stage (~270 px), which is about 8 lines. That is borderline. A landscape phone stage is ~375 px tall, so its upper area cannot hold a paragraph. There is no landscape or very-short-viewport strategy.
- **Required change:** Add a rule in §7.3 for `(max-height: ~520px)` and for small widths. The fallback is either the stacked layout, or a smaller type step with the text region extended. Add a fit check: every chunk must fit its region at 360×640, 375×667 and 390×844. Add a visual check at 667×375 to T2 acceptance. Also set a minimum body font size.

### F6. `--y` / `svh` hazards on iOS, which the plan only half-addresses
- **Claim:** T2.4 "iOS address-bar collapse causes no jump (`svh`)". §7.2 "cached layout reads, refresh on resize".
- **Evidence:**
  - If the controller caches viewport height from `innerHeight`, the bar collapse changes it, a resize fires, and the cached height no longer matches the CSS-sized track (in `svh`). `--y` and `--p` then jump.
  - A stage of `100svh` is shorter than the visible viewport after collapse. A strip of body background shows below it.
- **Required change:** Measure the unit with a hidden element of `height: 100svh` (read `offsetHeight`), not `innerHeight`. Make the stage and body background navy (or the layer colour) so any exposed strip is invisible. Test on hardware.

### F7. Chunk-timing acceptance is not verifiable by any repo command
- **Claim:** §7.2 reading-time rule is a "hard acceptance criterion". T2.3.
- **Evidence:** The only checks listed are manual.
- **Required change:** Add a Go test (or a templ-output parser) that reads every `data-start`/`data-len` and asserts:
  - ascending order;
  - no overlap per F4;
  - ≥ 0.6L dwell;
  - the track length covers the last chunk.
  Add a second guard test for the CSP (see F8).

### F8. There is no automated guard for the CSP promise
- **Claim:** §4 "no inline script/style/style attr". §11 "CSP blocks something inline → by design".
- **Evidence:** Nothing enforces it. Figma/Illustrator SVG exports (manger, cross, footprint, optional scene SVGs from §8) routinely contain `<style>` blocks or `style="…"` attributes, which the CSP **silently blocks**. Inline SVG in templ is parsed as HTML, so those styles are blocked too. §11 mentions "fixed fills or gradients" but not this.
- **Required change:** Add to T0 or T1 a Go test over rendered HTML and `public/**/*.svg` that fails on `<style`, `style=`, `<script` without `src`, `on\w+=` and `javascript:`. Add a builder instruction: strip or convert user SVG styles to presentation attributes or classes. Never use `templ.JSFuncCall`/templ `script` components, which emit inline scripts.

### F9. DNS, cert, IP and Fly specifics are unresolved but treated as a plan
- **Claim:** T5 and §13.2. "Pre-issue the certificate using `_acme-challenge`", then "point A/AAAA".
- **Evidence and gaps:**
  - Registrar and nameserver are unknown, so it is unknown whether apex CNAME-flattening, an `_acme-challenge` CNAME, or low TTL is possible.
  - Whether a **dedicated IPv4** (a paid Fly add-on) is required for the apex A record is not stated. This is a money gate.
  - `flyctl` is not installed (explorer). Installing it and `fly auth login` are gates and user-owned. §8 only lists "Fly app creation + volume, DNS records, TLS cert".
  - No rollback or TTL plan for the DNS cutover.
- **Required change:** Add to §8 and §13: install `flyctl` (gate), `fly auth login`, identify the DNS provider, lower the TTL to ≤ 300 s as the first step, confirm IPv4 type and cost, and confirm `qro` exists. Add a T5 rollback line (revert records; `www` as CNAME).

### F10. Cross-architecture Docker (arm64 Mac to Fly amd64)
- **Claim:** T5 "multi-stage Dockerfile, `CGO_ENABLED=0`, tiny runtime". `docker build .` is the gate.
- **Evidence:** The workstation is `darwin/arm64`. A local `docker build` yields linux/arm64 unless `--platform` is set. Pushing that image to Fly gives `exec format error`, which means a **down site at launch**.
- **Required change:** State `fly deploy --remote-only` (or `--platform linux/amd64` and `GOARCH=amd64` via `TARGETARCH`) in T5. Add acceptance "the deployed machine passes `/healthz`".

### F11. Analytics file may be unwritable on Fly (non-root image + root-owned volume)
- **Claim:** §7.5 / T5 "append to `$DATA_DIR/visits.ndjson`", "tiny runtime image".
- **Evidence:** Fly volumes mount root-owned. A `USER nonroot` distroless/scratch image cannot write to `/data`. The write fails silently, and the user finds out at the end. M5 then fails after launch.
- **Required change:** Require either running as root in a scratch/distroless-root image, or a documented chown. Add a **startup self-check**: open the file for append at boot, and log a loud error if it fails (the stdout copy still works). Add a T5 acceptance step "post a test event, read it with `fly ssh`".

### F12. Rate limiting behind the Fly proxy would throttle all real users
- **Claim:** §7.5 "per-IP in-memory rate limit (~20/min)".
- **Evidence:** Behind Fly the socket peer address is the proxy. Without reading `Fly-Client-IP`, all visitors share one bucket and are capped at ~20 events a minute for the whole site. Also, Mexican mobile carriers and church Wi-Fi put many users behind one IP, so ~20/min is low even when keyed correctly (a congregation scanning at once). An unbounded map of IPs also leaks memory.
- **Required change:** Key on `Fly-Client-IP` (trust it only on Fly, fall back to `RemoteAddr` locally). Use a higher limit (≥ 120/min per IP) with a bounded or TTL-evicted map. Keep IPs in memory only, never in logs.

### F13. T4 contradicts itself on oversized bodies
- **Evidence:** §4/§7.5 "Always answers 204 to avoid leaking filters". T4 acceptance "oversized body **rejected**".
- **Required change:** Specify "respond 204 and record nothing". Use `http.MaxBytesReader` and drain safely. The acceptance becomes "oversized → 204, nothing recorded".

### F14. `via` and `sessionStorage` handling can break the page or mislabel events
- **Evidence:**
  - §7.5 strips `via` right after reading, but `scroll` and `end` events fire later and still need it. After a reload, the value is lost and later events are mislabelled `direct`.
  - `sessionStorage` access can throw (Safari with storage blocked or in some in-app browsers). The analytics code is "in the same JS file" as the journey controller. One thrown `SecurityError` on init would kill the scroll controller and break the whole experience.
- **Required change:** Persist `via` in memory (and `sessionStorage` inside try/catch) before stripping. Wrap analytics init in its own try/catch so that failures can never affect the controller. Split the files (see F15).

### F15. "Parallel" slices share files, and there is no VCS isolation
- **Claim:** §9 "T1–T5 are parallel afterwards".
- **Evidence:**
  - T1, T2 and T3 all touch `navidad.templ`, `scene.templ`, `footer.templ` and the shared CSS. T3 depends on T1's footer markup (admitted).
  - T2 and T4 both edit the **same JS file** ("in the same JS file").
  - T2's chunk markup (`article.chunk`, `data-start`) is defined by T1's stacked render.
  - Generated `*_templ.go` files will conflict.
  - There is no `.git` yet (git init is a gate), so there are no worktrees or branches to isolate builders.
- **Required change:** Add a file-ownership table (for example `base.css`/`journey.css`/`footer.css`; `journey.js` vs `analytics.js`, separate files; one owner per templ file). Make T1 own the markup contract with an explicit interface section. Mark T3 as dependent on T1. Resolve git init at T0 so builders can use worktrees, and regenerate templ output once at merge.

### F16. `templ generate && git diff --exit-code` is vacuous
- **Claim:** §10 and T0 acceptance.
- **Evidence:**
  - `git diff` ignores **untracked** files, so brand-new `*_templ.go` files pass trivially.
  - Before the first commit (each commit is a human gate) there is nothing to diff against.
  - A `.gitignore`, or a `.dockerignore`, that excludes `*_templ.go` would break the Docker build.
- **Required change:** Replace with `templ generate && test -z "$(git status --porcelain -- '*_templ.go')"` (after files are staged or committed). Add "`.gitignore` and `.dockerignore` must not exclude `*_templ.go`". Add "pin `a-h/templ` to the installed CLI's version, v0.3.1100 (already in the module cache). Try `GOFLAGS=-mod=mod GOPROXY=off go get …@v0.3.1100` so the approval request can say that it downloads nothing".

### F17. No compression, no ETags, no canonical-URL config
- **Claim:** M4 Lighthouse Perf ≥ 90 (mobile, throttled). §4 static handler. §7.6 OG tags.
- **Evidence:**
  - Neither Go's `net/http` nor Fly's proxy compresses responses by default. The inline-SVG HTML, CSS, JS and SVG assets go out raw, and Lighthouse flags it.
  - `embed.FS` files have a zero ModTime, so there is no `Last-Modified` and no ETag.
  - OG tags need an **absolute** image URL on the canonical host. If they are built from `r.Host`, previews will point at `*.fly.dev` until cutover.
  - WhatsApp ignores large OG images (roughly > 300 KB) and caches previews for a long time. Shipping without `og:image` then adding it later may not refresh existing previews.
- **Required change:** Add to T0: stdlib gzip (precompress at startup, or a small `compress/gzip` middleware, no dependency). Add an ETag from the content hash. Add a `PUBLIC_URL` config for canonical and OG URLs. Add `og.jpg` ≤ 300 KB and a rule that the OG image is **due before the first public link share**. The `robots.txt` must **allow** everything (Facebook/Instagram crawlers honour it). Use `noindex` only via meta or `X-Robots-Tag`.

---

## NOTES

- **N1. Untrusted "decoded and confirmed" QR claim.** §1/§12 rely on a past decode. The explorer found no decoder, and the SVG holds only module rects. The URL is a frozen contract. Before T5, re-verify with a scan on a phone, or a throwaway Vision script that needs no install, such as `swift -` reading from stdin. Check scheme, host (apex vs `www`) and trailing slash.
- **N2. HSTS.** The plan says "after HTTPS is verified" but not how. Lock: `max-age` short at first, **no `includeSubDomains`, no `preload`**.
- **N3. Mux pattern traps.** Go 1.22 subtree patterns (`/celebraciones/` and `/celebraciones/navidad/`) swallow every deeper path. Without `{$}`, `/celebraciones/navidad/foo` would 308 instead of 404. The `www` redirect and the `Host` check must not apply to `/healthz` (Fly probes it with another Host).
- **N4. M2 vs cut order.** M2 requires `www` to work, but the cut order lists the `www` redirect as a cuttable "nicety". Reconcile: keep it in the "never cut" list, or relax M2.
- **N5. UA bot regex false positives.** `bot` matches real Android devices (for example Cubot phones). `preview` and `headless` are fine. Accept and document, or tighten to word boundaries.
- **N6. Stats day-bucketing uses UTC.** An evening visit in Mexico (UTC-6) lands on the next UTC day. `stats` should bucket in `America/Mexico_City`, with `time/tzdata` (stdlib) imported so the scratch image has zone data.
- **N7. Deploy downtime.** A volume-backed single machine cannot do blue-green. Each `fly deploy` has a brief outage. Freeze deploys during peak QR traffic.
- **N8. Appendix A drift and font license.** The Appendix A header says "not yet appended", but `CLAUDE.md` already has it. Edit the header. Also, ship the OFL license text with the self-hosted fonts (repo copy; not necessarily served). Neither the Bible version (RVR1960 appears to be used) nor its attribution is stated. Flag it to the user under the copy gate.

---

## LOCKS (overseer must treat these as non-negotiable)

1. `/celebraciones/navidad` returns 200 forever (printed QRs). `/` is **302**, never 301.
2. B2 is resolved with the user (declared deviations table) **before** T2 starts. Otherwise T2 builds against the draft.
3. B1: the ship-decision clock and input deadlines exist, and the user has re-confirmed "no staged release" with them in view.
4. No dependency, font, tool (`flyctl`), Docker pull, git init/commit, Fly action, DNS/cert change or spend without explicit user approval of that specific action.
5. Spanish copy and Bible text are byte-identical to PLAN §5. Add a golden copy test written once from §5. Any change is a gate.
6. Strict CSP stays. No inline script, `<style>` or `style=`. An automated guard (F8) enforces it.
7. Never intercept wheel or touch. Native scroll only. `--p`/`--y` written by one passive-scroll + rAF controller.
8. The T2 performance spike (F2) runs on a real phone before the full scene is built.
9. A release build that contains any `[[` placeholder must not deploy (F3).
10. Analytics: no IP, no UA, no cookies persisted. The analytics code can never throw into the journey controller. The data file must be proven writable on Fly before launch (F11).
11. HSTS only after the real domain is verified over HTTPS, with no `includeSubDomains` or `preload`.
12. Deployed image must be linux/amd64 (F10), and `/healthz` must pass on the Fly machine before any DNS change.

---

## Exact PLAN.md edits required (not applied)

1. §1: replace "nothing goes live until the full journey is done" with the B1 ship-decision text, or add a pointer to the new "Ship decision" subsection. Add the input-deadline table to §8.
2. §3 or §7.3: add the "Declared deviations from draft" table (B2).
3. §7.1: replace the `html.js` mechanism per F1.
4. §7.2: add the explicit, non-overlapping fade formula (F4). Add the `100svh`-probe rule (F6).
5. §7.3: replace "one `<svg>` with layers" with separately composited layer elements and a no-animated-filter rule (F2). Add the short/landscape viewport rule and the fit check (F5).
6. §4: add gzip + ETag + `PUBLIC_URL` (F17). Add `Fly-Client-IP` handling (F12). Add the `{$}` and `/healthz` host notes (N3). Add the `robots.txt` allow rule (F17). Specify HSTS parameters (N2).
7. §5/T6: rework the placeholder test (F3).
8. §7.5/T4: fix the 204 contradiction (F13), the `via` persistence and try/catch (F14), the rate limit (F12), the writable-file check (F11) and timezone bucketing (N6).
9. §9: add the file-ownership table and the T2 spike gate (F15, F2). Add the F7 and F8 tests to T0/T1 acceptance.
10. T5: add `flyctl` install and login, DNS provider, TTL, IPv4 cost, remote/amd64 build (F9, F10).
11. §10: replace the templ-diff command (F16).
12. Appendix A header: remove "not yet appended" (N8). Reconcile M2 and the cut order (N4).

---

Stop. Next step: the user answers B1 and B2. Then the plan is edited (this thread, if asked). Then `/clear` and start `/overseer navidad-journey` or `/master navidad-journey`.
