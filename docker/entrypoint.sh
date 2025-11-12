#!/bin/sh
set -eu

echo "entrypoint: waiting for database ${DB_HOST:-db}:${DB_PORT:-5432}..."
until nc -z ${DB_HOST:-db} ${DB_PORT:-5432}; do
  sleep 1
done

echo "entrypoint: database is reachable, applying migrations (if goose present)"
if [ -x "/usr/local/bin/goose" ]; then

  /usr/local/bin/goose -dir /app/db/migrations postgres "user=${DB_USER:-postgres} password=${DB_PASSWORD:-postgres} dbname=${DB_NAME:-qa} sslmode=disable host=${DB_HOST:-db} port=${DB_PORT:-5432}" up || true
fi

echo "entrypoint: starting server"
exec /usr/local/bin/server
