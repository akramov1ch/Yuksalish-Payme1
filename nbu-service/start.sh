#!/bin/sh
set -e

echo "NBU migrations ishga tushmoqda..."
migrate -path /app/migrations -database "$DATABASE_URL" -verbose up || true

echo "NBU service ishga tushmoqda..."
exec nbu-service
