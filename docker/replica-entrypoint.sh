#!/bin/sh
# Streaming standby for the E2E stack: clones the primary once, then follows
# it with an artificial 1s replay delay so replica lag is real in tests.
set -eu

if [ ! -s "$PGDATA/PG_VERSION" ]; then
  mkdir -p "$PGDATA"
  chown postgres:postgres "$(dirname "$PGDATA")" "$PGDATA"
  chmod 0700 "$PGDATA"
  gosu postgres pg_basebackup -h db -p 5432 -U postgres -D "$PGDATA" -Fp -Xs -R -C -S standby1
fi

if ! grep -q "recovery_min_apply_delay" "$PGDATA/postgresql.auto.conf"; then
  echo "recovery_min_apply_delay = '1s'" >> "$PGDATA/postgresql.auto.conf"
fi

exec gosu postgres postgres
