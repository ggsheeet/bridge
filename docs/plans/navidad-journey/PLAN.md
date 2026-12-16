# PLAN — `navidad-journey`: "Más allá de las luces"

> Architect output. Self-sufficient: a fresh session reading only this file (plus the files it references in `draft/`, `public/`, `qr/`) can run the effort.
> Pipeline: `architect` → **red-team** → overseer/master → builders. Nothing here has been built. The repo currently holds only design references and logos (no code, no git).

---

## 1. Objective

Ship **one page**, `https://puentedevida.lat/celebraciones/navidad`, an interactive scroll experience for the **BRIDGE** ministry's Christmas gifting campaign. The visitor walks a slightly wavy road toward a light that starts dim and far away, then grows closer and brighter as they scroll. Text chunks fade in and out along the way and explain the true meaning of Christmas. The road crests a mountain and the light floods the screen to reveal **Juan 8:12**. A footer call to action ("No camines solo") invites the visitor to the local church. It ends with a personal message from Luis y Anahí.

Context: visitors arrive by scanning the QR code on gift tags or typing `puentedevida.lat`. They are mostly on **phones**. The site is a 1-route v1 of a future multi-holiday site (`/celebraciones/{fiesta}`) and a future landing page.

**Hard deadline: live Wed Dec 16, 2026.** The user chose "nothing goes live until the full journey is done" (no staged public release).

**B1 resolution (red-team):** the user was told explicitly that this leaves no escape hatch if the journey is not smooth on a real phone in time, and that the printed QR codes would then point at a dead or unfinished link. They **reconfirmed: no fallback, no decision clock, full journey or nothing.** The overseer must still (a) run the infra critical path first, (b) hold the early real-phone checkpoint (T2 spike gate, §9), and (c) tell the user immediately if a checkpoint is missed so *they* can choose to change course. The overseer never switches to a fallback by itself. See §9 for the schedule, input deadlines and cut order.

### Success metrics (all must hold at sign-off)
| # | Metric | How verified |
|---|---|---|
| M1 | `GET https://puentedevida.lat/celebraciones/navidad` → 200 over valid HTTPS. This URL is **already encoded in printed QR codes** (`qr/celebraciones-navidad.{png,svg}`, decoded and confirmed) and is a frozen contract. | `curl -I`, scan the QR with a phone |
| M2 | `GET /` → 302 to `/celebraciones/navidad`. `www.` also works (308 to apex, path and query preserved). | `curl -I` |
| M3 | The journey runs smoothly on a real iPhone (Safari) and a real Android phone (Chrome), plus desktop Chrome and Firefox: no jank, no scroll-jacking, all text legible at every scroll position. | Manual device pass + DevTools perf trace |
| M4 | Lighthouse (mobile, throttled) Performance ≥ 90 and Accessibility ≥ 95. | Chrome DevTools Lighthouse (built in, no install) |
| M5 | Visits are measured: **`entry`** (a real browser loaded the page) and **`end`** (the visitor reached the call to action) are recorded. `curl`, crawlers and link-preview bots are not counted. | Go tests + manual check on prod file |
| M6 | All Spanish copy matches §5 verbatim (approved wording; only line breaks and accents fixed). | Diff against §5 |
| M7 | The user approves it visually against `draft/` (or approves the deviations explicitly). | User sign-off |

---

## 2. Scope

### In
- Go `net/http` server, `templ` views, `embed`ded static assets, vanilla JS + CSS. No frontend framework, no animation library.
- Routes in §4. Redirect `/` → navidad.
- The full journey (hero → 10 chunks → Juan 8:12 reveal) and footer CTA with footprint animation.
- Church info (name, address, times), a "Cómo llegar" button, and a Facebook page link. Values supplied by the user on 2026-12-16. There is no phone number and no WhatsApp button.
- First-party, cookie-less visit analytics (§7.5).
- No-JS and `prefers-reduced-motion` stacked fallback.
- OG/Twitter meta so WhatsApp link previews look right.
- Dockerfile + `fly.toml`, Fly.io deploy, custom domain + TLS, health check, `www` handling.
- Tests (Go) and a manual device QA checklist.

### Out (do not build)
- The multi-holiday landing page, article pages, a CMS, a content engine. (Only keep `layout` separate from `navidad page` so the next holiday is easy to add.)
- htmx, Alpine, any JS framework, GSAP, any npm toolchain or bundler.
- Audio/music, i18n (Spanish only, `lang="es"`), cookie banners (no cookies are set), user accounts, forms.
- A stats dashboard (a CLI subcommand to summarise the file is enough).
- A live Google Maps embed or Maps API key.
- SEO work beyond `noindex` for v1 (see decisions).

---

## 3. Source material (already in the repo)

| File | What it is |
|---|---|
| `draft/website_draft.jpg` | Full Figma draft (1487×4432). |
| `draft/section_1.png` … `section_5.png` | Per-section screenshots, **the visual source of truth**. 1 hero, 2 Isaías beam, 3 cream text block, 4 Juan 8:12 with cross, 5 footer. |
| `public/bridge_text.svg` / `.png` | BRIDGE wordmark (fill `#181717`, 2910×612). The SVG is ~2.7 KB. Inline its paths in a templ component with `fill="currentColor"` so it can be cream, gold-brown or dark per section. |
| `qr/celebraciones-navidad.{png,svg}` | Printed QR → `https://puentedevida.lat/celebraciones/navidad` (no query params). |

Draft observations the builders need:
- Draft frames are wide (~956×811). **The audience is mostly portrait phones**: re-compose for portrait; do not just scale the frame down. In section 2 the text sits left and the beam right; on mobile, put the text over the dim part of the scene.
- Hero: navy night sky with stars, warm radial glow behind a navy wavy mountain ridge, a small bright orb at the ridge, a dim neutral trapezoid road below it. "LUCES" is gold. Cue "Desliza para descubrir" at the bottom.
- Section 2 tints a few words in the verse warm gold ("andaba en", "los que"). The citation "Isaías 9:2" is gold Cormorant.
- Section 4 text has an embossed look (soft light/dark text-shadow) over a faint cross and soft off-center gold glows.
- Footer: cream block, navy **ground wave** divider, map overlapping the wave, **footprints**: a left trail of 4 white prints climbing diagonally into the map; on the right **two horizontal rows of 5 prints** (one white, one grey) leaving. Meaning: one person walked in; two trails leave, so they no longer walk alone. Closing message in light Cormorant, signature in italic.
### Declared deviations from the draft (B2) — **APPROVED by the user, 2026-12-15**
| # | Draft | Plan | Status |
|---|---|---|---|
| D1 | Section 3: cream page, dark text, holds the whole text block | Chunks C2–C9 sit on the **dark navy scene** in the section-2 style (the user asked for the chunks to be arranged like section 2) | Approved |
| D2 | Section 2: glow at the top, beam on the right | Glow stays in the lower part of the stage until the final flood (contrast strategy §7.3) | Approved |
| D3 | Manger = solid brown silhouette in the corner of the cream page | Manger appears **inside the light on the horizon** with C9 | Approved |
| D4 | Wide landscape frames | Re-composed for portrait phones (text over the dim scene, composition scaled) | Approved |
| D5 | Section 2 beam is a static graphic | The beam **is the lit road**, reached gradually from the hero's dim road | Approved |
Any further deviation is a human gate. The cream palette still appears in the CTA section.

- Colors: sample hex values for navy, cream, gold and brown text directly from the `draft/section_*.png` pixels (e.g. a throwaway `swift`/`sips` read, no installs) and put them in CSS custom properties. Ask the user only if a value is ambiguous.

---

## 4. Routes and server contract

Go ≥ 1.22 `ServeMux` patterns. `module bridge`, `go 1.26` (local toolchain is 1.26.8).

| Route | Behavior |
|---|---|
| `GET /{$}` | **302** → `/celebraciones/navidad`. Preserve the incoming query. Add `via=url` if no `via` is present (marks "typed the URL"; see §7.5). Use 302, not 301, because browsers cache 301s hard and `/` will later become a real landing page. |
| `GET /celebraciones/navidad` | The page. 200, `Content-Type: text/html; charset=utf-8`. |
| `GET /celebraciones/navidad/` | **308** → no trailing slash. |
| `GET /celebraciones` and `/celebraciones/` | **302** → navidad for now (only one celebration exists). |
| `POST /v` | Analytics beacon (§7.5). Always answers `204` to avoid leaking filters. |
| `GET /healthz` | 200 `ok` (Fly health check). |
| `GET /static/…` | Embedded files from `public/` (see layout). Versioned URLs (`?v=<content-hash>`) → `Cache-Control: public, max-age=31536000, immutable`; otherwise short cache. Content-hash computed once at startup. |
| `GET /robots.txt`, favicon | `robots.txt` **allows everything** (Facebook/Instagram/WhatsApp crawlers honour it and must be able to fetch OG tags). `noindex` is applied only via `<meta name="robots">` / `X-Robots-Tag`. Favicon optional. |
| `Host: www.puentedevida.lat` | **308** → apex, preserving path and query. **Not applied to `/healthz`** (Fly probes it with another Host). `www` stays in the "never cut" list (M2). |
| Everything else | 404 (plain, styled minimally). |

**Mux traps (N3):** Go 1.22 subtree patterns (`/celebraciones/`, `/celebraciones/navidad/`) swallow every deeper path. Register exact-match (`{$}`) patterns so `/celebraciones/navidad/foo` is a 404, not a redirect.

**Cross-cutting server requirements:**
- **Compression (F17):** stdlib `compress/gzip` only, no dependency (precompress embedded assets at startup, or a small middleware). Applies to HTML/CSS/JS/SVG.
- **ETag:** derived from the content hash (embedded files have zero ModTime). Honour `If-None-Match`.
- **`PUBLIC_URL` config (F17):** canonical and OG absolute URLs are built from it, never from `r.Host` (previews must not point at `*.fly.dev`). Default `https://puentedevida.lat`.
- **Client IP (F12):** use `Fly-Client-IP` when running on Fly (trust it only there, fall back to `RemoteAddr` locally). IPs live in memory only and never in logs.
- **HSTS (N2):** only after the real domain is verified over HTTPS; start `max-age=300`, raise later; **no `includeSubDomains`, no `preload`**.

**Frozen:** `/celebraciones/navidad` must keep returning the page forever (QRs are printed).

Global middleware: panic recovery, request log line (method, path, status, ms; **no IPs**), security headers:
`Content-Security-Policy: default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `Permissions-Policy` (deny everything), `Strict-Transport-Security` (**only after HTTPS on the real domain is verified**).

**CSP consequence:** no inline `<script>`, no inline `style=""` attributes, no inline `<style>`. Per-element animation parameters travel as `data-*` attributes; JS sets CSS custom properties with `element.style.setProperty` (allowed under this CSP). Inline `<svg>` markup is fine **only if it contains no `<style>` and no `style=` attributes**.
- **Automated CSP guard (F8, lock 6):** a Go test over the rendered HTML and every `public/**/*.svg` fails on `<style`, `style=`, `<script` without `src`, `on\w+=` and `javascript:`. User-exported Figma/Illustrator SVGs often carry `<style>`/`style=`: builders convert them to presentation attributes or classes. Never use `templ.JSFuncCall` or templ `script` components (they emit inline scripts).

Suggested layout (builders may adjust, keep the seams):
```
main.go                       // wiring, embed, flags, `stats` subcommand dispatch
embed.go                      // //go:embed public
internal/web/                 // handlers, middleware, redirects, beacon, assets (hash)
internal/views/               // layout.templ, logo.templ, navidad.templ, scene.templ, footer.templ (+ committed *_templ.go)
internal/content/navidad.go   // church info slots + chunk copy as data
public/{css,js,fonts,img}/    // embedded; existing logos stay here
Dockerfile  fly.toml  .dockerignore  .gitignore  (draft/ and qr/ are NOT embedded or shipped)
```
Commit the generated `*_templ.go` so the Docker build does not need the `templ` CLI.

---

## 5. Content (approved wording; builders must not rewrite)

Fixes already approved by the user: **MÁS ALLÁ** (draft says "MAS ALLA"), **Anahí**, and **Isaías 9:2 is quoted once** (the repeated sentence "El profeta Isaías anunció…" from the cream block is dropped). Any other wording change is a human gate.

**Hero:** logo · "Presenta:" · **MÁS ALLÁ DE LAS** *LUCES*(gold) · "Una historia sobre la esperanza que Dios hizo resplandecer en medio de las tinieblas." · cue "Desliza para descubrir".

**Journey chunks (in order).** `style` is a hint, and "gold" means the gold emphasis color.

| # | Text | Style |
|---|---|---|
| C1 | "El pueblo que <hl>andaba en</hl> tinieblas vio gran luz; <hl>los que</hl> moraban en tierra de sombra de muerte, luz resplandeció sobre ellos." + citation "Isaías 9:2" | Section-2 look: bold Lateef, gold-tinted words, Cormorant gold citation |
| C2 | "Cada Navidad nuestra ciudad se llena de luces. Las encontramos en las calles, las casas, los árboles y los regalos. Son parte de una temporada que nos invita a celebrar." | body |
| C3 | "Pero existe una luz mucho más grande que todas ellas." | gold, larger, short slot |
| C4 | "Quizá esta Navidad no sea como esperabas. Tal vez estés atravesando momentos de soledad, dificultades económicas, una relación desgastada, enfermedad o tristeza. Circunstancias que pueden hacer que estos días se sientan más oscuros." | body |
| C5 | "Sin embargo, en medio de las tinieblas, Dios no dejó al ser humano sin esperanza: cumplió su promesa enviando a su Hijo." | body, emphasis |
| C6 | "Jesucristo, la Luz que vino al mundo, vivió en perfecta obediencia, murió en la cruz por nuestros pecados y resucitó para darnos vida." | gold, bold |
| C7 | "En Él encontramos la respuesta de Dios a nuestra mayor necesidad: ser reconciliados con nuestro Creador." | body |
| C8 | "La verdadera esperanza de la Navidad no está en nuestras circunstancias, los regalos o las tradiciones. Está en Cristo." | body, emphasis |
| C9 | "Él es la verdadera Luz, y quienes ponen su confianza en Él reciben perdón, reconciliación con Dios y la esperanza de la vida eterna." + **manger silhouette** appears in the light | body |

**Reveal (stage 10):** "Otra vez Jesús les habló, diciendo: Yo soy la luz del mundo; el que me sigue, no andará en tinieblas, sino que tendrá la luz de la vida." + citation "Juan 8:12", over the faint cross, gold embossed look (section 4).

**Call to action** (cream section, then navy ground):
- Heading "NO CAMINES SOLO".
- "Conocer a Cristo también nos invita a caminar junto a otros. Te invitamos a un lugar donde puedes escuchar la Palabra de Dios, crecer en la fe y compartir la vida con otros."
- **Church block (user-supplied 2026-12-16):** "INP Emanuel Dios Con Nosotros" · "Av Insurgentes 450, San Jerónimo, 64630 Monterrey, N.L." · "Domingo, 11:30 a. m. – 1:00 p. m." · button "Cómo llegar" (href `https://maps.app.goo.gl/mueVegHfptY63vpL7`) · link "Facebook" (href `https://www.facebook.com/inpemanuelmty`). No phone number. No `wa.me` link. The day and time are the Spanish rendering of "Sunday 11:30am-1:00pm".
- Map image (user-supplied, see §8) wrapped in a link to Google Maps. Keep Google's attribution visible, as in the draft.
- Closing message: "Que en estas fechas puedan recordar con alegría el regalo más grande que hemos recibido: Jesucristo, nuestro Salvador. Que su luz llene sus corazones de esperanza y que la gracia de Dios acompañe sus vidas hoy y siempre." / "Feliz Navidad" / *"Luis y Anahí"* (italic).

Church values live in one struct in `internal/content/navidad.go`. **Release gate (F3):** a test behind the build tag `release` (`//go:build release`) fails if any `[[` placeholder survives. It scans the **rendered HTML** (text and `href`s), not just the Go struct, and requires the Facebook URL above. It must not find `wa.me`. It does **not** run in plain `go test ./...`. It runs as `go test -tags release ./internal/content ./internal/web` in the Dockerfile's builder stage. A **golden copy test**, written once from §5, asserts the Spanish copy, the church strings, and Bible text are byte-identical (lock 5).

---

## 6. Typography and design tokens

- **Cormorant Garamond** semibold: hero title, citations ("Isaías 9:2", "Juan 8:12"), "NO CAMINES SOLO". Lighter weight plus *italic* for the closing message and signature (match the draft).
- **Lateef** regular + semibold: everything else (user-specified).
- Self-host `woff2` (OFL fonts), **Latin subsets only**, `font-display: swap`, preload the 1–2 critical files. Font total ≤ ~150 KB. Downloading font files is a **dependency gate**.
- Lateef is an Arabic-script family with Latin glyphs and tall vertical metrics. **Verify** that all of `á é í ó ú ñ Á É Í Ó Ú Ñ ¿ ¡ “ ” — :` render from the Latin subset and tune `line-height` to the airy look of the draft.
- Colors: navy night, cream, gold, brown text, sampled from the draft (§3) into CSS variables.
- Contrast: body text ≥ 4.5:1, large text ≥ 3:1, **at the brightest moment of the glow**. Gold on cream is likely too low for small text. Use gold on cream only for large text or decoration.

---

## 7. Design of the experience

### 7.1 Structure (progressive enhancement)
```
<main>
  <section id="journey">            // tall scroll track; height = track-length in svh
    <div class="stage">             // position: sticky; top:0; height:100svh; overflow: clip (ON THE STAGE ONLY)
      <svg class="scene"> …layers… </svg>
      <div class="chunks"> <article class="chunk" data-start=".." data-len="..">…</article> … </div>
      <header class="logo">…</header>   // one persistent logo, color adapts
    </div>
  </section>
  <section id="cta"> … footer … </section>
</main>
```
- **No JS / reduced motion (F1):** the default CSS is the **stacked** layout. A tiny **blocking external** `<script src="/static/js/boot.js">` in `<head>` (CSP-safe, a few hundred bytes) adds `html.js` *only if* JS runs and `prefers-reduced-motion` is not `reduce`. Only `html.js` enables the sticky stage, so there is no flash and no layout shift. No inline script and no `@media (scripting)` (unsupported on older iOS).
  - **Failure safety:** the controller wraps its init in `try/catch` and **removes `html.js` on any failure**, so chunks can never be stuck at opacity 0. Analytics runs in its own file/`try/catch` (§7.5).
  - In the stacked layout the scene is a static hero illustration and all chunks render in reading order with the same typography. With `prefers-reduced-motion: reduce`, allow simple opacity reveals via IntersectionObserver but **no zoom/parallax motion**.
- All text stays in the DOM in order, and the scene SVG is `aria-hidden`. Native scrolling and keyboard scroll must work. **Never intercept wheel/touch.**

### 7.2 Scroll controller contract (the heart of the build)
- One small JS module (target ≤ ~3 KB min). Passive `scroll` listener → `requestAnimationFrame` → writes **two custom properties on the stage**:
  - `--p`: journey progress 0→1 (clamped).
  - `--y`: viewport-heights scrolled into the track (unitless, e.g. `3.42`).
- Layout reads (track top/height, viewport unit) are cached and refreshed only on load/resize (`ResizeObserver`), **never inside the scroll handler**.
- **Viewport unit (F6):** measure "one viewport-height" with a hidden element of `height: 100svh` (read `offsetHeight`), **not** `innerHeight`, so the iOS address-bar collapse cannot desync `--y/--p` from the `svh`-sized track. The stage and `body` background are navy so any exposed strip below a `100svh` stage is invisible. Test on hardware.
- Everything visual is CSS expressions of `--p`/`--y` (`calc`, `clamp`, `min`/`max`). Animate **only `transform` and `opacity`**. Sticky must not have any `overflow: hidden/auto` ancestor. `--p/--y` are written on the **layer/chunk elements that use them** (or per-layer wrappers), not on one giant ancestor, to bound style invalidation (F2).
- Chunk visibility (per chunk, from `data-start` = *s* and `data-len` = *L*, both in viewport-heights). **Exact formula (F4):**
  - fade in *s … s+0.15L* · **fully visible *s+0.15L … s+0.75L* (dwell = 0.6L)** · fade out *s+0.75L … s+0.9L* · **empty gap *s+0.9L … s+L* (0.1L)**. Adjacent slots therefore never overlap, so no two paragraphs are ever visible at partial opacity together. Default L = 1.0; short chunks (C3) may use 0.8.
  - **Reading-time rule:** each chunk gets ≥ 0.6 viewport-heights of scroll fully visible. Hard acceptance criterion, **enforced by a Go test (F7)** that parses every `data-start`/`data-len` and asserts: ascending order, no overlap, dwell ≥ 0.6L, and track length covers the last chunk.
  - Add a small `translateY` drift in/out for depth. Vary alignment between chunks (left / centre / right) but keep the text over the dark upper area (below).
- Initial track budget (builders tune on a real phone): hero slot 1.0 · C1–C9 ≈ 9.0 (C3 shorter) · flood + reveal ≈ 1.5 → **≈ 11 viewport-heights**. If it feels too long on a phone, shorten by trimming `L`, not by cutting copy.

### 7.3 Scene (code-drawn, layered, `aria-hidden`)
- **Layer architecture (F2):** each layer is a **separate absolutely positioned HTML element** (promotable to its own compositor layer) holding its own static inline SVG or image. Do **not** build one big `<svg>` with transformed children (Safari/Chrome repaint SVG-internal transforms each frame, and `transform-origin`/`transform-box` differ across engines). Scale/translate the layer *element* with `transform`. Set `transform-origin` in CSS on the element, at the vanishing point.
- **Banned in the scene:** animated `filter`, `blur`, `mix-blend-mode`, and animated gradients. Glows are **baked static radial gradients**; only their `opacity`/`scale` animate.
- Layers back → front: sky gradient · stars (fixed, deterministic positions, not random per load) · glow (radial) · far mountains · near mountains/ridge · **road** · light orb.
- **"Light gets closer"** = layers scale about the vanishing point (the light) with different exponents per layer (parallax). The orb grows and brightens (opacity + baked bloom). The glow expands.
- **T2 spike gate:** before building the full scene, build a prototype of **3 stacked layers + one chunk** and run it on a **real phone**. It must hold smooth scrolling before the rest of T2 proceeds.
- **Small / short viewports (F5):** every chunk must fit its text region at **360×640, 375×667 and 390×844**. Minimum body font size 18 px (tune on device). For `(max-height: ~520px)` (landscape phones) and very small widths, use a smaller type step and an extended text region, or fall back to the stacked layout. Add a **667×375 landscape** visual check to T2 acceptance.
- **Wavy road:** a perspective road (trapezoid converging to the light) whose centreline follows a gentle S-curve. Sway is driven by `--p` (`translateX` of the layers). The road turns from the dim neutral trapezoid (hero) into the **gold beam of section 2** as it becomes "lit", which maps the draft's two sections onto one continuous visual.
- **Contrast strategy:** keep the stage **navy** through C1–C9 and confine the bright glow to the lower ~55% of the stage. Text lives in the upper area, light on dark, so contrast stays safe. The glow only floods the whole screen at the end.
- **Manger (C9):** the manger silhouette appears inside the light on the horizon.
- **Over the mountain (reveal):** the road crests the final mountain, the glow floods to full screen, and the background crossfades navy → warm gold (section 4). **Cross-fade stacked layers by `opacity`. Do not interpolate gradients or use `color-mix`** (Safari support). The faint cross and the embossed Juan 8:12 text fade in. Then the stage unsticks and normal flow continues into the CTA.
- Persistent BRIDGE logo (top-left, as in the draft's repeated logo): light on navy, gold-brown on cream.
- "Desliza para descubrir": subtle, disappears on first scroll.

### 7.4 CTA footer: footprints and wave
- Cream section → **navy ground wave** divider (SVG) → map overlapping the wave → footprints → closing message.
- Footprint asset is **one** print (`footprint.svg`); left/right feet are mirrored with CSS, and each print is rotated along its trail. Positions come from `section_5.png`. The whole wave + footprints + map composition scales with container width (single SVG or aspect-ratio box) so it holds at 360–430 px wide.
- Reveal: when the footer enters the viewport, prints appear **in sequence** by staggered CSS animation (triggered once by an `IntersectionObserver` class toggle, not per-frame JS). Order: **left trail walks into the map first**, then the **two trails leave** (white and grey rows). With reduced motion/no-JS, prints are simply visible.

### 7.5 Visit analytics (first-party, no cookies, no personal data)
**Definition of a visit (user-decided):** count only real browser entries, plus "reached the end".
- Client: a **separate file `analytics.js`** (never in the controller's file), with its **own `try/catch`** around init so a failure (e.g. `sessionStorage` throwing a `SecurityError` in Safari/in-app browsers) can **never** break the journey (F14). `via` is held in memory **and** in `sessionStorage` (inside try/catch) *before* it is stripped from the URL, so later `scroll`/`end` events keep the right source.
  - `entry`: once per tab session (`sessionStorage` flag, with an in-memory fallback), sent when `document.visibilityState === 'visible'` (if the page loads hidden, wait for `visibilitychange`) and `!navigator.webdriver`.
  - `scroll`: first scroll > ~40 px, once. (Free; the user may ignore it.)
  - `end`: once, when the closing-message element is ≥ 50% visible.
  - Send with `navigator.sendBeacon('/v', new URLSearchParams({e, via}))` (form-encoded or `text/plain` → **no CORS preflight**). `via` = `url` if the page was opened with `?via=url` (set by the `/` redirect), otherwise `direct` (QR scan, shared link or bookmark). After reading it, remove `via` from the address bar with `history.replaceState`.
- Server `POST /v`:
  - Body capped with `http.MaxBytesReader` (256 B). `Content-Type` form or text only. `Sec-Fetch-Site: same-origin` required **if the header is present**.
  - **Rate limit (F12):** keyed on `Fly-Client-IP` (see §4), **≥ 120 events/min per IP** (congregations and carrier NAT share IPs), in a **bounded / TTL-evicted** in-memory map.
  - Reject empty UA or UA matching `\b(bot|crawl|spider|slurp|preview|facebookexternalhit|whatsapp|headless|curl|python|go-http|wget)\b` (case-insensitive, **word boundaries** so real phones like "Cubot" are not dropped; accept and document remaining false positives, N5).
  - **Always reply 204** (including oversized or rejected requests, F13). Only valid events are recorded; invalid ones record nothing.
  - **Startup self-check (F11):** at boot, open `$DATA_DIR/visits.ndjson` for append; if it fails, log a loud error (the stdout copy still works). The Fly image must be able to write the root-owned volume (run as root in a scratch/distroless-root image, or document a chown).
  - Record one NDJSON line to stdout **and** append to `$DATA_DIR/visits.ndjson` when `DATA_DIR` is set: `{"t":"<UTC RFC3339>","e":"entry|scroll|end","via":"url|direct","dev":"mobile|desktop"}`. **No IP, no full UA, no cookies, no fingerprint.**
- `./bridge stats [file]` subcommand prints counts per day × event × via, **bucketed in `America/Mexico_City`** (import stdlib `time/tzdata` so the scratch image has zone data; N6) (readable with `fly ssh console -C "/app/bridge stats /data/visits.ndjson"`).
- Honest limits (write them in a code comment): a determined script can fake it, and "entry" means a unique tab session, not a unique person. It is good enough for a small ministry.

### 7.6 SEO and sharing
- `<html lang="es">`, title "Más allá de las luces · BRIDGE", description = hero subtitle, **OG/Twitter tags** with a 1200×630 `og.jpg` (WhatsApp previews). `<meta name="robots" content="noindex">` for v1 (plus optional `X-Robots-Tag`), **never** via `robots.txt` (§4). **Decision to confirm:** flip this if you want search engines to find the page. OG image URLs are absolute, built from `PUBLIC_URL`. `og.jpg` must be **≤ 300 KB** (WhatsApp ignores larger ones) and is **due before the first public link share**, since WhatsApp caches previews for a long time.
- `theme-color` navy. Favicon optional (a simple "B" mark may be generated if the user does not supply one).

---

## 8. Inputs only the user can provide (asset manifest)

Exact filenames so slices can run in parallel. **If missing, builders use a clearly marked fallback and the overseer flags it**: nothing is blocked.

| User deliverable | Path | Fallback if absent |
|---|---|---|
| Manger silhouette (SVG, single color) | `public/img/manger.svg` | simple code-drawn placeholder shape |
| Cross (SVG) | `public/img/cross.svg` | CSS/SVG rounded-rect cross |
| One footprint (SVG, one foot) | `public/img/footprint.svg` | simple code-drawn print |
| Map image | `public/img/map.png` (or `.jpg`, ≤ ~60 KB) | grey placeholder box |
| OG image 1200×630 | `public/img/og.jpg` | omit OG image tag until supplied |
| Optional mountain/road shapes from Figma | `public/img/scene/*.svg` | code-drawn from `section_1.png` |
| Church values: name, address, days/times, Google Maps URL, Facebook page | supplied 2026-12-16; written into `internal/content/navidad.go` | none — do not invent a phone number |
| Confirmation that the Av. Insurgentes location in the draft is the real church | answer to overseer | treat as unconfirmed; do not invent an address |

**Input deadlines (B1; the user committed to "all of it by tonight"):**

| Input | Due | If late |
|---|---|---|
| Church name, address, days/times, Google Maps URL, contact link | **Received 2026-12-16.** Facebook page replaces WhatsApp. No phone number. | Release test still fails if any `[[` remains. |
| Map image, `manger.svg`, `cross.svg`, `footprint.svg`, `og.jpg` | **Dec 15 end of day** | Fallbacks above; fidelity drops, nothing blocks. |
| Confirmation that the Av. Insurgentes location is the real church | Dec 15 end of day | Address stays unconfirmed; do not invent one. |
| Namecheap login available (DNS) | before T5 starts | DNS cutover cannot happen; escalate. |

**DNS provider: Namecheap (user confirmed).** First action: lower the TTL on the relevant records to ≤ 300 s.

Remaining user-owned launch tasks (all gates): install `flyctl` + `fly auth login`, Fly app creation + volume, **dedicated IPv4 if the apex A record needs one (a paid Fly add-on, a money gate)**, DNS records at Namecheap, TLS certificate.

---

## 9. Slices, sequencing, parallelism

**Order of work.** Start the **infra critical path first** (T5), because DNS and certificates are outside our control and can take hours. Everything else can run in parallel against the §4/§7 contracts.

```
T0 Foundation ──┬── T1 Content + design system + CTA static ──┐
                ├── T2 Journey engine + scene  (HIGHEST RISK)  ├── T6 Integration, QA, sign-off, cutover
                ├── T3 Footer footprints/wave                  │
                ├── T4 Analytics (server + client + stats)     │
                └── T5 Fly/Docker/DNS (start immediately) ─────┘
```
- T0 is sequential and small. **`git init` happens in T0 (gate)** so builders can use branches/worktrees. T1–T5 are parallel afterwards. **T3 depends on T1's footer markup.**
- **T2 is the critical path and the biggest risk.** Consider giving it the strongest builder, and have the overseer review it first. Run the **T2 spike gate (§7.3) on a real phone** first, and checkpoint on a phone again with placeholder copy.
- The plain stacked version (T1) is built to work standalone at every point. The user declined to use it as a fallback (B1), so it never goes live by itself. It still serves no-JS/reduced-motion visitors and keeps the build always demonstrable.

**File ownership (F15), one owner per file, so parallel slices don't collide:**

| Files | Owner | Notes |
|---|---|---|
| `internal/views/layout.templ`, `logo.templ`, `navidad.templ` (chunk markup: `article.chunk`, `data-start`, `data-len`), `internal/content/*`, `public/css/base.css` | **T1** | T1 owns the **markup contract**: write the `data-*`/class interface in a short comment block first, since T2/T3 depend on it |
| `internal/views/scene.templ`, `public/css/journey.css`, `public/js/boot.js`, `public/js/journey.js` | **T2** | |
| `internal/views/footer.templ` (footprints/wave/map), `public/css/footer.css` | **T3** (after T1's footer markup) | |
| `internal/web/beacon*.go`, `public/js/analytics.js`, `stats` subcommand | **T4** | **never** shares a JS file with T2 |
| `Dockerfile`, `.dockerignore`, `fly.toml` | **T5** | |
| `main.go`, `embed.go`, `internal/web/*` (routes, middleware, gzip/ETag) | **T0** | |
Generated `*_templ.go`: **regenerate once at merge**, never hand-merge.

### T0, Foundation
Scope: `git init` + `.gitignore` (`.DS_Store`, binaries; **must not exclude `*_templ.go`**) (**gate**), `go.mod`, templ dependency **pinned to v0.3.1100** to match the installed CLI (**gate**; the module is already in the local module cache, so try `GOFLAGS=-mod=mod GOPROXY=off go get github.com/a-h/templ@v0.3.1100` and tell the user in the approval request that nothing is downloaded), route table and cross-cutting requirements §4 (gzip, ETag, `PUBLIC_URL`, `Fly-Client-IP`, `{$}` patterns, `/healthz` exempt from the `www` redirect), middleware, security headers, embedded static with content-hash, minimal layout, the **CSP guard test (F8)**, the **chunk-timing test (F7)** scaffold and the **golden copy test**.
Acceptance: `go vet`/`gofmt`/`go test` clean; routes in §4 behave as specified (tests, including `/celebraciones/navidad/foo` → 404); CSP header present; `go build` yields one binary; generated templ files committed and current.

### T1, Content, design system, static CTA
Scope: fonts (gate), CSS tokens, `logo.templ`, all §5 copy as data, the **stacked no-JS rendering** of the entire page, CTA section with church slots + buttons + map link, OG meta, `noindex`.
Acceptance: with JS disabled the whole story reads correctly in order at 360 px and 1280 px; copy matches §5 verbatim; fonts render all Spanish accents; contrast thresholds met; Lighthouse Accessibility ≥ 95 on the static page.

### T2, Journey engine + scene (critical path)
Scope: §7.1–7.3: sticky stage, `--p/--y` controller, chunk system, layered SVG scene, light/road/mountains behavior, manger, flood-to-reveal, un-stick into CTA, reduced-motion path.
Acceptance:
0. **Spike gate passed on a real phone** (§7.3) before the full scene was built; layer architecture per §7.3 (separate composited elements, no animated filter/blur/blend); fade formula per §7.2 verified by the F7 test; fit check at 360×640, 375×667, 390×844 and a 667×375 landscape visual check; `boot.js`/try-catch failure safety verified (kill the controller → page falls back to stacked, chunks visible).
1. Smooth (no visible jank, no long tasks > 50 ms in a recorded scroll) on a real iPhone and a mid-range Android.
2. The light is visibly dim and far at p=0 and close and bright at the end. The road reads as wavy.
3. Every chunk meets the reading-time rule and the contrast rule at the brightest glow.
4. No wheel/touch interception; keyboard scrolling works; the iOS address-bar collapse causes no jump (`svh`).
5. Reduced-motion and no-JS paths verified.
6. Total JS ≤ ~8 KB min, CSS ≤ ~25 KB min (builder's budget, overseer checks).

### T3, Footer composition
Scope: §7.4: wave divider, map overlap, 3 footprint trails, staggered reveal, signature.
Acceptance: matches `section_5.png` composition at desktop and scales cleanly at 360–430 px; left trail enters the map and two trails leave; stagger plays once; static with reduced motion/no JS.

### T4, Analytics
Scope: §7.5 server endpoint + filters + rate limit + file append + `stats` subcommand + client beacon.
Acceptance (tests): valid `entry/scroll/end` recorded; bot/curl/empty UA not recorded (still 204); **oversized body → 204 and nothing recorded**; rate limit works and is keyed on `Fly-Client-IP` with a bounded map; word-boundary UA filter does not drop a "Cubot" UA; `stats` buckets in `America/Mexico_City`; analytics failing (e.g. throwing `sessionStorage`) never affects the controller; `via` carried through the `/` redirect and stripped from the address bar; no IP/cookie anywhere; `stats` output correct on a fixture file. Manual: a real phone session yields exactly one `entry` and one `end`.

### T5, Deploy and domain (all gated)
Prerequisites (gates, user-owned): **install `flyctl` (not installed today) and `fly auth login`**; DNS is at **Namecheap**; lower TTL to ≤ 300 s first; confirm whether the apex needs a **dedicated IPv4** (paid add-on) and its cost; confirm region `qro` exists. (QR already verified by the user on a phone, N1.)
Scope: multi-stage `Dockerfile` (`CGO_ENABLED=0`, tiny runtime image that can **write the root-owned `/data` volume**, F11; builder stage runs `go test -tags release ./internal/content ./internal/web`, F3), `.dockerignore` (exclude `draft/`, `qr/`; **must not exclude `*_templ.go`**), **build for linux/amd64** (the workstation is darwin/arm64): use `fly deploy --remote-only` (or `--platform linux/amd64` with `GOARCH` from `TARGETARCH`) to avoid `exec format error` (F10), `fly.toml` (`internal_port 8080`, `force_https`, `auto_stop_machines=false`, `min_machines_running=1`, region `qro` if available, `/healthz` check, volume mounted at `/data`, `DATA_DIR=/data`). Create the app and the volume. Deploy the **skeleton from T0 to `<app>.fly.dev`** first. Attach `puentedevida.lat` and `www`. Pre-issue the certificate using Fly's `_acme-challenge` DNS validation **before** pointing the A/AAAA records, so the DNS cutover itself is instant and low-risk.
Acceptance: **the deployed machine passes `/healthz` before any DNS change**; M1/M2 on the real domain after cutover; HSTS enabled only after that (short `max-age`, no `includeSubDomains`/`preload`); a **test event posted on Fly is readable with `fly ssh`** in `/data/visits.ndjson`; the file persists across a redeploy; `www` redirect works. **Rollback:** revert the records at Namecheap (low TTL makes this fast); `www` is a CNAME. **Deploy downtime (N7):** a volume-backed single machine has a brief outage per `fly deploy`, so freeze deploys once the tags are in people's hands.
Gates: Fly (launch/deploy/volume/secrets), DNS, cost, Docker.

### T6, Integration, QA, sign-off, cutover
Scope: merge T1–T4, tune timings on devices, run the checklist below, replace placeholders with real values, final copy proof against §5, user visual sign-off, production deploy, DNS cutover, post-launch smoke test with the printed QR.
Checklist: M1–M7; Lighthouse mobile ×2 (hero and end); devices (iPhone Safari, Android Chrome, desktop Chrome + Firefox, one small 360 px viewport, one landscape phone); slow-3G sanity load; `go test -tags release` passes (**fails if any `[[` placeholder remains**); `fly ssh` read of `visits.ndjson`; scan the real printed/PNG QR on a phone.

### Cut order (if time runs out; the overseer proposes, the user decides)
1. `scroll` event · 2. star twinkle, grain, extra parallax layers · 3. animated road sway (keep a static wavy road) · 4. staggered footprint animation (keep static prints) · 5. `stats` subcommand (read the file by hand) · 6. favicon.
**Never cut:** the frozen route + `/` redirect, **the `www` redirect (M2)**, the §5 copy and chunking, the CTA with church info, `entry` + `end` analytics, the no-JS/reduced-motion fallback, the CSP, the contrast and reading-time rules.

### Suggested checkpoints (the overseer sets the clock)
CP1: T0 + skeleton deployed to `*.fly.dev`; DNS/cert in progress. CP2: T2 shows hero → reveal on a real phone (placeholder copy OK). CP3: all slices merged, placeholders filled. CP4: user sign-off → cutover.

---

## 10. Verification commands (map to Workflow Config)
```
gofmt -l .                 # must print nothing
go vet ./...
go test ./...
templ generate && test -z "$(git status --porcelain -- '*_templ.go')"   # generated files committed and current (F16: plain `git diff` ignores untracked files)
go test -tags release ./internal/content ./internal/web                  # release gate: no [[ placeholders, golden copy
go build -o bridge .
docker build .             # (gate) before first deploy
```
Manual (cannot be automated here): real-device scroll pass, Lighthouse in Chrome DevTools, QR scan, `curl -I` on `/`, the route and `www`, reading `visits.ndjson` on Fly.

Workspace rule: **ask before any install/download** (templ library, fonts, Docker pulls, any tool). The `templ` CLI is already at `/Users/mac/go/bin/templ`. Its version must match the `a-h/templ` library version.

---

## 11. Risks, edge cases, failure modes

| Risk | Mitigation |
|---|---|
| **One-day deadline with no staged release.** All-or-nothing raises the chance of a late failure. | Infra first; cut order; internal fallback (T1 stands alone); early real-phone checkpoint. |
| iOS Safari quirks: sticky inside `overflow` ancestors, `vh` vs address bar, momentum scroll | `svh` (with `vh` fallback), `overflow: clip` on the stage only, no scroll-hijack, test on a real iPhone. |
| Jank from animating too much | Only `transform`/`opacity`; one `--p` write per frame; cached layout reads; modest SVG node count; `will-change` sparingly. |
| Text unreadable over the glow | Navy stage until the end, text in the upper area, contrast measured at peak brightness. |
| Fast scrollers miss the text | Reading-time rule (≥ 0.6 viewport-height fully visible per chunk). |
| Lateef metrics/glyphs wrong for Spanish | Verify the full accent set early in T1; tune `line-height`; fallback `Georgia, serif`. |
| CSP blocks something inline | No inline styles/scripts by design; `data-*` + `style.setProperty`. |
| DNS/cert delays | Pre-issue cert via `_acme-challenge`; start T5 first. |
| QR already printed | Route is frozen; `/` redirect is 302; never rename the route. |
| Bots inflating analytics | JS-gated beacon, UA filter, rate limit, same-origin check; documented limits. |
| Single Fly machine + volume = single point of failure | Acceptable for v1; `min_machines_running=1`; no DB to corrupt; analytics file loss is tolerable. |
| Map screenshot taken from Google Maps | Keep attribution visible; the user may replace the image later. Flag it, not our call. |
| Placeholders shipped to prod | Release test fails on any `[[`. |
| Reload/bfcache re-sends events | `sessionStorage` once-per-tab flags. |
| User-provided SVGs have fixed fills or gradients | Builders recolor via CSS where possible; otherwise request single-color exports. |

---

## 12. Decisions log

| Decision | Why |
|---|---|
| Storyboard in §5/§7 approved by the user (hero → Isaías → chunks → Juan 8:12 over the mountain → CTA; accents fixed; repeated Isaías sentence dropped) | User answered "yes". |
| **Vanilla JS + CSS, no animation library** | The user dislikes large dependency stacks. The needed logic is ~100 lines. CSS scroll-driven animations are unreliable on older iOS Safari/Firefox, and the audience is QR→phone. |
| Native scrolling with a sticky stage (no scroll-jacking) | Accessibility, keyboard, native momentum, robustness. |
| Stay navy until the final flood | Guarantees text contrast; also keeps "light getting closer" dramatic for the reveal. |
| Chunk timing in viewport-heights with a ≥ 0.6 dwell | Prevents unreadable fast-scroll experiences. |
| Go `net/http` + `templ` + `embed`, single binary | The user's preferred stack. `templ` pays off when more holidays/pages arrive. Commit generated code so Docker needs no CLI. |
| `/` → **302**, not 301 | A future landing page will take `/`; 301 would be cached by browsers. |
| Route `/celebraciones/navidad` frozen | The QR codes are printed (decoded and verified: exact URL, no params). |
| Typed-vs-QR distinction via the `/` redirect adding `?via=url` | QR is already printed and cannot carry a source param. |
| **Fly.io + Docker** (not VPS+Caddy) | The user has a Fly account and knows Docker. Caddy is free but needs a server the user didn't mention. Fly issues TLS for custom domains and needs no server upkeep. `min_machines_running=1` avoids cold starts for QR scanners. Region `qro` (Querétaro) for latency in Mexico (verify). |
| Analytics = JS-confirmed `entry` + `end` (+ free `scroll`), file on a Fly volume | The user wants real-browser visits and reached-the-end only; no third-party trackers; stdlib only; no personal data stored. |
| Strict CSP with no inline script/style | Matches the user's low-vulnerability preference at ~zero cost. |
| Fonts self-hosted, Latin subsets | No third-party requests (speed/privacy); Cormorant Garamond + Lateef per the user. |
| Church info (name/address/times, "Cómo llegar", Facebook) on the CTA | User supplied values 2026-12-16 and replaced WhatsApp with the Facebook page. No phone number. |
| Map = static image + link out | No API key, no third-party cookies, faster on phones. |
| `noindex` in v1 | The user said the site is not public/widespread. Reversible; flag at sign-off. |
| No staged release | User choice. Internal build order still keeps a working plain page for emergencies. |
| Human gates: deps, git, Fly, DNS, money, copy, visual deviations | User selected all. |
| **No fallback, no decision clock** (B1) | User reconfirmed after being told the risk (printed QRs, no escape hatch). Overseer reports missed checkpoints to the user and never switches by itself. |
| Deviations D1–D5 approved (B2) | User approved all five on 2026-12-15 after the red-team flagged them. |
| Church values received 2026-12-16 | Name, address, Sunday 11:30–1:00, Maps link, Facebook page. No phone. WhatsApp button removed. |
| DNS at **Namecheap** | User answered; TTL ≤ 300 s first. |
| `boot.js` blocking script sets `html.js`; default CSS = stacked; controller removes the class on failure (F1) | The only CSP-safe way with no flash of stacked layout and a safe failure mode. |
| Layers are separate composited HTML elements, no animated filter/blur/blend (F2) | SVG-internal transforms repaint on Safari/Chrome. |
| Chunk fade formula with a 0.1L empty gap (F4) | Prevents two paragraphs overlapping at partial opacity. |
| `100svh` probe element for the viewport unit (F6) | `innerHeight` changes with the iOS address bar. |
| Placeholder test behind `-tags release`, run in the Docker build (F3) | Keeps `go test` green during development and still blocks deployment. |
| Rate limit ≥ 120/min keyed on `Fly-Client-IP`, 204 always (F12, F13) | Behind Fly's proxy a naive limit throttles everyone. |
| Separate `analytics.js` with its own try/catch (F14) | Analytics can never break the journey. |
| Remote/amd64 Docker build (F10) | arm64 images do not run on Fly's amd64 machines. |
| Pin `a-h/templ` v0.3.1100 (F16) | Matches the installed CLI and is already in the module cache. |

---

## 13. Open assumptions the overseer must verify first

1. **Toolchain parity:** installed `templ` CLI is **v0.3.1100** and `a-h/templ@v0.3.1100` is already in the module cache (red-team grounding); `go 1.26` directive OK. `flyctl` is **not installed** (gate). Docker is reachable.
2. **Fly:** region `qro` exists; shared-cpu small machine + 1 GB volume pricing is acceptable (user gate); whether the apex needs a **dedicated IPv4** (paid) and whether `_acme-challenge` pre-issuance works with **Namecheap** DNS. **Does `puentedevida.lat` currently serve anything?** (Unknown.) Namecheap apex CNAME/ALIAS support must be checked.
3. **Lateef Latin coverage:** the subset includes every Spanish glyph; Google-Fonts-style `latin` subset files are obtainable under OFL.
4. **Is the Av. Insurgentes location in the draft the real church?** The user did not confirm. Treat the address as unconfirmed.
5. **Journey length (~11 viewport-heights) feels right on a phone.** It is a tunable and must be judged on a device, not assumed.
6. **iOS Safari behavior** of sticky + `svh` + SVG scaling is as expected (test early, on hardware).
7. **User asset delivery timing:** SVG exports (manger, cross, footprint), map, OG image. Fallbacks exist but fidelity depends on them.
8. **`noindex`** is what the user wants once the site is live.
9. **Privacy/legal:** the design stores no personal data, but whether Mexican privacy-notice obligations apply to the church's use is the user's call, not asserted here.
10. **Google Maps screenshot** usage/attribution is acceptable to the user.
11. **Bible version (N8): RESOLVED.** The user confirmed the text is **RVR1960**. No on-page attribution line is added (the user did not ask for one); adding one is a copy gate. Reuse/licensing of the translation is the user's responsibility. Also ship the **OFL license text** with the self-hosted fonts (repo copy; not necessarily served).
12. **QR (N1): RESOLVED.** The user tested the printed QR on a phone: it opens exactly `https://puentedevida.lat/celebraciones/navidad` (apex, no trailing slash, no params), matching the CoreImage decode. T5 no longer needs to re-verify it.
13. **Chunk pacing/word choice** was only approved at the storyboard level. The user should see the chunked flow on a device before sign-off (visual gate).

---

## Appendix A, `## Workflow Config` draft for the repo's `CLAUDE.md` (already appended to `/CLAUDE.md`, mirrored here for reference; keep both in sync)

```markdown
## Workflow Config
- **Human gates (hard stops):** adding/downloading any dependency or file (go get, fonts, tools, Docker pulls); git init, every commit/push; anything touching Fly.io (launch, deploy, volumes, secrets); DNS or certificate changes for puentedevida.lat; anything that costs money or needs a card; any change to Spanish copy or Bible passages; any visual deviation from `draft/`.
- **Source (delegate to explore/builders; overseer never reads or edits):** `**/*.go`, `**/*.templ`, `public/**`, `Dockerfile`, `fly.toml`
- **Free files (overseer may read/write directly):** `.claude/`, `docs/`
- **Verification commands:** `gofmt -l .`, `go vet ./...`, `go test ./...`, `templ generate && test -z "$(git status --porcelain -- '*_templ.go')"`, `go test -tags release ./internal/content ./internal/web`, `go build -o bridge .`, `docker build .` (gate); manual device/Lighthouse/QR checks
- **Governing docs:** none yet (draft screenshots in `draft/` are the visual source of truth; §5 of the active plan is the copy source of truth)
- **Conventions:** Go stdlib `net/http` + templ + vanilla JS/CSS; no frontend frameworks or npm; strict CSP (no inline script/style); Spanish copy only; ask before any install
- **Paths (optional override):** plans=`docs/plans`, handoffs=`.claude/handoffs/plans`
```
