ARG GO_VERSION=1.27.5
ARG ALPINE_VERSION=3.23.3
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d AS builder
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
    && CGO_ENABLED=0 GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/admin ./cmd/admin \
    && CGO_ENABLED=0 GOARCH=${TARGETARCH} go build -trimpath -o /out/tern github.com/jackc/tern/v2
FROM alpine:${ALPINE_VERSION} AS runtime
RUN apk add --no-cache ca-certificates tzdata && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=builder /out/api /out/admin ./
ENV TZ=UTC
USER app
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s CMD wget -q -O /dev/null http://127.0.0.1:8080/health/ready || exit 1
ENTRYPOINT ["/app/api"]
FROM alpine:${ALPINE_VERSION} AS migration
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=builder /out/tern /app/tern
COPY migrations /app/migrations
USER app
ENTRYPOINT ["/app/tern"]
FROM runtime AS final
