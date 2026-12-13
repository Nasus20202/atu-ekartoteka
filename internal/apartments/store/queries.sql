-- name: ListUserApartments :many
SELECT
    a."id" AS apt_id,
    a."externalOwnerId" AS apt_external_owner_id,
    a."externalApartmentId" AS apt_external_apartment_id,
    a."owner" AS apt_owner,
    a."email" AS apt_email,
    a."address" AS apt_address,
    a."building" AS apt_building,
    a."number" AS apt_number,
    a."postalCode" AS apt_postal_code,
    a."city" AS apt_city,
    a."shareNumerator" AS apt_share_numerator,
    a."shareDenominator" AS apt_share_denominator,
    a."shareRatio" AS apt_share_ratio,
    a."validFrom" AS apt_valid_from,
    a."validTo" AS apt_valid_to,
    a."isActive" AS apt_is_active,
    a."homeownersAssociationId" AS apt_hoa_id,
    a."userId" AS apt_user_id,
    a."createdAt" AS apt_created_at,
    a."updatedAt" AS apt_updated_at,
    h."id" AS hoa_id,
    h."externalId" AS hoa_external_id,
    h."name" AS hoa_name,
    h."header" AS hoa_header,
    h."footer" AS hoa_footer,
    h."apartmentsDataDate" AS hoa_apartments_data_date,
    h."chargesDataDate" AS hoa_charges_data_date,
    h."notificationsDataDate" AS hoa_notifications_data_date,
    h."createdAt" AS hoa_created_at,
    h."updatedAt" AS hoa_updated_at
FROM "Apartment" a
JOIN "HomeownersAssociation" h ON h."id" = a."homeownersAssociationId"
WHERE a."userId" = @user_id
ORDER BY a."number" ASC, a."id" ASC;

-- name: FindOwnedApartment :one
SELECT
    a."id" AS apt_id,
    a."externalOwnerId" AS apt_external_owner_id,
    a."externalApartmentId" AS apt_external_apartment_id,
    a."owner" AS apt_owner,
    a."email" AS apt_email,
    a."address" AS apt_address,
    a."building" AS apt_building,
    a."number" AS apt_number,
    a."postalCode" AS apt_postal_code,
    a."city" AS apt_city,
    a."shareNumerator" AS apt_share_numerator,
    a."shareDenominator" AS apt_share_denominator,
    a."shareRatio" AS apt_share_ratio,
    a."validFrom" AS apt_valid_from,
    a."validTo" AS apt_valid_to,
    a."isActive" AS apt_is_active,
    a."homeownersAssociationId" AS apt_hoa_id,
    a."userId" AS apt_user_id,
    a."createdAt" AS apt_created_at,
    a."updatedAt" AS apt_updated_at,
    h."id" AS hoa_id,
    h."externalId" AS hoa_external_id,
    h."name" AS hoa_name,
    h."header" AS hoa_header,
    h."footer" AS hoa_footer,
    h."apartmentsDataDate" AS hoa_apartments_data_date,
    h."chargesDataDate" AS hoa_charges_data_date,
    h."notificationsDataDate" AS hoa_notifications_data_date,
    h."createdAt" AS hoa_created_at,
    h."updatedAt" AS hoa_updated_at
FROM "Apartment" a
JOIN "HomeownersAssociation" h ON h."id" = a."homeownersAssociationId"
WHERE a."id" = @id AND a."userId" = @user_id;

-- name: ListUserApartmentOptions :many
SELECT
    a."id", a."address", a."building", a."number", a."owner",
    h."name" AS hoa_name
FROM "Apartment" a
JOIN "HomeownersAssociation" h ON h."id" = a."homeownersAssociationId"
WHERE a."userId" = @user_id
ORDER BY a."address" ASC, a."number" ASC, a."id" ASC;

-- name: ListUserChargeNotifications :many
SELECT
    n."id", n."lineNo", n."apartmentId", n."description",
    n."quantity", n."unit", n."unitPrice", n."totalAmount",
    n."createdAt", n."updatedAt"
FROM "ChargeNotification" n
JOIN "Apartment" a ON a."id" = n."apartmentId"
WHERE a."userId" = @user_id
ORDER BY a."number" ASC, a."id" ASC, n."lineNo" ASC;

-- name: ListAdminApartments :many
SELECT
    a."id", a."externalOwnerId", a."externalApartmentId", a."owner", a."email",
    a."address", a."building", a."number", a."postalCode", a."city",
    a."shareRatio", a."isActive"
FROM "Apartment" a
WHERE (@hoa_id::text = '' OR a."homeownersAssociationId" = @hoa_id)
  AND (NOT @active_only::boolean OR a."isActive")
  AND (@assignable_to::text = '' OR a."userId" IS NULL OR a."userId" = @assignable_to)
  AND (@search_mode::int = 0 OR (
    @search_mode::int = 1 AND (
      a."number" ILIKE @p_number OR a."owner" ILIKE @p_owner OR a."email" ILIKE @p_email
      OR a."address" ILIKE @p_address OR a."building" ILIKE @p_building OR a."city" ILIKE @p_city
      OR a."externalOwnerId" ILIKE @p_ext_owner OR a."externalApartmentId" ILIKE @p_ext_apt
      OR (@has_addr_building::boolean AND a."address" ILIKE @p_addr2 AND a."building" ILIKE @p_building2)
    )
  ) OR (
    @search_mode::int = 2 AND (
      (NOT @has_slash_building::boolean OR a."building" ILIKE @p_slash_building
        OR (@has_slash_addr::boolean AND a."address" ILIKE @p_slash_address AND a."building" ILIKE @p_slash_building2))
      AND (NOT @has_slash_number::boolean OR a."number" ILIKE @p_slash_number)
    )
  ))
ORDER BY
    CASE WHEN @sort_key::text = 'label' AND @sort_order::text = 'asc' THEN a."address" END ASC NULLS FIRST,
    CASE WHEN @sort_key::text = 'label' AND @sort_order::text = 'desc' THEN a."address" END DESC NULLS FIRST,
    CASE WHEN @sort_key::text = 'label' AND @sort_order::text = 'asc' THEN a."building" END ASC NULLS FIRST,
    CASE WHEN @sort_key::text = 'label' AND @sort_order::text = 'desc' THEN a."building" END DESC NULLS FIRST,
    CASE WHEN @sort_key::text = 'owner' AND @sort_order::text = 'asc' THEN a."owner" END ASC NULLS FIRST,
    CASE WHEN @sort_key::text = 'owner' AND @sort_order::text = 'desc' THEN a."owner" END DESC NULLS LAST,
    CASE WHEN @sort_key::text = 'share' AND @sort_order::text = 'asc' THEN a."shareRatio" END ASC NULLS LAST,
    CASE WHEN @sort_key::text = 'share' AND @sort_order::text = 'desc' THEN a."shareRatio" END DESC NULLS FIRST,
    CASE WHEN @sort_key::text = 'status' THEN (CASE WHEN @sort_order::text = 'asc' THEN NOT a."isActive" ELSE a."isActive" END) END ASC,
    CASE WHEN @sort_key::text = 'label' AND @sort_order::text = 'asc' THEN a."number" END ASC,
    CASE WHEN @sort_key::text = 'label' AND @sort_order::text = 'desc' THEN a."number" END DESC,
    a."building" ASC NULLS FIRST, a."number" ASC, a."id" ASC
LIMIT @page_limit::bigint OFFSET @page_offset::bigint;

-- name: CountAdminApartments :one
SELECT count(*)
FROM "Apartment" a
WHERE (@hoa_id::text = '' OR a."homeownersAssociationId" = @hoa_id)
  AND (NOT @active_only::boolean OR a."isActive")
  AND (@assignable_to::text = '' OR a."userId" IS NULL OR a."userId" = @assignable_to)
  AND (@search_mode::int = 0 OR (
    @search_mode::int = 1 AND (
      a."number" ILIKE @p_number OR a."owner" ILIKE @p_owner OR a."email" ILIKE @p_email
      OR a."address" ILIKE @p_address OR a."building" ILIKE @p_building OR a."city" ILIKE @p_city
      OR a."externalOwnerId" ILIKE @p_ext_owner OR a."externalApartmentId" ILIKE @p_ext_apt
      OR (@has_addr_building::boolean AND a."address" ILIKE @p_addr2 AND a."building" ILIKE @p_building2)
    )
  ) OR (
    @search_mode::int = 2 AND (
      (NOT @has_slash_building::boolean OR a."building" ILIKE @p_slash_building
        OR (@has_slash_addr::boolean AND a."address" ILIKE @p_slash_address AND a."building" ILIKE @p_slash_building2))
      AND (NOT @has_slash_number::boolean OR a."number" ILIKE @p_slash_number)
    )
  ));

-- name: FindHoaNoticeByID :one
SELECT id, "externalId", name, header, footer
FROM "HomeownersAssociation"
WHERE id = @hoa_id;

-- name: FindAdminApartment :one
SELECT
    a."id" AS apt_id,
    a."externalOwnerId" AS apt_external_owner_id,
    a."externalApartmentId" AS apt_external_apartment_id,
    a."owner" AS apt_owner,
    a."email" AS apt_email,
    a."address" AS apt_address,
    a."building" AS apt_building,
    a."number" AS apt_number,
    a."postalCode" AS apt_postal_code,
    a."city" AS apt_city,
    a."shareNumerator" AS apt_share_numerator,
    a."shareDenominator" AS apt_share_denominator,
    a."shareRatio" AS apt_share_ratio,
    a."validFrom" AS apt_valid_from,
    a."validTo" AS apt_valid_to,
    a."isActive" AS apt_is_active,
    a."homeownersAssociationId" AS apt_hoa_id,
    a."userId" AS apt_user_id,
    a."createdAt" AS apt_created_at,
    a."updatedAt" AS apt_updated_at,
    h."id" AS hoa_id,
    h."externalId" AS hoa_external_id,
    h."name" AS hoa_name,
    u."id" AS usr_id,
    u."name" AS usr_name,
    u."email" AS usr_email
FROM "Apartment" a
JOIN "HomeownersAssociation" h ON h."id" = a."homeownersAssociationId"
LEFT JOIN "User" u ON u."id" = a."userId"
WHERE a."id" = @apartment_id;

-- name: ListApartmentChargeNotifications :many
SELECT
    n."id", n."lineNo", n."apartmentId", n."description",
    n."quantity", n."unit", n."unitPrice", n."totalAmount",
    n."createdAt", n."updatedAt"
FROM "ChargeNotification" n
WHERE n."apartmentId" = @apartment_id
ORDER BY n."lineNo" ASC;

-- name: UpdateApartmentActive :one
UPDATE "Apartment"
SET "isActive" = @is_active, "updatedAt" = now()
WHERE id = @id
RETURNING id, "isActive";

-- name: ListHoaIDsWithUnassigned :many
SELECT h.id
FROM "HomeownersAssociation" h
WHERE EXISTS (
    SELECT 1 FROM "Apartment" a
    WHERE a."homeownersAssociationId" = h.id
      AND a."userId" IS NULL AND a."email" IS NOT NULL
      AND (CASE WHEN @assignable::boolean THEN a."email" = ANY(@emails::text[])
                ELSE NOT (a."email" = ANY(@emails::text[])) END)
)
ORDER BY h.name ASC, h.id ASC
LIMIT @page_limit::bigint OFFSET @page_offset::bigint;

-- name: CountHoasWithUnassigned :one
SELECT count(*)
FROM "HomeownersAssociation" h
WHERE EXISTS (
    SELECT 1 FROM "Apartment" a
    WHERE a."homeownersAssociationId" = h.id
      AND a."userId" IS NULL AND a."email" IS NOT NULL
      AND (CASE WHEN @assignable::boolean THEN a."email" = ANY(@emails::text[])
                ELSE NOT (a."email" = ANY(@emails::text[])) END)
);

-- name: ListUnassignedApartments :many
SELECT
    a."id", a."number", a."building", a."owner", a."email", a."isActive",
    h."id" AS hoa_id, h."name" AS hoa_name
FROM "Apartment" a
JOIN "HomeownersAssociation" h ON h."id" = a."homeownersAssociationId"
WHERE a."userId" IS NULL AND a."email" IS NOT NULL
  AND a."homeownersAssociationId" = ANY(@hoa_ids::text[])
  AND (CASE WHEN @assignable::boolean THEN a."email" = ANY(@emails::text[])
            ELSE NOT (a."email" = ANY(@emails::text[])) END)
ORDER BY h."name" ASC, a."building" ASC NULLS FIRST, a."number" ASC, a."id" ASC;

-- name: ListAssignedAddressKeys :many
SELECT "homeownersAssociationId", "building", "number"
FROM "Apartment"
WHERE "userId" IS NOT NULL
  AND "homeownersAssociationId" = ANY(@hoa_ids::text[]);

-- name: CountApartmentAvailability :one
SELECT
    COUNT(*)::bigint AS found,
    COUNT(*) FILTER (WHERE "userId" IS NOT NULL AND "userId" <> @user_id)::bigint AS occupied_by_others
FROM "Apartment"
WHERE "id" = ANY(@apartment_ids::text[]);

-- name: ListUnassignedApartmentsByIDs :many
SELECT "id", "email", "owner"
FROM "Apartment"
WHERE "id" = ANY(@apartment_ids::text[])
  AND "userId" IS NULL
  AND "email" IS NOT NULL;

-- name: AssignUnassignedApartments :execrows
UPDATE "Apartment"
SET "userId" = @user_id, "updatedAt" = @now
WHERE "id" = ANY(@apartment_ids::text[])
  AND "userId" IS NULL;

-- name: ListImportApartments :many
SELECT
    a."id", a."externalOwnerId", a."externalApartmentId", a."owner", a."email",
    a."address", a."building", a."number", a."postalCode", a."city",
    a."shareNumerator", a."shareDenominator", a."validFrom", a."validTo",
    a."isActive", a."homeownersAssociationId", a."userId", a."createdAt", a."updatedAt"
FROM "Apartment" a
WHERE a."homeownersAssociationId" = @hoa_id;

-- name: InsertImportApartment :exec
INSERT INTO "Apartment" (
    id, "externalOwnerId", "externalApartmentId", "owner", "email", "address",
    "building", "number", "postalCode", "city", "shareNumerator", "shareDenominator",
    "validFrom", "validTo", "isActive", "homeownersAssociationId", "createdAt", "updatedAt"
)
VALUES (
    @id, @external_owner_id, @external_apartment_id, @owner, @email, @address,
    @building, @number, @postal_code, @city, @share_numerator, @share_denominator,
    @valid_from, @valid_to, @is_active, @hoa_id, now(), now()
)
ON CONFLICT ("externalOwnerId", "externalApartmentId") DO NOTHING;

-- name: UpdateImportApartment :exec
UPDATE "Apartment"
SET "owner" = @owner, "email" = @email, "address" = @address, "building" = @building,
    "number" = @number, "postalCode" = @postal_code, "city" = @city,
    "shareNumerator" = @share_numerator, "shareDenominator" = @share_denominator,
    "validFrom" = @valid_from, "validTo" = @valid_to, "isActive" = @is_active,
    "homeownersAssociationId" = @hoa_id, "updatedAt" = now()
WHERE id = @id;

-- name: DeactivateImportApartments :execrows
UPDATE "Apartment"
SET "isActive" = false, "updatedAt" = now()
WHERE id = ANY(@ids::text[]) AND "isActive";
