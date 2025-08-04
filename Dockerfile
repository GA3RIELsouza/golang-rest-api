# -------------------------
# Build
# -------------------------
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /go/src/app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -ldflags="-s -w" -o main ./cmd/main.go

# -------------------------
# Runtime
# -------------------------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /go/src/app

ENV GIN_MODE=release

COPY --from=builder /go/src/app/main .

EXPOSE 8000

CMD ["./main"]
