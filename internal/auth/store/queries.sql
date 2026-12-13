-- name: InsertEmailVerification :one
INSERT INTO "EmailVerification" ("id", "userId", "code", "expiresAt", "createdAt", "updatedAt")
VALUES (@id, @user_id, @code, @expires_at, @now, @now)
RETURNING *;

-- name: FindVerificationByCode :one
SELECT * FROM "EmailVerification" WHERE "code" = $1;

-- name: FindRecentVerification :one
SELECT * FROM "EmailVerification"
WHERE "userId" = @user_id AND "createdAt" >= @since
ORDER BY "createdAt" DESC
LIMIT 1;

-- name: ConsumeVerification :execrows
UPDATE "EmailVerification" SET "verified" = true, "updatedAt" = @now
WHERE "id" = @id AND "verified" = false;

-- name: MarkEmailVerified :exec
UPDATE "User" SET "emailVerified" = true, "updatedAt" = @now WHERE "id" = @id;

-- name: DeleteVerificationByID :exec
DELETE FROM "EmailVerification" WHERE "id" = $1;

-- name: DeleteOtherVerificationsForUser :exec
DELETE FROM "EmailVerification" WHERE "userId" = @user_id AND "id" <> @keep_id;

-- name: DeleteExpiredVerifications :execrows
DELETE FROM "EmailVerification" WHERE "expiresAt" < @now OR "verified" = true;

-- name: DeletePasswordResetsForUser :exec
DELETE FROM "PasswordReset" WHERE "userId" = $1;

-- name: InsertPasswordReset :exec
INSERT INTO "PasswordReset" ("id", "userId", "token", "expiresAt", "createdAt", "updatedAt")
VALUES (@id, @user_id, @token, @expires_at, @now, @now);

-- name: FindPasswordResetByToken :one
SELECT r."id", r."userId", r."expiresAt", r."used", u."authMethod"
FROM "PasswordReset" r
JOIN "User" u ON u."id" = r."userId"
WHERE r."token" = $1;

-- name: ConsumePasswordReset :execrows
UPDATE "PasswordReset" SET "used" = true, "updatedAt" = @now
WHERE "id" = @id AND "used" = false AND "expiresAt" > @now;

-- name: SetUserPassword :exec
UPDATE "User" SET "password" = @password, "updatedAt" = @now WHERE "id" = @id;

-- name: DeleteExpiredPasswordResets :execrows
DELETE FROM "PasswordReset" WHERE "expiresAt" < @now OR "used" = true;
