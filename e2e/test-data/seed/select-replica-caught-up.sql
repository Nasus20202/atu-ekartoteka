-- Whether the replica has replayed the primary's log up to the given position
-- (true on a server that is not a replica, where the replay position is NULL)
-- Parameters: $1 = log position
SELECT
  COALESCE(pg_last_wal_replay_lsn() >= $1::pg_lsn, TRUE) AS caught;
