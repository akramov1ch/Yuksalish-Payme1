# 1-BOSQICH: Build
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Kutubxonalarni yuklash (Keshlash uchun alohida qadam)
COPY go.mod go.sum ./
RUN go mod download

# Kodni nusxalash va build qilish
COPY . .
# -mod=vendor olib tashlandi, chunki biz vendor ishlatmayapmiz
RUN go build -ldflags="-w -s" -o /bin/click-service ./cmd/api

# 2-BOSQICH: Run
FROM alpine:latest

# Kerakli dasturlar (Timezone va Migratsiya uchun)
RUN apk update && apk add --no-cache ca-certificates tzdata curl && \
    curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.1/migrate.linux-amd64.tar.gz | tar xvz && \
    mv migrate /usr/local/bin/migrate

# Vaqt zonasi
ENV TZ=Asia/Tashkent

WORKDIR /app

# Fayllarni nusxalash
COPY --from=builder /bin/click-service .
COPY .env .
COPY ./migrations ./migrations
# Start skripti (agar kerak bo'lsa, yoki to'g'ridan-to'g'ri CMD)
# Keling, start.sh yaratamiz, xuddi payme kabi
COPY ./start.sh .
RUN chmod +x ./start.sh

EXPOSE 9001

CMD ["./start.sh"]