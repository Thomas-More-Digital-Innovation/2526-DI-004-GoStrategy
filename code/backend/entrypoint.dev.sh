#!/bin/sh
# Lightweight entrypoint used in dev container to wait for db then run air
set -e

# wait for DB
if [ -n "$DB_HOST" ]; then
  echo "Waiting for DB at $DB_HOST:5432..."
  until nc -z $(echo ${DB_HOST} | cut -d: -f1) 5432; do
    sleep 0.5
  done
  echo "Database is ready!"
fi

# Run server using cmd/server entry point; binary goes to /tmp to keep the bind mount clean
exec /go/bin/air \
  --build.cmd "go build -o /tmp/server ./cmd/server" \
  --build.bin /tmp/server \
  --build.include_ext go \
  --build.exclude_regex "_test\.go$" \
  --build.send_interrupt true \
  --build.kill_delay 500ms
