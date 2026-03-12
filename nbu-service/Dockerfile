FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o /bin/nbu-service ./cmd/api

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /bin/nbu-service /usr/local/bin/nbu-service
EXPOSE 9010
CMD ["nbu-service"]
