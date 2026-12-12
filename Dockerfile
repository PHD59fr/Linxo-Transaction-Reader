FROM golang:1.27-alpine AS builder

RUN apk add --no-cache ca-certificates upx

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /linxo-reader ./cmd/linxo-reader
# -t checks that the packed binary unpacks correctly.
RUN upx --best --lzma /linxo-reader && upx -t /linxo-reader

FROM scratch

# Root certificates, needed to verify Linxo's TLS certificate.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /linxo-reader /linxo-reader

# Required for the published port to reach the server inside the container.
ENV LISTEN_HOST=0.0.0.0

USER 65534:65534
EXPOSE 8080

ENTRYPOINT ["/linxo-reader"]
