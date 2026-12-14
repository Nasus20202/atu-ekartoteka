-- The primary's current write-ahead log position
SELECT
  pg_current_wal_lsn()::text AS lsn;
