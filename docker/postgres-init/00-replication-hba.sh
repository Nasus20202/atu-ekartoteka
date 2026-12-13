#!/bin/sh
# Allow the streaming standby (db-replica) to connect for replication.
echo "host replication all all trust" >> "$PGDATA/pg_hba.conf"
