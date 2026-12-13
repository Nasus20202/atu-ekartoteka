-- name: AdminExists :one
SELECT EXISTS (
    SELECT 1
    FROM "User"
    WHERE "role" = 'ADMIN'
);

-- Row counts of the tables tracked by the ekartoteka.db.size metric

-- name: CountHomeownersAssociationRows :one
SELECT count(*) FROM "HomeownersAssociation";

-- name: CountApartmentRows :one
SELECT count(*) FROM "Apartment";

-- name: CountChargeRows :one
SELECT count(*) FROM "Charge";

-- name: CountChargeNotificationRows :one
SELECT count(*) FROM "ChargeNotification";

-- name: CountPaymentRows :one
SELECT count(*) FROM "Payment";

-- name: CountUtilitySettlementRows :one
SELECT count(*) FROM "UtilitySettlement";

-- name: CountMeterReadingRows :one
SELECT count(*) FROM "MeterReading";

-- name: CountAnnualCostSettlementRows :one
SELECT count(*) FROM "AnnualCostSettlement";

-- name: CountUserRows :one
SELECT count(*) FROM "User";

-- name: CountVotingRows :one
SELECT count(*) FROM "Voting";

-- name: CountVotingBallotRows :one
SELECT count(*) FROM "VotingBallot";

-- name: CountVotingConfirmationRows :one
SELECT count(*) FROM "VotingConfirmation";

-- name: CountVotingsByStatus :many
SELECT "status", count(*) AS "count"
FROM "Voting"
GROUP BY "status";
