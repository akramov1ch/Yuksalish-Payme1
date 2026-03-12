FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o /bin/nbu-service ./cmd/api

FROM alpine:3.20
WORKDIR /app
RUN apk update && apk add --no-cache ca-certificates curl tzdata && \
    curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.1/migrate.linux-amd64.tar.gz | tar xvz && \
    mv migrate /usr/local/bin/migrate
ENV TZ=Asia/Tashkent
COPY --from=builder /bin/nbu-service /usr/local/bin/nbu-service
COPY .env.example /app/.env.example
COPY ./migrations ./migrations
COPY ./start.sh ./start.sh
RUN chmod +x ./start.sh
EXPOSE 9010
CMD ["./start.sh"]
