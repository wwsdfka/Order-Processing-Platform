FROM golang:1.21 as builder
WORKDIR /app
COPY . .
RUN go build -o order-service ./cmd/order-service

FROM alpine:latest
COPY --from=builder /app/order-service /order-service
COPY config.yaml .
CMD ["/order-service"]