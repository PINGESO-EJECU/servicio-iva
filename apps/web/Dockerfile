# syntax=docker/dockerfile:1.7@sha256:a57df69d0ea827fb7266491f2813635de6f17269be881f696fbfdf2d83dda33e
FROM --platform=$BUILDPLATFORM node:22.22.0-alpine3.23@sha256:e4bf2a82ad0a4037d28035ae71529873c069b13eb0455466ae0bc13363826e34 AS web
WORKDIR /src
COPY .npmrc .nvmrc package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/web/package.json apps/web/package.json
RUN corepack enable pnpm && corepack install
RUN --mount=type=cache,target=/pnpm/store \
    pnpm install --filter @servicio-iva/web --frozen-lockfile --ignore-scripts --store-dir /pnpm/store
COPY apps/web/ apps/web/
COPY apps/api/internal/service/periodos-simulados.json apps/api/internal/service/periodos-simulados.json
RUN pnpm --filter @servicio-iva/web build:docker

FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine3.24@sha256:331a6c8bb44067c328e5bf9b1dece056b1583432ece8f14fd160166c12fc98ef AS servidor
WORKDIR /src
COPY apps/api/go.mod apps/api/go.sum ./
COPY apps/api/cmd/spa-server/ cmd/spa-server/
COPY apps/api/internal/servidorhttp/ internal/servidorhttp/
COPY apps/api/internal/registro/ internal/registro/
ARG TARGETOS TARGETARCH VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -buildvcs=false -trimpath -ldflags="-s -w -X main.version=$VERSION" \
    -o /out/spa-server ./cmd/spa-server

FROM gcr.io/distroless/static-debian13:nonroot@sha256:f7f8f729987ad0fdf6b05eeeae94b26e6a0f613bdf46feea7fc40f7bd72953e6
WORKDIR /app
COPY --from=servidor --chown=nonroot:nonroot /out/spa-server /app/spa-server
COPY --from=web --chown=nonroot:nonroot /src/apps/web/dist/ /srv/
USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=4s --retries=10 CMD ["/app/spa-server", "-healthcheck"]
ENTRYPOINT ["/app/spa-server"]
