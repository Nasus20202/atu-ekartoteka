-- Count the charges of the apartments of a HOA
-- Parameters: $1 = HOA external ID
SELECT
  COUNT(*)::INT AS count
FROM
  "Charge" c
  JOIN "Apartment" a ON a.id = c."apartmentId"
  JOIN "HomeownersAssociation" h ON h.id = a."homeownersAssociationId"
WHERE
  h."externalId" = $1
