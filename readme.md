# Yuksalish Payment Platform

Ushbu loyiha Yuksalish o'quv markazi uchun ko'p servisli to'lov platformasi hisoblanadi. Paket ichida mavjud servislar:

- `payme` — asosiy payment va management core
- `click-service` — Click integratsiyasi
- `nbu-service` — Milliy bank ilovasi uchun yangi REST integratsiya servisi
- `api-gateway` — Payme JSON-RPC va Click HTTPS kirish nuqtasi
- `telegram-bot-admin` — Telegram xabarnoma va Google Sheets yozuvlari
- `postgres` — umumiy ma'lumotlar bazasi

## Yangilanishlar

### 1. NBU microservice qo'shildi
Yangi `nbu-service` Milliy bank ilovasi uchun quyidagi endpointlarni beradi:

- `GET /prepayment/{studentId}`
- `POST /prepare`
- `POST /confirm`
- `GET /check/{operationId}`

Autentifikatsiya:

```http
Authorization: Bearer <NBU_API_KEY>
Content-Type: application/json
```

### 2. Telegram bot NBU manbasini taniydi
Bot endi `Payme`, `Click`, va `NBU` bo'yicha xabar yuboradi. NBU to'lovlari Telegram xabarida `🏦` belgi bilan chiqadi.

### 3. Google Sheets ga `NBU` source yoziladi
`payme` ichidagi notification mapping yangilandi. `AddExternalPayment(..., source="nbu")` chaqirilganda Sheets ustunida `NBU` ko'rinadi.

### 4. Nil-safe mapping yaxshilandi
`payme` ichida `FullName`, `GroupName` kabi nullable maydonlar ishlatiladigan joylar xavfsizroq qilindi.

## NBU integratsiya oqimi

### 1) Prepayment
Bank ilovasi student bo'yicha to'lov ma'lumotini oladi.

Misol:

```bash
curl -H "Authorization: Bearer YOUR_NBU_API_KEY" \
  http://localhost:9010/prepayment/YM19857
```

Javob:

```json
{
  "success": true,
  "data": {
    "studentId": "YM19857",
    "studentName": "Aliyev Sardor",
    "class": "",
    "amount": 45000000,
    "branch": {
      "branchId": "8c7f...",
      "account": "20208000...",
      "mfo": "00450",
      "name": "Toshkent (SD)"
    }
  }
}
```

### 2) Prepare
Bank operation yaratadi va `operationId` oladi.

```bash
curl -X POST http://localhost:9010/prepare \
  -H "Authorization: Bearer YOUR_NBU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "studentId": "YM19857",
    "studentName": "Aliyev Sardor",
    "class": "9-A",
    "amount": 45000000,
    "branchId": "8c7f..."
  }'
```

### 3) Confirm
To'lov muvaffaqiyatli bo'lgach operation yakunlanadi va core payment service ga yoziladi.

```bash
curl -X POST http://localhost:9010/confirm \
  -H "Authorization: Bearer YOUR_NBU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "operationId": "3d0abf14-936a-4bc2-a1bf-5b784b7c8fd0",
    "paymentDate": "2026-03-05 10:30:45"
  }'
```

### 4) Check
Operation holatini tekshiradi.

```bash
curl -H "Authorization: Bearer YOUR_NBU_API_KEY" \
  http://localhost:9010/check/3d0abf14-936a-4bc2-a1bf-5b784b7c8fd0
```

## Docker Compose
Root `docker-compose.yml` ga `nbu-service` qo'shildi.

Yangi servis porti:

- `9010` — NBU REST API

Ishga tushirish:

```bash
docker compose up --build
```

## Muhim environment o'zgaruvchilari

### `nbu-service`

- `DATABASE_URL`
- `APP_PORT`
- `PAYME_SERVICE_ADDR`
- `NBU_API_KEY`

### `payme`

- `DATABASE_URL`
- `BOT_GRPC_SERVICE_ADDR`

### `telegram-bot-admin`

- `TELEGRAM_BOT_TOKEN`
- `TELEGRAM_PAYMENT_GROUP_ID`
- `GOOGLE_SPREADSHEET_ID`
- `GOOGLE_CREDS_FILE`

## Ma'lumotlar bazasi

Yangi migration:

- `nbu-service/migrations/001_create_nbu_operations.up.sql`

Bu jadval `operationId`, student, amount, filial ma'lumotlari va statuslarni saqlaydi.

## Arxitektura tavsiyasi

Ushbu loyiha endi quyidagi pattern asosida ishlaydi:

- `payme` — source of truth va core business logic
- `click-service` — Click adapter
- `nbu-service` — Milliy bank adapter
- `telegram-bot-admin` — umumiy notification va Sheets writer

Bu yondashuv keyinchalik yana boshqa bank yoki payment provider qo'shishni osonlashtiradi.

## Tavsiya etilgan keyingi ishlar

1. Barcha real secretlarni `.env.example` ga ko'chirib, production secretlarni rotate qilish.
2. `nbu-service` uchun migration runner qo'shish.
3. `api-gateway` orqali NBU route qo'shish kerak bo'lsa reverse proxy yoki unified ingress qilish.
4. `payme` ichida external payment idempotency audit jadvali qo'shish.
5. `telegram-bot-admin` uchun source bo'yicha alohida worksheet yoki pivot report ochish.

## Eslatma

Bu paket ichida yangi servis va integratsiya mantiqi qo'shildi. Sizning mavjud branch, student, Sheets va bot strukturalaringizga moslab yozilgan. Production ga chiqarishdan oldin `.env`, private key, service-account va database credentiallarni albatta qayta ko'rib chiqing.


## Safe deploy eslatma
- `payme/migrations/011_fix_transactions_schema.up.sql` destructive emas: mavjud `transactions` jadvalini o'chirmaydi.
- Migration endi faqat `CREATE TABLE IF NOT EXISTS` va `ALTER TABLE ... ADD COLUMN IF NOT EXISTS` ishlatadi.
- Eski production bazada data saqlanib qolishi uchun `docker compose down -v` ishlatmang.
- Deploydan oldin baribir backup olish tavsiya qilinadi.
