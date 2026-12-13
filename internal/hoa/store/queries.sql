-- name: ListHoas :many
SELECT h.id,
       h."externalId",
       h.name,
       h."apartmentsDataDate",
       h."chargesDataDate",
       h."notificationsDataDate",
       h."createdAt",
       h."updatedAt",
       (SELECT count(*) FROM "Apartment" a
         WHERE a."homeownersAssociationId" = h.id AND a."isActive") AS "apartmentCount"
FROM "HomeownersAssociation" h
WHERE sqlc.arg(search) = ''
   OR h.name ILIKE sqlc.arg(search)
   OR h."externalId" ILIKE sqlc.arg(search)
ORDER BY h.name ASC;

-- name: ListHoaNotices :many
SELECT id, "externalId", name, header, footer
FROM "HomeownersAssociation"
ORDER BY name ASC;

-- name: RenameHoa :one
UPDATE "HomeownersAssociation"
SET name = @name, "updatedAt" = now()
WHERE id = @id
RETURNING id, name;

-- name: UpsertImportHoa :one
INSERT INTO "HomeownersAssociation" (id, "externalId", name, "apartmentsDataDate", "chargesDataDate", "notificationsDataDate", "createdAt", "updatedAt")
VALUES (@id, @external_id, @external_id, sqlc.narg('apartments_data_date'), sqlc.narg('charges_data_date'), sqlc.narg('notifications_data_date'), now(), now())
ON CONFLICT ("externalId") DO UPDATE SET
  "apartmentsDataDate" = COALESCE(sqlc.narg('apartments_data_date'), "HomeownersAssociation"."apartmentsDataDate"),
  "chargesDataDate" = COALESCE(sqlc.narg('charges_data_date'), "HomeownersAssociation"."chargesDataDate"),
  "notificationsDataDate" = COALESCE(sqlc.narg('notifications_data_date'), "HomeownersAssociation"."notificationsDataDate"),
  "updatedAt" = now()
RETURNING id, "externalId", name, header, footer, "apartmentsDataDate", "chargesDataDate", "notificationsDataDate", "createdAt", "updatedAt";

-- name: SetImportHeaderFooter :exec
UPDATE "HomeownersAssociation"
SET header = @header, footer = @footer, "updatedAt" = now()
WHERE id = @id;

-- name: ListAllHoasForValidation :many
SELECT id, "externalId", name, header, footer, "apartmentsDataDate", "chargesDataDate", "notificationsDataDate", "createdAt", "updatedAt"
FROM "HomeownersAssociation"
ORDER BY "externalId" ASC;
