-- name: FindUserByEmail :one
SELECT * FROM "User" WHERE "email" = $1;

-- name: FindUserByID :one
SELECT * FROM "User" WHERE "id" = $1;

-- name: FindUserSessionFields :one
SELECT "role", "status", "mustChangePassword", "totpStatus" FROM "User" WHERE "id" = $1;

-- name: FindUserTotpFields :one
SELECT "totpStatus", "totpSecret" FROM "User" WHERE "id" = $1;

-- name: SetUserTotpPending :one
UPDATE "User"
SET "totpStatus" = 'PENDING', "totpSecret" = @secret, "updatedAt" = @now
WHERE "id" = @id
RETURNING *;

-- name: ConfirmUserTotp :one
UPDATE "User"
SET "totpStatus" = 'ENABLED', "updatedAt" = @now
WHERE "id" = @id AND "totpStatus" = 'PENDING'
RETURNING *;

-- name: DisableUserTotp :one
UPDATE "User"
SET "totpStatus" = 'DISABLED', "totpSecret" = NULL, "updatedAt" = @now
WHERE "id" = @id
RETURNING *;

-- name: InsertRecoveryCode :one
INSERT INTO "RecoveryCode" ("id", "userId", "codeHash", "createdAt", "updatedAt")
VALUES (@id, @user_id, @code_hash, @now, @now)
RETURNING *;

-- name: FindUnusedRecoveryCodesByUserID :many
SELECT * FROM "RecoveryCode"
WHERE "userId" = @user_id AND used = FALSE
ORDER BY "createdAt" ASC;

-- name: MarkRecoveryCodeUsed :execrows
UPDATE "RecoveryCode" SET used = TRUE, "updatedAt" = @now
WHERE "id" = @id AND used = FALSE;

-- name: DeleteRecoveryCodesByUserID :execrows
DELETE FROM "RecoveryCode" WHERE "userId" = @user_id;

-- name: FindAnyAdminID :one
SELECT "id" FROM "User" WHERE "role" = 'ADMIN' LIMIT 1;

-- name: FindAdminEmails :many
SELECT "email", "name" FROM "User" WHERE "role" = 'ADMIN';

-- name: InsertUser :one
INSERT INTO "User" (
    "id", "email", "password", "name", "role", "status", "emailVerified",
    "mustChangePassword", "authMethod", "createdAt", "updatedAt"
) VALUES (
    @id, @email, sqlc.narg('password'), sqlc.narg('name'), @role, @status, @email_verified,
    @must_change_password, sqlc.narg('auth_method'), @now, @now
)
RETURNING *;

-- name: UpdateUserProfile :one
UPDATE "User" SET
    "name" = CASE WHEN @set_name::boolean THEN sqlc.narg('name') ELSE "name" END,
    "password" = CASE WHEN @set_password::boolean THEN sqlc.narg('password') ELSE "password" END,
    "mustChangePassword" = CASE WHEN @set_password::boolean THEN false ELSE "mustChangePassword" END,
    "updatedAt" = @now
WHERE "id" = @id
RETURNING *;

-- name: FindDefaultApartmentID :one
SELECT "id" FROM "Apartment"
WHERE "userId" = $1
ORDER BY "address" ASC, "number" ASC, "id" ASC
LIMIT 1;

-- name: ListAllUserEmails :many
SELECT "email" FROM "User";

-- name: ListAdminUsers :many
SELECT
    u."id", u."email", u."name", u."role", u."status", u."emailVerified",
    u."mustChangePassword", u."createdAt", u."updatedAt",
    (SELECT COUNT(*) FROM "Apartment" a WHERE a."userId" = u."id") AS apartment_count
FROM "User" u
WHERE u."role" = @role
  AND (sqlc.narg('status')::text IS NULL OR u."status"::text = sqlc.narg('status')::text)
  AND (
      sqlc.narg('search')::text IS NULL
      OR u."name" ILIKE sqlc.narg('search')::text ESCAPE '\'
      OR u."email" ILIKE sqlc.narg('search')::text ESCAPE '\'
      OR EXISTS (
          SELECT 1 FROM "Apartment" a
          WHERE a."userId" = u."id"
            AND (
                a."number" ILIKE sqlc.narg('search')::text ESCAPE '\'
                OR a."address" ILIKE sqlc.narg('search')::text ESCAPE '\'
                OR a."owner" ILIKE sqlc.narg('search')::text ESCAPE '\'
            )
      )
  )
ORDER BY
    CASE WHEN @sort_key::text = 'name' AND @direction::text = 'asc' THEN u."name" END ASC NULLS LAST,
    CASE WHEN @sort_key::text = 'name' AND @direction::text = 'desc' THEN u."name" END DESC NULLS LAST,
    CASE WHEN @sort_key::text = 'email' AND @direction::text = 'asc' THEN u."email" COLLATE public.pl_numeric END ASC,
    CASE WHEN @sort_key::text = 'email' AND @direction::text = 'desc' THEN u."email" COLLATE public.pl_numeric END DESC,
    CASE WHEN @sort_key::text = 'status' AND @direction::text = 'asc' THEN (CASE u."status"::text WHEN 'PENDING' THEN 0 WHEN 'APPROVED' THEN 1 ELSE 2 END) END ASC,
    CASE WHEN @sort_key::text = 'status' AND @direction::text = 'desc' THEN (CASE u."status"::text WHEN 'PENDING' THEN 0 WHEN 'APPROVED' THEN 1 ELSE 2 END) END DESC,
    CASE WHEN @sort_key::text = 'apartments' AND @direction::text = 'asc' THEN (SELECT COUNT(*) FROM "Apartment" a WHERE a."userId" = u."id") END ASC,
    CASE WHEN @sort_key::text = 'apartments' AND @direction::text = 'desc' THEN (SELECT COUNT(*) FROM "Apartment" a WHERE a."userId" = u."id") END DESC,
    CASE WHEN @sort_key::text = '' THEN u."createdAt" END DESC,
    CASE WHEN @sort_key::text = 'name' AND @direction::text = 'asc' THEN u."email" COLLATE public.pl_numeric END ASC,
    CASE WHEN @sort_key::text = 'name' AND @direction::text = 'desc' THEN u."email" COLLATE public.pl_numeric END DESC,
    CASE WHEN @sort_key::text IN ('status', 'apartments') THEN u."email" COLLATE public.pl_numeric END ASC,
    u."createdAt" DESC,
    u."id" ASC
LIMIT @limit_count OFFSET @offset_count;

-- name: CountAdminUsers :one
SELECT COUNT(*)
FROM "User" u
WHERE u."role" = @role
  AND (sqlc.narg('status')::text IS NULL OR u."status"::text = sqlc.narg('status')::text)
  AND (
      sqlc.narg('search')::text IS NULL
      OR u."name" ILIKE sqlc.narg('search')::text ESCAPE '\'
      OR u."email" ILIKE sqlc.narg('search')::text ESCAPE '\'
      OR EXISTS (
          SELECT 1 FROM "Apartment" a
          WHERE a."userId" = u."id"
            AND (
                a."number" ILIKE sqlc.narg('search')::text ESCAPE '\'
                OR a."address" ILIKE sqlc.narg('search')::text ESCAPE '\'
                OR a."owner" ILIKE sqlc.narg('search')::text ESCAPE '\'
            )
      )
  );

-- name: ListApartmentsOfUsers :many
SELECT *
FROM "Apartment"
WHERE "userId" = ANY(@user_ids::text[])
ORDER BY "number" ASC, "id" ASC;

-- name: UpdateUserStatus :one
UPDATE "User"
SET "status" = @status, "updatedAt" = @now
WHERE "id" = @id
RETURNING *;

-- name: ClearUserApartments :execrows
UPDATE "Apartment"
SET "userId" = NULL, "updatedAt" = @now
WHERE "userId" = @user_id;

-- name: ClearOtherUserApartments :execrows
UPDATE "Apartment"
SET "userId" = NULL, "updatedAt" = @now
WHERE "userId" = @user_id
  AND NOT ("id" = ANY(@apartment_ids::text[]));

-- name: AssignApartmentsToUser :execrows
UPDATE "Apartment"
SET "userId" = @user_id, "updatedAt" = @now
WHERE "id" = ANY(@apartment_ids::text[]);
