-- name: ChargeTotalsByPeriod :many
SELECT c."period", count(*)::int AS line_count, COALESCE(sum(c."totalAmount"), 0)::numeric AS total_amount
FROM "Charge" c
JOIN "Apartment" a ON a."id" = c."apartmentId"
WHERE a."userId" = @user_id
  AND c."period" >= @from_period
  AND c."period" = ANY(@periods::text[])
GROUP BY c."period";

-- name: MonthlyChargeSums :many
SELECT c."apartmentId", c."period", sum(c."totalAmount")::numeric AS total_amount
FROM "Charge" c
WHERE c."apartmentId" = ANY(@apartment_ids::text[])
  AND c."period" >= @from_period
  AND (sqlc.narg('to_period')::text IS NULL OR c."period" <= sqlc.narg('to_period')::text)
GROUP BY c."apartmentId", c."period"
ORDER BY c."apartmentId" ASC, c."period" ASC;

-- name: ListUserChargesInWindow :many
SELECT
    c."id", c."externalLineNo", c."apartmentId", c."dateFrom", c."dateTo",
    c."period", c."description", c."quantity", c."unit", c."unitPrice",
    c."totalAmount", c."createdAt", c."updatedAt"
FROM "Charge" c
JOIN "Apartment" a ON a."id" = c."apartmentId"
WHERE a."userId" = @user_id
  AND c."period" >= @from_period
  AND c."period" <= @to_period
ORDER BY a."number" ASC, a."id" ASC, c."period" DESC, c."externalLineNo" ASC;

-- name: ListApartmentChargesInWindow :many
SELECT
    c."id", c."externalLineNo", c."apartmentId", c."dateFrom", c."dateTo",
    c."period", c."description", c."quantity", c."unit", c."unitPrice",
    c."totalAmount", c."createdAt", c."updatedAt"
FROM "Charge" c
WHERE c."apartmentId" = @apartment_id
  AND c."period" >= @from_period
  AND c."period" <= @to_period
ORDER BY c."period" DESC, c."externalLineNo" ASC;

-- name: ListAllApartmentCharges :many
SELECT
    c."id", c."externalLineNo", c."apartmentId", c."dateFrom", c."dateTo",
    c."period", c."description", c."quantity", c."unit", c."unitPrice",
    c."totalAmount", c."createdAt", c."updatedAt"
FROM "Charge" c
WHERE c."apartmentId" = @apartment_id
ORDER BY c."period" DESC, c."externalLineNo" ASC;

-- name: ListImportCharges :many
SELECT
    c."id", c."externalLineNo", c."apartmentId", c."dateFrom", c."dateTo",
    c."period", c."description", c."quantity", c."unit", c."unitPrice",
    c."totalAmount", c."createdAt", c."updatedAt"
FROM "Charge" c
WHERE c."apartmentId" = ANY(@apartment_ids::text[])
  AND c."period" = ANY(@periods::text[])
  AND c."externalLineNo" = ANY(@line_nos::int[]);

-- name: InsertImportCharge :exec
INSERT INTO "Charge" (
    id, "externalLineNo", "apartmentId", "dateFrom", "dateTo", "period",
    "description", "quantity", "unit", "unitPrice", "totalAmount", "createdAt", "updatedAt"
)
VALUES (
    @id, @external_line_no, @apartment_id, @date_from, @date_to, @period,
    @description, @quantity, @unit, @unit_price, @total_amount, now(), now()
)
ON CONFLICT ("apartmentId", "period", "externalLineNo") DO NOTHING;

-- name: UpdateImportCharge :exec
UPDATE "Charge"
SET "dateFrom" = @date_from, "dateTo" = @date_to, "description" = @description,
    "quantity" = @quantity, "unit" = @unit, "unitPrice" = @unit_price,
    "totalAmount" = @total_amount, "updatedAt" = now()
WHERE id = @id;

-- name: ListChargesForPairs :many
SELECT
    c."id", c."externalLineNo", c."apartmentId", c."dateFrom", c."dateTo",
    c."period", c."description", c."quantity", c."unit", c."unitPrice",
    c."totalAmount", c."createdAt", c."updatedAt"
FROM "Charge" c
WHERE c."apartmentId" = ANY(@apartment_ids::text[])
  AND c."period" = ANY(@periods::text[]);

-- name: DeleteChargesByIDs :execrows
DELETE FROM "Charge" WHERE id = ANY(@ids::text[]);

-- name: DeleteHoaCharges :execrows
DELETE FROM "Charge"
WHERE "apartmentId" IN (
    SELECT id FROM "Apartment" WHERE "homeownersAssociationId" = @hoa_id
);

-- name: ListStoredChargesByHoa :many
SELECT
    c."id", c."externalLineNo", c."apartmentId", c."dateFrom", c."dateTo",
    c."period", c."description", c."quantity", c."unit", c."unitPrice",
    c."totalAmount", c."createdAt", c."updatedAt",
    a."externalOwnerId", a."externalApartmentId"
FROM "Charge" c
JOIN "Apartment" a ON a."id" = c."apartmentId"
WHERE a."homeownersAssociationId" = @hoa_id;

-- name: ListImportNotifications :many
SELECT
    n."id", n."lineNo", n."apartmentId", n."description",
    n."quantity", n."unit", n."unitPrice", n."totalAmount",
    n."createdAt", n."updatedAt"
FROM "ChargeNotification" n
JOIN "Apartment" a ON a."id" = n."apartmentId"
WHERE a."homeownersAssociationId" = @hoa_id;

-- name: InsertImportNotification :exec
INSERT INTO "ChargeNotification" (
    id, "lineNo", "apartmentId", "description", "quantity", "unit", "unitPrice", "totalAmount", "createdAt", "updatedAt"
)
VALUES (
    @id, @line_no, @apartment_id, @description, @quantity, @unit, @unit_price, @total_amount, now(), now()
)
ON CONFLICT ("apartmentId", "lineNo") DO NOTHING;

-- name: UpdateImportNotification :exec
UPDATE "ChargeNotification"
SET "description" = @description, "quantity" = @quantity, "unit" = @unit,
    "unitPrice" = @unit_price, "totalAmount" = @total_amount, "updatedAt" = now()
WHERE id = @id;

-- name: DeleteNotificationsByIDs :execrows
DELETE FROM "ChargeNotification" WHERE id = ANY(@ids::text[]);

-- name: DeleteHoaNotifications :execrows
DELETE FROM "ChargeNotification"
WHERE "apartmentId" IN (
    SELECT id FROM "Apartment" WHERE "homeownersAssociationId" = @hoa_id
);
