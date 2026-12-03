FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go install github.com/swaggo/swag/cmd/swag@latest && \
    swag init && \
    CGO_ENABLED=0 GOOS=linux go build -o uzrail-api .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/uzrail-api .

RUN mkdir -p /app/session

ENV PORT=3000
EXPOSE 3000

CMD ["./uzrail-api"]
