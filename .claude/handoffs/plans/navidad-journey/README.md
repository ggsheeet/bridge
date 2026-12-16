# navidad-journey — handoffs

| | |
|---|---|
| Plan | `docs/plans/navidad-journey/PLAN.md` |
| Red team | `docs/plans/navidad-journey/RED_TEAM.md` |
| Live state | `overseer/overseer-2026-12-16.md` |
| Objective | One page, `https://puentedevida.lat/celebraciones/navidad` ("Más allá de las luces"). Deadline: live Wed Dec 16, 2026. No staged fallback. |

## Tier map

| Slice | What | Status |
|---|---|---|
| T0 | Foundation | Approved at `87aeceb` |
| T1 | Static page, type, tokens | Approved, uncommitted |
| T2 | Journey scene | Phone matches desktop (2026-12-16). Uncommitted. Polish deferred |
| T3 | Footer footprints / wave | Built, uncommitted; look deferred |
| T4 | Analytics | Approved in `dd8bf97` |
| T5 | Deploy files only | Approved in `dd8bf97`; not deployed |
| T6 | Integration and launch | Waiting on church values and Fly/DNS gates |

## Status

Scene checkpoint passed: phone and desktop stay aligned. Nothing else to build until launch. Still open: commit the dirty tree, church values (release test fails on `[[`), and the Fly/DNS gates.
