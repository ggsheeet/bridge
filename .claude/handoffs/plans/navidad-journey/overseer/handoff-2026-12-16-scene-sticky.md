# Handoff — overseer — navidad-journey — 2026-12-16

**Resume as overseer.** Do not edit Source (`**/*.go`, `**/*.templ`, `public/**`, `Dockerfile`, `fly.toml`). Builders implement. Commits, fonts, Docker, and Fly stay human gates.

## State

Committed tip: `f2cc9a9` (`docs: record the navidad page commit`). Feature baseline: `dd8bf97` (`feat: add the navidad page and visit tracking`).

Working tree is dirty. Uncommitted: full scene, footer, and the phone fixes T2.3–T2.7. `go test ./...` was green after T2.7. Release test still fails on `[[` on purpose.

`overseer/overseer-2026-12-15.md` is behind this file. Trust this handoff.

Phone, 2026-12-15: spike scroll was smooth and words faded. Later the same phone showed text only, then a road and glow that scrolled away with the title. T2.6 stopped deleting `.scene`. T2.7 makes `boot.js` always add `js` (and `reduce` when the OS asks), keeps that class if measuring fails, and pins `.stage` with `-webkit-sticky` / `sticky` and no `overflow: clip`. **The user has not reloaded since T2.7.**

## Decisions not in the plan

- Church name, address, times, Maps URL, and WhatsApp wait until just before deploy. They do not block building. Av. Insurgentes is unconfirmed.
- Reduced motion still gets the pinned stage. Zoom and sway are off (`html.reduce .layer { transform: none }`). Opacity fades stay.
- Scene colors: navy `#101421`, cream `#F6F1E9`, gold `#E0B371`, mountains `#243044`. Unlit road opacity 0.55.

## Next

1. User restarts `go run .` and reloads the phone (private tab). Pass: the road stays on screen while paragraphs change. Fail: say what moved.
2. If it sticks, judge the rest of the stage: light grows, road reads as wavy, flood and Juan 8:12, footer wave and footprints. Standard is plan §9 T2/T3, not a pixel copy of `draft/`. Deviations D1–D5 are already approved.
3. Ask the user to commit the dirty tree before more slices.
4. Deploy is still gated: `flyctl` + login, region `qro`, app `puentedevida`, paid IPv4 or not, Namecheap TTL ≤ 300s, then church values so `go test -tags release` can pass.

## Pointers

- Plan: `docs/plans/navidad-journey/PLAN.md`. Locks: `RED_TEAM.md`.
- Fixes: `tier-2/T2.6-scene-visible-kickoff.md`, `tier-2/T2.7-sticky-kickoff.md` and their `*-complete.md`.
- Footer: `tier-3/T3.1-footer-kickoff.md`.
- Run from `/Users/mac/Desktop/bridge`: `go run .` → `http://<lan-ip>:8080/celebraciones/navidad`.
