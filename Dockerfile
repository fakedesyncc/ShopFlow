# multi-stage, build all bins then run, xd moment
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/gateway ./cmd/gateway && \
    go build -o /bin/orders ./cmd/orders && \
    go build -o /bin/products ./cmd/products && \
    go build -o /bin/notifications ./cmd/notifications && \
    go build -o /bin/search ./cmd/search

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /bin/* /usr/local/bin/
# default run gateway; override in compose
CMD ["gateway"]
