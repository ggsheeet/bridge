# BRIDGE (puentedevida.lat)

Evangelism ministry site. v1 is a single interactive page at `/celebraciones/navidad` ("Más allá de las luces"); `/` redirects to it. The route is printed in QR codes on gift tags and is frozen. Active plan: `docs/plans/navidad-journey/PLAN.md`.

## Workflow Config
- **Human gates (hard stops):** adding/downloading any dependency or file (go get, fonts, tools, Docker pulls); git init, every commit/push; anything touching Fly.io (launch, deploy, volumes, secrets); DNS or certificate changes for puentedevida.lat; anything that costs money or needs a card; any change to Spanish copy or Bible passages; any visual deviation from `draft/`.
- **Source (delegate to explore/builders; overseer never reads or edits):** `**/*.go`, `**/*.templ`, `public/**`, `Dockerfile`, `fly.toml`
- **Free files (overseer may read/write directly):** `.claude/`, `docs/`
- **Verification commands:** `gofmt -l .`, `go vet ./...`, `go test ./...`, `templ generate && test -z "$(git status --porcelain -- '*_templ.go')"`, `go test -tags release ./internal/content ./internal/web`, `go build -o bridge .`, `docker build .` (gate); manual device/Lighthouse/QR checks
- **Governing docs:** none yet (draft screenshots in `draft/` are the visual source of truth; §5 of the active plan is the copy source of truth)
- **Conventions:** Go stdlib `net/http` + templ + vanilla JS/CSS; no frontend frameworks or npm; strict CSP (no inline script/style); Spanish copy only; ask before any install
- **Paths (optional override):** plans=`docs/plans`, handoffs=`.claude/handoffs/plans`
