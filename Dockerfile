# ---- Build stage: compile a static binary --------------------------------
FROM golang:1.24-alpine AS build

WORKDIR /src

# Download modules first so this layer is cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO off gives a static binary; -s -w strips debug info to shrink it.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api .

# ---- Runtime stage: small image, no Go toolchain, non-root user ----------
FROM alpine:3.22

RUN addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/api /app/api

USER app
ENV PORT=3000
EXPOSE 3000

# /healthz only checks the process; /readyz also checks the database.
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- "http://127.0.0.1:${PORT}/healthz" >/dev/null || exit 1

ENTRYPOINT ["/app/api"]
