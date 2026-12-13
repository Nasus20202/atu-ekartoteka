-- name: CountAwaitingVotings :one
-- Open votings in the user's HOAs in which at least one of the user's active
-- apartments has no ballot, cast online or entered by an admin.
SELECT count(*) FROM "Voting" v
WHERE v."status" = 'ACTIVE'
  AND (v."endsAt" IS NULL OR v."endsAt" > @now::timestamp)
  AND (
    SELECT count(*) FROM "VotingBallot" b
    JOIN "Apartment" a ON a."id" = b."apartmentId"
    WHERE b."votingId" = v."id" AND a."userId" = @user_id::text AND a."isActive"
  ) < (
    SELECT count(*) FROM "Apartment" a
    WHERE a."homeownersAssociationId" = v."hoaId" AND a."userId" = @user_id::text AND a."isActive"
  );

-- name: ListTenantVotings :many
SELECT
    v."id", v."title", v."status"::text AS status, v."endsAt",
    h."name" AS hoa_name,
    (SELECT count(*) FROM "Apartment" a
      WHERE a."homeownersAssociationId" = v."hoaId" AND a."userId" = @user_id::text AND a."isActive") AS apartment_count,
    (SELECT count(*) FROM "VotingQuestion" q WHERE q."votingId" = v."id") AS question_count,
    (SELECT count(*) FROM "VotingBallot" b
      JOIN "Apartment" a ON a."id" = b."apartmentId"
      WHERE b."votingId" = v."id" AND a."userId" = @user_id::text AND a."isActive") AS ballot_count
FROM "Voting" v
JOIN "HomeownersAssociation" h ON h."id" = v."hoaId"
WHERE v."status"::text = ANY(@statuses::text[])
  AND EXISTS (
    SELECT 1 FROM "Apartment" a
    WHERE a."homeownersAssociationId" = v."hoaId" AND a."userId" = @user_id::text AND a."isActive"
  )
ORDER BY v."createdAt" DESC, v."id" ASC;

-- name: FindTenantVoting :one
SELECT v."id", v."title", v."description", v."status"::text AS status, v."endsAt", v."allowAbstain",
    v."hoaId", h."name" AS hoa_name
FROM "Voting" v
JOIN "HomeownersAssociation" h ON h."id" = v."hoaId"
WHERE v."id" = @id::text
  AND v."status"::text = ANY(@statuses::text[])
  AND EXISTS (
    SELECT 1 FROM "Apartment" a
    WHERE a."homeownersAssociationId" = v."hoaId" AND a."userId" = @user_id::text AND a."isActive"
  );

-- name: ListVotingQuestions :many
SELECT "id", "position", "text" FROM "VotingQuestion"
WHERE "votingId" = @voting_id::text
ORDER BY "position" ASC;

-- name: CountOwnedApartments :one
SELECT count(*) FROM "Apartment"
WHERE "userId" = @user_id::text AND "homeownersAssociationId" = @hoa_id::text AND "isActive";

-- name: ListVotableApartments :many
SELECT a."id", a."address", a."building", a."number", a."shareRatio"
FROM "Apartment" a
WHERE a."userId" = @user_id::text AND a."homeownersAssociationId" = @hoa_id::text AND a."isActive"
  AND NOT EXISTS (
    SELECT 1 FROM "VotingBallot" b WHERE b."apartmentId" = a."id" AND b."votingId" = @voting_id::text
  )
ORDER BY a."address" ASC, a."building" ASC, a."number" ASC, a."id" ASC;

-- name: ListOwnedApartmentsByIDs :many
SELECT a."id", a."address", a."building", a."number", a."shareRatio"
FROM "Apartment" a
WHERE a."userId" = @user_id::text AND a."homeownersAssociationId" = @hoa_id::text AND a."isActive"
  AND a."id" = ANY(@apartment_ids::text[])
ORDER BY a."address" ASC, a."building" ASC, a."number" ASC, a."id" ASC;

-- name: ListOwnBallotVotes :many
SELECT b."id" AS ballot_id, b."userId" AS ballot_user_id,
    a."address", a."building", a."number", a."shareRatio",
    vote."questionId", vote."choice"::text AS choice
FROM "VotingBallot" b
JOIN "Apartment" a ON a."id" = b."apartmentId"
JOIN "VotingVote" vote ON vote."ballotId" = b."id"
WHERE b."votingId" = @voting_id::text
  AND (b."userId" = @user_id::text
    OR (b."userId" IS NULL AND a."userId" = @user_id::text AND a."isActive"))
ORDER BY b."createdAt" ASC, b."id" ASC, vote."questionId" ASC;

-- name: FindVotingByID :one
SELECT v."id", v."title", v."description", v."status"::text AS status, v."endsAt", v."allowAbstain",
    v."hoaId", v."updatedAt", h."name" AS hoa_name,
    (SELECT count(*) FROM "VotingBallot" b WHERE b."votingId" = v."id") AS ballot_count
FROM "Voting" v
JOIN "HomeownersAssociation" h ON h."id" = v."hoaId"
WHERE v."id" = @id::text;

-- name: ListAdminVotings :many
SELECT
    v."id", v."title", v."status"::text AS status, v."endsAt", v."createdAt",
    v."hoaId", h."name" AS hoa_name,
    (SELECT count(*) FROM "VotingQuestion" q WHERE q."votingId" = v."id") AS question_count,
    (SELECT count(*) FROM "VotingBallot" b WHERE b."votingId" = v."id") AS ballot_count
FROM "Voting" v
JOIN "HomeownersAssociation" h ON h."id" = v."hoaId"
WHERE (sqlc.narg('hoa_id')::text IS NULL OR v."hoaId" = sqlc.narg('hoa_id')::text)
  AND (sqlc.narg('status')::text IS NULL OR v."status"::text = sqlc.narg('status')::text)
ORDER BY
    CASE WHEN @sort_key::text = 'title' AND @sort_dir::text = 'asc' THEN v."title" END ASC,
    CASE WHEN @sort_key::text = 'title' AND @sort_dir::text = 'desc' THEN v."title" END DESC,
    CASE WHEN @sort_key::text = 'hoa' AND @sort_dir::text = 'asc' THEN h."name" END ASC,
    CASE WHEN @sort_key::text = 'hoa' AND @sort_dir::text = 'desc' THEN h."name" END DESC,
    CASE WHEN @sort_key::text = 'status' AND @sort_dir::text = 'asc' THEN v."status"::text END ASC,
    CASE WHEN @sort_key::text = 'status' AND @sort_dir::text = 'desc' THEN v."status"::text END DESC,
    CASE WHEN @sort_key::text = 'questions' AND @sort_dir::text = 'asc' THEN (SELECT count(*) FROM "VotingQuestion" q WHERE q."votingId" = v."id") END ASC,
    CASE WHEN @sort_key::text = 'questions' AND @sort_dir::text = 'desc' THEN (SELECT count(*) FROM "VotingQuestion" q WHERE q."votingId" = v."id") END DESC,
    CASE WHEN @sort_key::text = 'ballots' AND @sort_dir::text = 'asc' THEN (SELECT count(*) FROM "VotingBallot" b WHERE b."votingId" = v."id") END ASC,
    CASE WHEN @sort_key::text = 'ballots' AND @sort_dir::text = 'desc' THEN (SELECT count(*) FROM "VotingBallot" b WHERE b."votingId" = v."id") END DESC,
    CASE WHEN @sort_key::text = 'endsAt' AND @sort_dir::text = 'asc' THEN v."endsAt" END ASC NULLS LAST,
    CASE WHEN @sort_key::text = 'endsAt' AND @sort_dir::text = 'desc' THEN v."endsAt" END DESC NULLS LAST,
    CASE WHEN @sort_key::text = 'createdAt' AND @sort_dir::text = 'asc' THEN v."createdAt" END ASC,
    CASE WHEN @sort_key::text = 'createdAt' AND @sort_dir::text = 'desc' THEN v."createdAt" END DESC,
    v."createdAt" DESC, v."id" ASC
LIMIT @row_limit::int;

-- name: CountVotingsByStatus :many
SELECT "status"::text AS status, count(*) AS count FROM "Voting" GROUP BY "status";

-- name: HoaExists :one
SELECT count(*) FROM "HomeownersAssociation" WHERE "id" = @id::text;

-- name: CreateVoting :one
INSERT INTO "Voting" ("id", "hoaId", "title", "description", "endsAt", "allowAbstain", "updatedAt")
VALUES (@id::text, @hoa_id::text, @title::text, sqlc.narg('description'), sqlc.narg('ends_at'), @allow_abstain::boolean, @now::timestamp)
RETURNING "id";

-- name: InsertVotingQuestion :exec
INSERT INTO "VotingQuestion" ("id", "votingId", "position", "text")
VALUES (@id::text, @voting_id::text, @position::int, @text::text);

-- name: TouchDraftVoting :execrows
UPDATE "Voting" SET "updatedAt" = @now::timestamp
WHERE "id" = @id::text AND "status" = 'DRAFT';

-- name: UpdateDraftVoting :execrows
UPDATE "Voting"
SET "hoaId" = @hoa_id::text, "title" = @title::text,
    "description" = sqlc.narg('description'), "endsAt" = sqlc.narg('ends_at'),
    "allowAbstain" = @allow_abstain::boolean, "updatedAt" = @now::timestamp
WHERE "id" = @id::text AND "status" = 'DRAFT';

-- name: DeleteVotingQuestions :exec
DELETE FROM "VotingQuestion" WHERE "votingId" = @voting_id::text;

-- name: ChangeVotingStatus :execrows
UPDATE "Voting" SET "status" = @to_status::"VotingStatus", "updatedAt" = @now::timestamp
WHERE "id" = @id::text AND "status" = @from_status::"VotingStatus";

-- name: DeleteDraftVoting :execrows
DELETE FROM "Voting" WHERE "id" = @id::text AND "status" = 'DRAFT';

-- name: ListVotingBallotVotes :many
SELECT b."id" AS ballot_id, b."createdAt", b."userId" AS ballot_user_id,
    u."name" AS user_name, u."email" AS user_email,
    a."owner", a."address", a."building", a."number", a."shareRatio",
    vote."questionId", vote."choice"::text AS choice
FROM "VotingBallot" b
JOIN "Apartment" a ON a."id" = b."apartmentId"
LEFT JOIN "User" u ON u."id" = b."userId"
JOIN "VotingVote" vote ON vote."ballotId" = b."id"
WHERE b."votingId" = @voting_id::text
ORDER BY b."createdAt" ASC, b."id" ASC, vote."questionId" ASC;

-- name: CountVoteChoices :many
SELECT vote."questionId", vote."choice"::text AS choice, count(*) AS count
FROM "VotingVote" vote
JOIN "VotingBallot" b ON b."id" = vote."ballotId"
WHERE b."votingId" = @voting_id::text
GROUP BY vote."questionId", vote."choice";

-- name: SumSharesByQuestionChoice :many
SELECT vote."questionId", vote."choice"::text AS choice,
    (COALESCE(sum(a."shareRatio"), 0))::double precision AS share
FROM "VotingVote" vote
JOIN "VotingBallot" b ON b."id" = vote."ballotId"
JOIN "Apartment" a ON a."id" = b."apartmentId"
WHERE b."votingId" = @voting_id::text
GROUP BY vote."questionId", vote."choice";

-- name: SumParticipatingShare :one
SELECT (COALESCE(sum(a."shareRatio"), 0))::double precision AS share
FROM "VotingBallot" b
JOIN "Apartment" a ON a."id" = b."apartmentId"
WHERE b."votingId" = @voting_id::text;

-- name: SumHoaShares :one
SELECT (COALESCE(sum("shareRatio"), 0))::double precision AS total,
    count(*) FILTER (WHERE "shareRatio" IS NULL) AS without_share
FROM "Apartment"
WHERE "homeownersAssociationId" = @hoa_id::text AND "isActive";

-- name: CountHoaApartments :one
SELECT count(*) FROM "Apartment"
WHERE "homeownersAssociationId" = @hoa_id::text AND "isActive";

-- name: ListEligibleVoterApartments :many
SELECT u."id" AS user_id, u."name" AS user_name, u."email" AS user_email,
    a."id" AS apartment_id, a."owner", a."address", a."building", a."number",
    EXISTS (SELECT 1 FROM "VotingBallot" b WHERE b."apartmentId" = a."id" AND b."votingId" = @voting_id::text) AS has_ballot
FROM "User" u
JOIN "Apartment" a ON a."userId" = u."id"
WHERE u."status" = 'APPROVED' AND a."homeownersAssociationId" = @hoa_id::text AND a."isActive"
ORDER BY u."name" ASC NULLS LAST, u."email" ASC, a."address" ASC, a."building" ASC, a."number" ASC, u."id" ASC, a."id" ASC;

-- name: ListEligibleRecipients :many
SELECT u."id", u."name", u."email" FROM "User" u
WHERE u."id" = ANY(@user_ids::text[]) AND u."status" = 'APPROVED'
  AND EXISTS (
    SELECT 1 FROM "Apartment" a
    WHERE a."userId" = u."id" AND a."homeownersAssociationId" = @hoa_id::text AND a."isActive"
  );

-- name: ListMeetingApartments :many
SELECT a."id", a."owner", a."address", a."building", a."number"
FROM "Apartment" a
WHERE a."isActive" AND a."homeownersAssociationId" = @hoa_id::text
  AND NOT EXISTS (
    SELECT 1 FROM "VotingBallot" b WHERE b."apartmentId" = a."id" AND b."votingId" = @voting_id::text
  )
  AND NOT EXISTS (
    SELECT 1 FROM unnest(@words::text[]) AS w
    WHERE NOT (
      COALESCE(a."owner", '') ILIKE '%' || w || '%'
      OR COALESCE(a."address", '') ILIKE '%' || w || '%'
      OR COALESCE(a."building", '') ILIKE '%' || w || '%'
      OR a."number" ILIKE '%' || w || '%'
    )
  )
ORDER BY a."address" ASC, a."building" ASC, a."number" ASC, a."id" ASC
LIMIT @row_limit::int;

-- name: TouchVotingAt :execrows
UPDATE "Voting" SET "updatedAt" = @now::timestamp
WHERE "id" = @id::text AND "status" = 'DRAFT' AND "updatedAt" = @read_at::timestamp;

-- name: FindActiveHoaApartment :one
SELECT "id" FROM "Apartment"
WHERE "id" = @id::text AND "homeownersAssociationId" = @hoa_id::text AND "isActive";

-- name: InsertBallot :one
INSERT INTO "VotingBallot" ("id", "votingId", "apartmentId", "userId")
VALUES (@id::text, @voting_id::text, @apartment_id::text, sqlc.narg('user_id'))
RETURNING "id";

-- name: InsertBallotVote :exec
INSERT INTO "VotingVote" ("id", "ballotId", "questionId", "choice")
VALUES (@id::text, @ballot_id::text, @question_id::text, @choice::"VoteChoice");

-- name: DeleteMeetingBallotByID :execrows
DELETE FROM "VotingBallot" b
WHERE b."id" = @ballot_id::text AND b."votingId" = @voting_id::text AND b."userId" IS NULL
  AND EXISTS (SELECT 1 FROM "Voting" v WHERE v."id" = b."votingId" AND v."status" = 'DRAFT');

-- name: DeleteMeetingBallotByApartment :execrows
DELETE FROM "VotingBallot" b
WHERE b."apartmentId" = @apartment_id::text AND b."votingId" = @voting_id::text AND b."userId" IS NULL
  AND EXISTS (SELECT 1 FROM "Voting" v WHERE v."id" = b."votingId" AND v."status" = 'DRAFT');

-- name: FindRecentConfirmation :one
SELECT "createdAt" FROM "VotingConfirmation"
WHERE "userId" = @user_id::text AND "createdAt" > @since::timestamp
ORDER BY "createdAt" DESC
LIMIT 1;

-- name: DeleteConfirmationsForVotingUser :exec
DELETE FROM "VotingConfirmation" WHERE "votingId" = @voting_id::text AND "userId" = @user_id::text;

-- name: InsertConfirmation :one
INSERT INTO "VotingConfirmation" ("id", "votingId", "userId", "tokenHash", "answers", "expiresAt")
VALUES (@id::text, @voting_id::text, @user_id::text, @token_hash::text, @answers::jsonb, @expires_at::timestamp)
RETURNING "id";

-- name: FindConfirmationByTokenHash :one
SELECT "id", "votingId", "userId", "answers", "expiresAt" FROM "VotingConfirmation"
WHERE "tokenHash" = @token_hash::text;

-- name: DeleteConfirmationByID :execrows
DELETE FROM "VotingConfirmation" WHERE "id" = @id::text;

-- name: FindVotingOpenState :one
SELECT "status"::text AS status, "endsAt", "hoaId" FROM "Voting" WHERE "id" = @id::text;

-- name: ListCastableApartments :many
SELECT a."id" FROM "Apartment" a
WHERE a."id" = ANY(@apartment_ids::text[]) AND a."userId" = @user_id::text
  AND a."homeownersAssociationId" = @hoa_id::text AND a."isActive"
  AND NOT EXISTS (
    SELECT 1 FROM "VotingBallot" b WHERE b."apartmentId" = a."id" AND b."votingId" = @voting_id::text
  );
