FROM golang:1.25-alpine AS builder
RUN apk add --no-cache make git bash

WORKDIR /app

COPY backend/go.mod backend/go.sum ./
RUN go mod download

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

COPY backend .

RUN go build -o /bin/team ./services/team/cmd/team

FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache make

COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY --from=builder /app/services/team/migrations ./migrations
COPY --from=builder /app/services/team/Makefile ./Makefile
COPY --from=builder /bin/team /usr/local/bin/team

CMD ["team"]
