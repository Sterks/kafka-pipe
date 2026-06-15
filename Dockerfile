# 1) Build the embedded Vue control-room panel.
FROM node:22-alpine AS web
WORKDIR /web
# Use the pnpm version pinned in package.json (packageManager field) via corepack.
ENV COREPACK_ENABLE_DOWNLOAD_PROMPT=0
RUN corepack enable
COPY web/app/package.json web/app/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/app ./
RUN pnpm build

# 2) Build the Go binary with the panel embedded.
FROM golang:1.22-alpine AS builder
ARG VERSION
WORKDIR /app
COPY go.mod .
COPY go.sum .
RUN go mod download
COPY . .
# Inject the freshly built panel so //go:embed app/dist succeeds.
COPY --from=web /web/dist ./web/app/dist
RUN CGO_ENABLED=0 go build -ldflags "-X github.com/Sterks/kafka-pipe/internal/core.Version=$VERSION" -o kafka-pipe cmd/app/main.go

FROM alpine
WORKDIR /app
COPY --from=builder /app/kafka-pipe /app
EXPOSE 8081
CMD ["/app/kafka-pipe", "/app/config.yaml"]
