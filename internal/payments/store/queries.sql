-- name: ListUserPaymentsFromYear :many
SELECT
    p."id", p."apartmentId", p."year", p."dateFrom", p."dateTo",
    p."openingBalance", p."openingDebt", p."openingSurplus",
    p."januaryPayments", p."februaryPayments", p."marchPayments", p."aprilPayments",
    p."mayPayments", p."junePayments", p."julyPayments", p."augustPayments",
    p."septemberPayments", p."octoberPayments", p."novemberPayments", p."decemberPayments",
    p."createdAt", p."updatedAt"
FROM "Payment" p
JOIN "Apartment" a ON a."id" = p."apartmentId"
WHERE a."userId" = @user_id AND p."year" >= @start_year
ORDER BY a."number" ASC, a."id" ASC, p."year" DESC;

-- name: FindApartmentPaymentByYear :one
SELECT
    p."id", p."apartmentId", p."year", p."dateFrom", p."dateTo",
    p."openingBalance", p."openingDebt", p."openingSurplus",
    p."januaryPayments", p."februaryPayments", p."marchPayments", p."aprilPayments",
    p."mayPayments", p."junePayments", p."julyPayments", p."augustPayments",
    p."septemberPayments", p."octoberPayments", p."novemberPayments", p."decemberPayments",
    p."createdAt", p."updatedAt"
FROM "Payment" p
JOIN "Apartment" a ON a."id" = p."apartmentId"
WHERE p."apartmentId" = @apartment_id AND a."userId" = @user_id AND p."year" = @year;

-- name: ListApartmentPaymentYears :many
SELECT p."year"
FROM "Payment" p
JOIN "Apartment" a ON a."id" = p."apartmentId"
WHERE p."apartmentId" = @apartment_id AND a."userId" = @user_id AND p."year" >= @start_year
ORDER BY p."year" DESC;

-- name: ListAllApartmentPayments :many
SELECT
    p."id", p."apartmentId", p."year", p."dateFrom", p."dateTo",
    p."openingBalance", p."openingDebt", p."openingSurplus",
    p."januaryPayments", p."februaryPayments", p."marchPayments", p."aprilPayments",
    p."mayPayments", p."junePayments", p."julyPayments", p."augustPayments",
    p."septemberPayments", p."octoberPayments", p."novemberPayments", p."decemberPayments",
    p."createdAt", p."updatedAt"
FROM "Payment" p
WHERE p."apartmentId" = @apartment_id
ORDER BY p."year" DESC;

-- name: ListImportPayments :many
SELECT
    p."id", p."apartmentId", p."year", p."dateFrom", p."dateTo",
    p."openingDebt", p."openingSurplus", p."openingBalance", p."closingBalance",
    p."januaryPayments", p."februaryPayments", p."marchPayments", p."aprilPayments",
    p."mayPayments", p."junePayments", p."julyPayments", p."augustPayments",
    p."septemberPayments", p."octoberPayments", p."novemberPayments", p."decemberPayments",
    p."januaryCharges", p."februaryCharges", p."marchCharges", p."aprilCharges",
    p."mayCharges", p."juneCharges", p."julyCharges", p."augustCharges",
    p."septemberCharges", p."octoberCharges", p."novemberCharges", p."decemberCharges",
    p."createdAt", p."updatedAt"
FROM "Payment" p
WHERE p."apartmentId" = ANY(@apartment_ids::text[])
  AND p."year" = ANY(@years::int[]);

-- name: InsertImportPayment :exec
INSERT INTO "Payment" (
    id, "apartmentId", "year", "dateFrom", "dateTo",
    "openingDebt", "openingSurplus", "openingBalance", "closingBalance",
    "januaryPayments", "februaryPayments", "marchPayments", "aprilPayments",
    "mayPayments", "junePayments", "julyPayments", "augustPayments",
    "septemberPayments", "octoberPayments", "novemberPayments", "decemberPayments",
    "januaryCharges", "februaryCharges", "marchCharges", "aprilCharges",
    "mayCharges", "juneCharges", "julyCharges", "augustCharges",
    "septemberCharges", "octoberCharges", "novemberCharges", "decemberCharges",
    "createdAt", "updatedAt"
)
VALUES (
    @id, @apartment_id, @year, @date_from, @date_to,
    @opening_debt, @opening_surplus, @opening_balance, @closing_balance,
    @january_payments, @february_payments, @march_payments, @april_payments,
    @may_payments, @june_payments, @july_payments, @august_payments,
    @september_payments, @october_payments, @november_payments, @december_payments,
    @january_charges, @february_charges, @march_charges, @april_charges,
    @may_charges, @june_charges, @july_charges, @august_charges,
    @september_charges, @october_charges, @november_charges, @december_charges,
    now(), now()
)
ON CONFLICT ("apartmentId", "year") DO NOTHING;

-- name: UpdateImportPayment :exec
UPDATE "Payment"
SET "dateFrom" = @date_from, "dateTo" = @date_to,
    "openingDebt" = @opening_debt, "openingSurplus" = @opening_surplus,
    "openingBalance" = @opening_balance, "closingBalance" = @closing_balance,
    "januaryPayments" = @january_payments, "februaryPayments" = @february_payments,
    "marchPayments" = @march_payments, "aprilPayments" = @april_payments,
    "mayPayments" = @may_payments, "junePayments" = @june_payments,
    "julyPayments" = @july_payments, "augustPayments" = @august_payments,
    "septemberPayments" = @september_payments, "octoberPayments" = @october_payments,
    "novemberPayments" = @november_payments, "decemberPayments" = @december_payments,
    "januaryCharges" = @january_charges, "februaryCharges" = @february_charges,
    "marchCharges" = @march_charges, "aprilCharges" = @april_charges,
    "mayCharges" = @may_charges, "juneCharges" = @june_charges, "julyCharges" = @july_charges,
    "augustCharges" = @august_charges, "septemberCharges" = @september_charges,
    "octoberCharges" = @october_charges, "novemberCharges" = @november_charges,
    "decemberCharges" = @december_charges,
    "updatedAt" = now()
WHERE id = @id;

-- name: DeleteHoaPayments :execrows
DELETE FROM "Payment"
WHERE "apartmentId" IN (
    SELECT id FROM "Apartment" WHERE "homeownersAssociationId" = @hoa_id
);

-- name: ListPreviousYearPayments :many
SELECT
    p."apartmentId", p."year", p."dateTo", p."openingBalance", p."closingBalance",
    p."januaryPayments", p."februaryPayments", p."marchPayments", p."aprilPayments",
    p."mayPayments", p."junePayments", p."julyPayments", p."augustPayments",
    p."septemberPayments", p."octoberPayments", p."novemberPayments", p."decemberPayments"
FROM "Payment" p
WHERE p."apartmentId" = ANY(@apartment_ids::text[])
  AND p."year" = ANY(@years::int[]);

-- name: ListStoredPaymentsByHoa :many
SELECT
    p."id", p."apartmentId", p."year", p."dateFrom", p."dateTo",
    p."openingDebt", p."openingSurplus", p."openingBalance", p."closingBalance",
    p."januaryPayments", p."februaryPayments", p."marchPayments", p."aprilPayments",
    p."mayPayments", p."junePayments", p."julyPayments", p."augustPayments",
    p."septemberPayments", p."octoberPayments", p."novemberPayments", p."decemberPayments",
    p."januaryCharges", p."februaryCharges", p."marchCharges", p."aprilCharges",
    p."mayCharges", p."juneCharges", p."julyCharges", p."augustCharges",
    p."septemberCharges", p."octoberCharges", p."novemberCharges", p."decemberCharges",
    p."createdAt", p."updatedAt",
    a."externalOwnerId", a."externalApartmentId"
FROM "Payment" p
JOIN "Apartment" a ON a."id" = p."apartmentId"
WHERE a."homeownersAssociationId" = @hoa_id
ORDER BY p."apartmentId" ASC, p."year" ASC;
