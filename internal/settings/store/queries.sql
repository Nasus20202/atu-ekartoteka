-- name: FindTenantHistoryYearsBack :one
SELECT COALESCE(
    (SELECT "tenantHistoryYearsBack" FROM "AppSettings" WHERE "id" = 1),
    2
)::int AS years_back;

-- name: FindAllSettings :one
SELECT "tenantHistoryYearsBack", "privacyPolicy" FROM "AppSettings" WHERE "id" = 1;

-- name: FindPrivacyPolicy :one
SELECT "privacyPolicy" FROM "AppSettings" WHERE "id" = 1;

-- name: UpsertSettings :one
INSERT INTO "AppSettings" ("id", "tenantHistoryYearsBack", "privacyPolicy", "updatedAt")
VALUES (1, @years_back, sqlc.narg('privacy_policy'), @now)
ON CONFLICT ("id") DO UPDATE SET
    "tenantHistoryYearsBack" = EXCLUDED."tenantHistoryYearsBack",
    "privacyPolicy" = EXCLUDED."privacyPolicy",
    "updatedAt" = EXCLUDED."updatedAt"
RETURNING "tenantHistoryYearsBack", "privacyPolicy";
