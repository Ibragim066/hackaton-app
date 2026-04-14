FROM golang:1.25-alpine AS builder
RUN apk add --no-cache \
  make \
  git \
  bash

WORKDIR /app

COPY backend/go.mod backend/go.sum ./
RUN go mod dowload

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

COPY backend .

RUN go build -o /bin/identity ./services/identity/cmd/identity

FROM alpine:latest

WORKDIR /app

COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY --from=builder /app/services/identity/migrations ./migrations
COPY --from=builder /bin/identity/ /usr/local/bin/identity

CMD ["identity"]