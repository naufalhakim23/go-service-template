FROM golang:1.26-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO off: pgx is pure Go, so the binary is static and the runtime image stays minimal.
RUN CGO_ENABLED=0 GOOS=linux go build -o service .

FROM alpine:latest

WORKDIR /usr/local/bin

RUN apk --no-cache add ca-certificates

COPY --from=builder /build/service .

CMD ["./service"]
