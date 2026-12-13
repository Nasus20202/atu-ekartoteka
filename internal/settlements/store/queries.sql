-- name: ListUtilityPeriods :many
SELECT s."id", s."periodFrom", s."periodTo"
FROM "UtilitySettlement" s
JOIN "Apartment" a ON a."id" = s."apartmentId"
WHERE a."userId" = @user_id
  AND s."apartmentId" = @apartment_id
  AND s."periodTo" >= @period_from
ORDER BY s."periodTo" DESC, s."periodFrom" DESC;

-- name: ListAnnualPeriods :many
SELECT s."id", s."periodFrom", s."periodTo"
FROM "AnnualCostSettlement" s
JOIN "Apartment" a ON a."id" = s."apartmentId"
WHERE a."userId" = @user_id
  AND s."apartmentId" = @apartment_id
  AND s."periodTo" >= @period_from
ORDER BY s."periodTo" DESC, s."periodFrom" DESC;

-- name: FindUtilitySettlement :one
SELECT s."id", s."periodFrom", s."periodTo", s."issuedOn", s."printedOwner", s."sourceFileName", s."totalAmount"
FROM "UtilitySettlement" s
JOIN "Apartment" a ON a."id" = s."apartmentId"
WHERE a."userId" = @user_id
  AND s."apartmentId" = @apartment_id
  AND s."periodTo" >= @period_from
  AND s."id" = @id;

-- name: ListUtilityLines :many
SELECT l."id", l."kind", l."description", l."dateFrom", l."dateTo", l."quantity", l."unitPrice", l."amount"
FROM "UtilitySettlementLine" l
WHERE l."settlementId" = @settlement_id
ORDER BY l."lineNo" ASC;

-- name: ListUtilitySettlementReadings :many
SELECT r."id", r."device", r."serialNumber", r."label", r."unit", r."startDate", r."startValue", r."endDate", r."endValue", r."consumption"
FROM "MeterReading" r
WHERE r."settlementId" = @settlement_id
ORDER BY r."lineNo" ASC;

-- name: UtilityKindSums :many
SELECT l."kind", sum(l."amount")::numeric AS amount
FROM "UtilitySettlementLine" l
WHERE l."settlementId" = @settlement_id
GROUP BY l."kind";

-- name: UtilityCodeSums :many
SELECT s."code",
       sum(s."consumption")::numeric AS consumption,
       sum(s."advanceQuantity")::numeric AS advance_quantity,
       sum(s."difference")::numeric AS difference,
       sum(s."amount")::numeric AS amount
FROM "UtilitySettlementSummary" s
WHERE s."settlementId" = @settlement_id
GROUP BY s."code"
ORDER BY min(s."lineNo") ASC;

-- name: FindAnnualSettlement :one
SELECT s."id", s."periodFrom", s."periodTo", s."issuedOn", s."printedOwner", s."sourceFileName", s."totalAmount"
FROM "AnnualCostSettlement" s
JOIN "Apartment" a ON a."id" = s."apartmentId"
WHERE a."userId" = @user_id
  AND s."apartmentId" = @apartment_id
  AND s."periodTo" >= @period_from
  AND s."id" = @id;

-- name: ListAnnualItems :many
SELECT i."id", i."title", i."basisDescription", i."periodFrom", i."periodTo",
       i."communityAmount", i."flatBasis", i."communityBasis", i."coefficient", i."amount"
FROM "AnnualCostSettlementItem" i
WHERE i."settlementId" = @settlement_id
ORDER BY i."lineNo" ASC;

-- name: ListMeterReadings :many
SELECT
    r."id", r."device", r."serialNumber", r."label", r."unit",
    r."startDate", r."startValue", r."endDate", r."endValue", r."consumption",
    COALESCE(
        (SELECT array_agg(s."code" ORDER BY s."lineNo" ASC)
         FROM "UtilitySettlementSummary" s
         WHERE s."settlementId" = r."settlementId"),
        ARRAY[]::text[]
    )::text[] AS codes
FROM "MeterReading" r
JOIN "UtilitySettlement" us ON us."id" = r."settlementId"
JOIN "Apartment" a ON a."id" = us."apartmentId"
WHERE a."userId" = @user_id
  AND us."apartmentId" = @apartment_id
  AND us."periodTo" >= @period_from
  AND (sqlc.narg('device')::text IS NULL OR r."device" = sqlc.narg('device')::text)
ORDER BY
    CASE WHEN @sort_key::text = 'device' AND @sort_direction::text = 'asc' THEN r."device" END ASC,
    CASE WHEN @sort_key::text = 'device' AND @sort_direction::text = 'desc' THEN r."device" END DESC,
    CASE WHEN @sort_key::text = 'serialNumber' AND @sort_direction::text = 'asc' THEN r."serialNumber" END ASC,
    CASE WHEN @sort_key::text = 'serialNumber' AND @sort_direction::text = 'desc' THEN r."serialNumber" END DESC,
    CASE WHEN @sort_key::text = 'startDate' AND @sort_direction::text = 'asc' THEN r."startDate" END ASC,
    CASE WHEN @sort_key::text = 'startDate' AND @sort_direction::text = 'desc' THEN r."startDate" END DESC,
    CASE WHEN @sort_key::text = 'startValue' AND @sort_direction::text = 'asc' THEN r."startValue" END ASC,
    CASE WHEN @sort_key::text = 'startValue' AND @sort_direction::text = 'desc' THEN r."startValue" END DESC,
    CASE WHEN @sort_key::text = 'endDate' AND @sort_direction::text = 'asc' THEN r."endDate" END ASC,
    CASE WHEN @sort_key::text = 'endDate' AND @sort_direction::text = 'desc' THEN r."endDate" END DESC,
    CASE WHEN @sort_key::text = 'endValue' AND @sort_direction::text = 'asc' THEN r."endValue" END ASC,
    CASE WHEN @sort_key::text = 'endValue' AND @sort_direction::text = 'desc' THEN r."endValue" END DESC,
    CASE WHEN @sort_key::text = 'consumption' AND @sort_direction::text = 'asc' THEN r."consumption" END ASC,
    CASE WHEN @sort_key::text = 'consumption' AND @sort_direction::text = 'desc' THEN r."consumption" END DESC,
    r."endDate" DESC, r."device" ASC, r."id" ASC;

-- name: ListMeterOptions :many
SELECT r."device", max(r."label")::text AS label
FROM "MeterReading" r
JOIN "UtilitySettlement" us ON us."id" = r."settlementId"
JOIN "Apartment" a ON a."id" = us."apartmentId"
WHERE a."userId" = @user_id
  AND us."apartmentId" = @apartment_id
  AND us."periodTo" >= @period_from
GROUP BY r."device"
ORDER BY r."device" ASC;

-- name: ListAdminUtilityPeriods :many
SELECT s."id", s."periodFrom", s."periodTo"
FROM "UtilitySettlement" s
WHERE s."apartmentId" = @apartment_id
ORDER BY s."periodTo" DESC, s."periodFrom" DESC;

-- name: ListAdminAnnualPeriods :many
SELECT s."id", s."periodFrom", s."periodTo"
FROM "AnnualCostSettlement" s
WHERE s."apartmentId" = @apartment_id
ORDER BY s."periodTo" DESC, s."periodFrom" DESC;

-- name: FindAdminUtilitySettlement :one
SELECT s."id", s."periodFrom", s."periodTo", s."issuedOn", s."printedOwner", s."sourceFileName", s."totalAmount"
FROM "UtilitySettlement" s
WHERE s."apartmentId" = @apartment_id AND s."id" = @id;

-- name: FindAdminAnnualSettlement :one
SELECT s."id", s."periodFrom", s."periodTo", s."issuedOn", s."printedOwner", s."sourceFileName", s."totalAmount"
FROM "AnnualCostSettlement" s
WHERE s."apartmentId" = @apartment_id AND s."id" = @id;

-- name: ListAdminMeterReadings :many
SELECT
    r."id", r."device", r."serialNumber", r."label", r."unit",
    r."startDate", r."startValue", r."endDate", r."endValue", r."consumption",
    COALESCE(
        (SELECT array_agg(s."code" ORDER BY s."lineNo" ASC)
         FROM "UtilitySettlementSummary" s
         WHERE s."settlementId" = r."settlementId"),
        ARRAY[]::text[]
    )::text[] AS codes
FROM "MeterReading" r
JOIN "UtilitySettlement" us ON us."id" = r."settlementId"
WHERE us."apartmentId" = @apartment_id
  AND (sqlc.narg('device')::text IS NULL OR r."device" = sqlc.narg('device')::text)
ORDER BY
    CASE WHEN @sort_key::text = 'device' AND @sort_direction::text = 'asc' THEN r."device" END ASC,
    CASE WHEN @sort_key::text = 'device' AND @sort_direction::text = 'desc' THEN r."device" END DESC,
    CASE WHEN @sort_key::text = 'serialNumber' AND @sort_direction::text = 'asc' THEN r."serialNumber" END ASC,
    CASE WHEN @sort_key::text = 'serialNumber' AND @sort_direction::text = 'desc' THEN r."serialNumber" END DESC,
    CASE WHEN @sort_key::text = 'startDate' AND @sort_direction::text = 'asc' THEN r."startDate" END ASC,
    CASE WHEN @sort_key::text = 'startDate' AND @sort_direction::text = 'desc' THEN r."startDate" END DESC,
    CASE WHEN @sort_key::text = 'startValue' AND @sort_direction::text = 'asc' THEN r."startValue" END ASC,
    CASE WHEN @sort_key::text = 'startValue' AND @sort_direction::text = 'desc' THEN r."startValue" END DESC,
    CASE WHEN @sort_key::text = 'endDate' AND @sort_direction::text = 'asc' THEN r."endDate" END ASC,
    CASE WHEN @sort_key::text = 'endDate' AND @sort_direction::text = 'desc' THEN r."endDate" END DESC,
    CASE WHEN @sort_key::text = 'endValue' AND @sort_direction::text = 'asc' THEN r."endValue" END ASC,
    CASE WHEN @sort_key::text = 'endValue' AND @sort_direction::text = 'desc' THEN r."endValue" END DESC,
    CASE WHEN @sort_key::text = 'consumption' AND @sort_direction::text = 'asc' THEN r."consumption" END ASC,
    CASE WHEN @sort_key::text = 'consumption' AND @sort_direction::text = 'desc' THEN r."consumption" END DESC,
    r."endDate" DESC, r."device" ASC, r."id" ASC;

-- name: ListAdminMeterOptions :many
SELECT r."device", max(r."label")::text AS label
FROM "MeterReading" r
JOIN "UtilitySettlement" us ON us."id" = r."settlementId"
WHERE us."apartmentId" = @apartment_id
GROUP BY r."device"
ORDER BY r."device" ASC;

-- name: FindCandidatesByExternalID :many
SELECT a."id", a."externalApartmentId", a."homeownersAssociationId", a."owner",
       a."address", a."building", a."number", a."validFrom", a."validTo"
FROM "Apartment" a
WHERE a."externalApartmentId" = @external_id;

-- name: FindCandidatesByAddress :many
SELECT a."id", a."externalApartmentId", a."homeownersAssociationId", a."owner",
       a."address", a."building", a."number", a."validFrom", a."validTo"
FROM "Apartment" a
WHERE lower(a."number") = lower(@number)
  AND a."building" IS NOT NULL AND lower(a."building") = lower(@building)
  AND a."address" IS NOT NULL
  AND (lower(a."address") = lower(@street)
       OR right(lower(a."address"), length(@street) + 1) = ' ' || lower(@street));

-- name: ListApartmentCharges :many
SELECT c."period", c."description", c."quantity", c."unitPrice", c."totalAmount"
FROM "Charge" c
WHERE c."apartmentId" = @apartment_id AND c."period" = ANY(@periods::text[]);

-- name: CommunityChargeTotals :many
SELECT c."description", sum(c."totalAmount")::numeric AS total
FROM "Charge" c
JOIN "Apartment" a ON a."id" = c."apartmentId"
WHERE a."homeownersAssociationId" = @hoa_id
  AND c."period" >= @year_start AND c."period" <= @year_end
GROUP BY c."description";

-- name: CommunityAllocatedDescriptions :many
SELECT DISTINCT c."description"
FROM "Charge" c
JOIN "Apartment" a ON a."id" = c."apartmentId"
WHERE a."homeownersAssociationId" = @hoa_id
  AND c."period" = @december_period AND c."unitPrice" = 1;

-- name: ListOverlappingUtilityPeriods :many
SELECT s."periodFrom", s."periodTo"
FROM "UtilitySettlement" s
WHERE s."apartmentId" = @apartment_id
  AND s."periodFrom" <= @period_to AND s."periodTo" >= @period_from
  AND NOT (s."periodFrom" = @period_from AND s."periodTo" = @period_to)
  AND NOT EXISTS (
    SELECT 1 FROM unnest(@replaced_froms::timestamp[]) WITH ORDINALITY AS r(f, ord)
    JOIN unnest(@replaced_tos::timestamp[]) WITH ORDINALITY AS r2(t, ord2) ON r2.ord2 = r.ord
    WHERE s."periodFrom" = r.f AND s."periodTo" = r2.t
  )
ORDER BY s."periodFrom" ASC;

-- name: ListOverlappingAnnualPeriods :many
SELECT s."periodFrom", s."periodTo"
FROM "AnnualCostSettlement" s
WHERE s."apartmentId" = @apartment_id
  AND s."periodFrom" <= @period_to AND s."periodTo" >= @period_from
  AND NOT (s."periodFrom" = @period_from AND s."periodTo" = @period_to)
  AND NOT EXISTS (
    SELECT 1 FROM unnest(@replaced_froms::timestamp[]) WITH ORDINALITY AS r(f, ord)
    JOIN unnest(@replaced_tos::timestamp[]) WITH ORDINALITY AS r2(t, ord2) ON r2.ord2 = r.ord
    WHERE s."periodFrom" = r.f AND s."periodTo" = r2.t
  )
ORDER BY s."periodFrom" ASC;

-- name: ListMeterHistory :many
SELECT r."serialNumber", a."externalApartmentId", r."startDate", r."startValue", r."endDate", r."endValue"
FROM "MeterReading" r
JOIN "UtilitySettlement" s ON s."id" = r."settlementId"
JOIN "Apartment" a ON a."id" = s."apartmentId"
WHERE NOT (s."apartmentId" = @apartment_id AND s."periodFrom" = @period_from AND s."periodTo" = @period_to)
  AND NOT EXISTS (
    SELECT 1 FROM unnest(@replaced_hoas::text[]) WITH ORDINALITY AS rp(hoa, ord)
    JOIN unnest(@replaced_froms::timestamp[]) WITH ORDINALITY AS rp2(f, ord2) ON rp2.ord2 = rp.ord
    JOIN unnest(@replaced_tos::timestamp[]) WITH ORDINALITY AS rp3(t, ord3) ON rp3.ord3 = rp.ord
    WHERE a."homeownersAssociationId" = rp.hoa AND s."periodFrom" = rp2.f AND s."periodTo" = rp3.t
  )
  AND EXISTS (
    SELECT 1 FROM unnest(@serials::text[]) WITH ORDINALITY AS rd(serial, ord)
    JOIN unnest(@starts::timestamp[]) WITH ORDINALITY AS rd2(sd, ord2) ON rd2.ord2 = rd.ord
    JOIN unnest(@ends::timestamp[]) WITH ORDINALITY AS rd3(ed, ord3) ON rd3.ord3 = rd.ord
    WHERE r."serialNumber" = rd.serial
      AND (r."endDate" = rd2.sd OR r."startDate" = rd3.ed OR a."externalApartmentId" <> @external_id)
  )
ORDER BY r."serialNumber" ASC, r."endDate" ASC;

-- name: FindUtilitySettlementByPeriod :one
SELECT s."id", s."printedOwner", s."periodFrom", s."periodTo", s."totalAmount"
FROM "UtilitySettlement" s
WHERE s."apartmentId" = @apartment_id AND s."periodFrom" = @period_from AND s."periodTo" = @period_to;

-- name: ListUtilitySummaries :many
SELECT s."code", s."consumption", s."advanceQuantity", s."difference", s."amount"
FROM "UtilitySettlementSummary" s
WHERE s."settlementId" = @settlement_id
ORDER BY s."lineNo" ASC;

-- name: FindAnnualSettlementByPeriod :one
SELECT s."id", s."printedOwner", s."periodFrom", s."periodTo", s."totalAmount"
FROM "AnnualCostSettlement" s
WHERE s."apartmentId" = @apartment_id AND s."periodFrom" = @period_from AND s."periodTo" = @period_to;

-- name: CountUtilityReplaced :one
SELECT count(*)
FROM "UtilitySettlement" s
JOIN "Apartment" a ON a."id" = s."apartmentId"
WHERE a."homeownersAssociationId" = @hoa_id
  AND EXISTS (
    SELECT 1 FROM unnest(@froms::timestamp[]) WITH ORDINALITY AS r(f, ord)
    JOIN unnest(@tos::timestamp[]) WITH ORDINALITY AS r2(t, ord2) ON r2.ord2 = r.ord
    WHERE s."periodFrom" = r.f AND s."periodTo" = r2.t
  );

-- name: CountAnnualReplaced :one
SELECT count(*)
FROM "AnnualCostSettlement" s
JOIN "Apartment" a ON a."id" = s."apartmentId"
WHERE a."homeownersAssociationId" = @hoa_id
  AND EXISTS (
    SELECT 1 FROM unnest(@froms::timestamp[]) WITH ORDINALITY AS r(f, ord)
    JOIN unnest(@tos::timestamp[]) WITH ORDINALITY AS r2(t, ord2) ON r2.ord2 = r.ord
    WHERE s."periodFrom" = r.f AND s."periodTo" = r2.t
  );

-- name: DeleteUtilityReplaced :execrows
DELETE FROM "UtilitySettlement"
WHERE "id" IN (
  SELECT s."id" FROM "UtilitySettlement" s
  JOIN "Apartment" a ON a."id" = s."apartmentId"
  WHERE a."homeownersAssociationId" = @hoa_id
    AND EXISTS (
      SELECT 1 FROM unnest(@froms::timestamp[]) WITH ORDINALITY AS r(f, ord)
      JOIN unnest(@tos::timestamp[]) WITH ORDINALITY AS r2(t, ord2) ON r2.ord2 = r.ord
      WHERE s."periodFrom" = r.f AND s."periodTo" = r2.t
    )
);

-- name: DeleteAnnualReplaced :execrows
DELETE FROM "AnnualCostSettlement"
WHERE "id" IN (
  SELECT s."id" FROM "AnnualCostSettlement" s
  JOIN "Apartment" a ON a."id" = s."apartmentId"
  WHERE a."homeownersAssociationId" = @hoa_id
    AND EXISTS (
      SELECT 1 FROM unnest(@froms::timestamp[]) WITH ORDINALITY AS r(f, ord)
      JOIN unnest(@tos::timestamp[]) WITH ORDINALITY AS r2(t, ord2) ON r2.ord2 = r.ord
      WHERE s."periodFrom" = r.f AND s."periodTo" = r2.t
    )
);

-- name: InsertUtilitySettlement :exec
INSERT INTO "UtilitySettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "createdAt", "updatedAt")
VALUES (@id, @apartment_id, @period_from, @period_to, @issued_on, @printed_owner, @source_file_name, @total_amount, @created_at, @updated_at);

-- name: UpdateUtilitySettlement :one
UPDATE "UtilitySettlement"
SET "issuedOn" = @issued_on, "printedOwner" = @printed_owner, "sourceFileName" = @source_file_name,
    "totalAmount" = @total_amount, "updatedAt" = @updated_at
WHERE "apartmentId" = @apartment_id AND "periodFrom" = @period_from AND "periodTo" = @period_to
RETURNING id;

-- name: DeleteUtilitySummaries :exec
DELETE FROM "UtilitySettlementSummary" WHERE "settlementId" = @settlement_id;

-- name: DeleteUtilityLines :exec
DELETE FROM "UtilitySettlementLine" WHERE "settlementId" = @settlement_id;

-- name: DeleteMeterReadings :exec
DELETE FROM "MeterReading" WHERE "settlementId" = @settlement_id;

-- name: InsertUtilitySummary :exec
INSERT INTO "UtilitySettlementSummary" (id, "lineNo", "settlementId", code, consumption, "advanceQuantity", difference, amount)
VALUES (@id, @line_no, @settlement_id, @code, @consumption, @advance_quantity, @difference, @amount);

-- name: InsertUtilityLine :exec
INSERT INTO "UtilitySettlementLine" (id, "lineNo", "settlementId", kind, description, "dateFrom", "dateTo", quantity, "unitPrice", amount)
VALUES (@id, @line_no, @settlement_id, @kind, @description, @date_from, @date_to, @quantity, @unit_price, @amount);

-- name: InsertMeterReading :exec
INSERT INTO "MeterReading" (id, "lineNo", "settlementId", device, "serialNumber", label, unit, "startDate", "startValue", "endDate", "endValue", consumption)
VALUES (@id, @line_no, @settlement_id, @device, @serial_number, @label, @unit, @start_date, @start_value, @end_date, @end_value, @consumption);

-- name: InsertAnnualSettlement :exec
INSERT INTO "AnnualCostSettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "createdAt", "updatedAt")
VALUES (@id, @apartment_id, @period_from, @period_to, @issued_on, @printed_owner, @source_file_name, @total_amount, @created_at, @updated_at);

-- name: UpdateAnnualSettlement :one
UPDATE "AnnualCostSettlement"
SET "issuedOn" = @issued_on, "printedOwner" = @printed_owner, "sourceFileName" = @source_file_name,
    "totalAmount" = @total_amount, "updatedAt" = @updated_at
WHERE "apartmentId" = @apartment_id AND "periodFrom" = @period_from AND "periodTo" = @period_to
RETURNING id;

-- name: DeleteAnnualItems :exec
DELETE FROM "AnnualCostSettlementItem" WHERE "settlementId" = @settlement_id;

-- name: InsertAnnualItem :exec
INSERT INTO "AnnualCostSettlementItem" (id, "lineNo", "settlementId", title, "basisDescription", "periodFrom", "periodTo", "communityAmount", "flatBasis", "communityBasis", coefficient, amount)
VALUES (@id, @line_no, @settlement_id, @title, @basis_description, @period_from, @period_to, @community_amount, @flat_basis, @community_basis, @coefficient, @amount);
