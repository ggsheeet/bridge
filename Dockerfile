# Build and deploy with `fly deploy --remote-only` (or an explicit linux/amd64 build).
# The workstation is darwin/arm64. A local `docker build` without `--platform linux/amd64`
# produces an image Fly cannot run.
#
# Do not run templ in this build. *_templ.go is already in the tree and is copied in.
# The test step below fails while church placeholders remain. That is intentional.

# ---- builder ----
FROM golang:1.26.8 AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Runs before the binary is built. Do not weaken this test to get the image through.
RUN go test -tags release ./internal/content ./internal/web

RUN go build -o /out/bridge .

# ---- runtime ----
# No USER line: the process runs as root so it can write the root-owned Fly volume at /data.
FROM scratch

COPY --from=builder /out/bridge /app/bridge
# scratch has no /etc/passwd. Fly SSH looks up root and otherwise logs
# "user does not exist", which blocks reading /data/visits.ndjson.
COPY passwd /etc/passwd

ENV DATA_DIR=/data

EXPOSE 8080

ENTRYPOINT ["/app/bridge"]
