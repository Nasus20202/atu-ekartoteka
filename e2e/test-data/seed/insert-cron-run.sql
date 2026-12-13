-- claimedAt holds UTC without a zone, as the server writes it
INSERT INTO
  "CronRun" ("key", "claimedAt")
VALUES
  ($1, $2::timestamptz AT TIME ZONE 'UTC');
