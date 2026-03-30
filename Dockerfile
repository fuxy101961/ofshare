FROM golang:1.22-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o ofshare .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /build/ofshare .
COPY config.yaml .

RUN mkdir -p uploads
EXPOSE 8080
VOLUME ["/app/uploads", "/app/ofshare.db"]

CMD ["./ofshare"]
