-- name: HoaStats :one
SELECT count(*) AS count, max("updatedAt")::timestamptz AS last_changed_at FROM "HomeownersAssociation";

-- name: ApartmentStats :one
SELECT count(*) AS count,
       count(*) FILTER (WHERE "isActive") AS active,
       max("updatedAt")::timestamptz AS last_changed_at
FROM "Apartment";

-- name: UserStats :one
SELECT count(*) AS count, max("updatedAt")::timestamptz AS last_changed_at FROM "User";

-- name: ChargeStats :one
SELECT count(*) AS count, coalesce(min("period")::text, '')::text AS range_from, coalesce(max("period")::text, '')::text AS range_to,
       max("updatedAt")::timestamptz AS last_changed_at
FROM "Charge";

-- name: NotificationStats :one
SELECT count(*) AS count, max("updatedAt")::timestamptz AS last_changed_at FROM "ChargeNotification";

-- name: PaymentStats :one
SELECT count(*) AS count, min("dateFrom")::timestamptz AS range_from, max("dateTo")::timestamptz AS range_to,
       max("updatedAt")::timestamptz AS last_changed_at
FROM "Payment";

-- name: UtilitySettlementStats :one
SELECT count(*) AS count, min("periodFrom")::timestamptz AS range_from, max("periodTo")::timestamptz AS range_to,
       max("updatedAt")::timestamptz AS last_changed_at
FROM "UtilitySettlement";

-- name: MeterReadingStats :one
SELECT count(*) AS count, min("startDate")::timestamptz AS range_from, max("endDate")::timestamptz AS range_to
FROM "MeterReading";

-- name: AnnualSettlementStats :one
SELECT count(*) AS count, min("periodFrom")::timestamptz AS range_from, max("periodTo")::timestamptz AS range_to,
       max("updatedAt")::timestamptz AS last_changed_at
FROM "AnnualCostSettlement";

-- name: ListAssociationsForStats :many
SELECT id, name, "apartmentsDataDate", "chargesDataDate", "notificationsDataDate"
FROM "HomeownersAssociation"
ORDER BY name ASC, id ASC;

-- name: ApartmentCountsByHoa :many
SELECT "homeownersAssociationId", count(*) AS count
FROM "Apartment"
GROUP BY "homeownersAssociationId";

-- name: ListApartmentOwners :many
SELECT id, "homeownersAssociationId" FROM "Apartment";

-- name: ChargeCountsByApartment :many
SELECT "apartmentId", count(*) AS count, max("period")::text AS last_period
FROM "Charge"
GROUP BY "apartmentId";

-- name: NotificationCountsByApartment :many
SELECT "apartmentId", count(*) AS count FROM "ChargeNotification" GROUP BY "apartmentId";

-- name: PaymentCountsByApartment :many
SELECT "apartmentId", count(*) AS count FROM "Payment" GROUP BY "apartmentId";

-- name: UtilitySettlementCountsByApartment :many
SELECT "apartmentId", count(*) AS count FROM "UtilitySettlement" GROUP BY "apartmentId";

-- name: AnnualSettlementCountsByApartment :many
SELECT "apartmentId", count(*) AS count FROM "AnnualCostSettlement" GROUP BY "apartmentId";
