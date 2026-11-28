-- Insert a submitted ballot waiting for its emailed link, with fixed dates
-- Parameters: $1 = id, $2 = voting id, $3 = user id, $4 = token hash, $5 = answers (JSON), $6 = expires at, $7 = created at
INSERT INTO
  "VotingConfirmation" (
    id,
    "votingId",
    "userId",
    "tokenHash",
    answers,
    "expiresAt",
    "createdAt"
  )
VALUES
  ($1, $2, $3, $4, $5::jsonb, $6, $7)
