FROM --platform=$BUILDPLATFORM oven/bun:1.4.4@sha256:1d22548f177f4ff38e0c15baa3c2c46c6c2060ba2d1bc573bb4720b407548f1d AS web
WORKDIR /src
COPY package.json bun.lock ./
COPY packages/brand packages/brand
COPY packages/tokens packages/tokens
COPY packages/ui packages/ui
COPY web web
RUN bun install --frozen-lockfile --ignore-scripts
RUN bun run --cwd web build

FROM --platform=$BUILDPLATFORM golang:1.26.12-trixie@sha256:b2c8c53becd3d01a624909c470eb30447fd04bbdd6785b24dfc6ec9842f73045 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY backend backend
COPY packages/contracts packages/contracts
COPY packages/tokens packages/tokens
COPY --from=web /src/web/dist backend/internal/webapp/bundle/dist
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -buildvcs=false -ldflags "-s -w -X main.version=$VERSION" -o /out/parcel-server ./backend/cmd/parcel-server
RUN mkdir -p /out/data/objects /out/data/spool

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
LABEL org.opencontainers.image.licenses="LicenseRef-LOSL-1.0"
COPY LICENSE /usr/share/doc/parcel/LICENSE
COPY --from=build /etc/mime.types /etc/mime.types
COPY --from=build --chown=65532:65532 /out/data /var/lib/parcel
COPY --from=build /out/parcel-server /usr/local/bin/parcel-server
ENV PARCEL_STORAGE_PATH=/var/lib/parcel/objects
ENV PARCEL_SPOOL_DIR=/var/lib/parcel/spool
USER 65532:65532
VOLUME /var/lib/parcel
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 CMD ["/usr/local/bin/parcel-server", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/parcel-server"]
CMD ["serve"]
