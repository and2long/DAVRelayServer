FROM golang:1.25-alpine AS builder
WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/webdav-proxy ./cmd/webdav-proxy

FROM alpine:3.20
RUN addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=builder /out/webdav-proxy /usr/local/bin/webdav-proxy

EXPOSE 5244
USER app
ENTRYPOINT ["/usr/local/bin/webdav-proxy"]
