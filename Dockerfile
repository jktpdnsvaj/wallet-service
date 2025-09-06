FROM golang:1.24.3-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/main ./cmd

FROM alpine:3.18

RUN apk add --no-cache ca-certificates tzdata

RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /app

COPY --from=builder --chown=appuser:appuser /app/main /app/main

COPY --chown=appuser:appuser ./static ./static
COPY --chown=appuser:appuser ./templates ./templates

RUN chown appuser:appuser /app

USER appuser

EXPOSE 8080

CMD ["/app/main"]