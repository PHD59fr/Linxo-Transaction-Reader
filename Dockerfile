FROM golang:bookworm AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /linxo-reader ./cmd/linxo-reader

FROM alpine:3.24

RUN apk add --no-cache \
    chromium \
    nss \
    freetype \
    harfbuzz \
    ca-certificates \
    font-freefont \
    tini

ENV CHROME_BIN=/usr/bin/chromium
ENV ROD_BROWSER_PATH=/usr/bin/chromium
# Required for the published port to reach the server inside the container.
ENV LISTEN_HOST=0.0.0.0

WORKDIR /app
COPY --from=builder /linxo-reader .

EXPOSE 8080

ENTRYPOINT ["/sbin/tini", "--", "./linxo-reader"]
