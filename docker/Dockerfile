# Multi-stage build of the Go server and the React SPA. The server is a
# fully static binary (CGO_ENABLED=0, pure-Go PDF reader, no dlopen), so
# the runner is distroless static Debian 13 (nonroot, uid 65532): no
# glibc is needed. The migration job calls `/app/bin/ekartoteka migrate`
# directly.

# renovate: datasource=docker depName=golang
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS go-builder
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN --mount=type=cache,id=gomod,target=/go/pkg/mod,sharing=locked \
    go mod download
COPY internal internal
COPY cmd cmd
COPY migrations migrations
# The release build stamps the version the footer and telemetry report.
ARG VERSION=dev
RUN --mount=type=cache,id=gomod,target=/go/pkg/mod,sharing=locked \
    go build -trimpath \
    -ldflags "-X github.com/nasus20202/atu-ekartoteka/internal/app.Version=${VERSION}" \
    -o /out/ekartoteka ./cmd/ekartoteka

# renovate: datasource=docker depName=node
FROM node:26.15.0-alpine@sha256:86e5f875d14818ce8131f24a3e8936c20694140045b8f03b645e60534852424e AS web-builder
WORKDIR /app
# Node 26 images no longer bundle corepack; install it only where pnpm is needed
# renovate: datasource=npm depName=corepack
ARG COREPACK_VERSION=0.36.0
RUN npm install -g corepack@${COREPACK_VERSION} && corepack enable
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN --mount=type=cache,id=pnpm,target=/root/.local/share/pnpm/store,sharing=locked \
    corepack install && pnpm install --frozen-lockfile
COPY web/package.json web/vite.config.ts web/aliases.ts web/tsconfig.json web/tailwind.config.ts web/postcss.config.mjs web/components.json web/index.html ./web/
COPY web/src web/src
COPY internal/platform/webshell/routes.json internal/platform/webshell/routes.json
COPY web/index.html ./web/
COPY web/public ./web/public
RUN --mount=type=cache,id=pnpm,target=/root/.local/share/pnpm/store,sharing=locked \
    pnpm --filter web build

# renovate: datasource=docker depName=gcr.io/distroless/static-debian13
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5 AS runner

ENV APP_ENV=production \
    PORT=3000 \
    WEB_DIR=/app/web/dist

COPY --from=go-builder --chown=65532:65532 /out/ekartoteka /app/bin/ekartoteka
COPY --from=web-builder --chown=65532:65532 /app/web/dist /app/web/dist

WORKDIR /app
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
    CMD ["/app/bin/ekartoteka", "healthcheck"]

USER nonroot
ENTRYPOINT ["/app/bin/ekartoteka"]
CMD ["serve"]
