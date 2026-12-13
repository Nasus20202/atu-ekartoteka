-- name: ClaimCronRun :execrows
INSERT INTO "CronRun" ("key")
VALUES ($1)
ON CONFLICT DO NOTHING;

-- name: PruneCronRuns :execrows
DELETE FROM "CronRun"
WHERE "claimedAt" < $1;
