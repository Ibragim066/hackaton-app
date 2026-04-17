FROM golang:1.25-alpine AS builder
RUN apk add --no-cache git

WORKDIR /app

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend .

RUN go build -o /bin/gateway ./services/gateway/cmd/gateway

FROM alpine:3.20

COPY --from=builder /bin/gateway /usr/local/bin/gateway

CMD ["gateway"]
