#!/bin/sh

set -e

echo "Click Service: Running database migrations..."

# MUHIM: x-migrations-table parametri qo'shildi. 
# Bu click-service migratsiyalarini 'schema_migrations_click' jadvalida saqlaydi.
migrate -path /app/migrations -database "${DATABASE_URL}&x-migrations-table=schema_migrations_click" -verbose up

echo "Click Service: Starting application..."
/app/click-service