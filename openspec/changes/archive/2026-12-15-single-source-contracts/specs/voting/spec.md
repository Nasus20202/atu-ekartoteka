# Spec Delta

## ADDED Requirements

### Requirement: Results Carry The Verdict

The results of a voting SHALL carry, for every question, its verdict (`PASSED`, `REJECTED` or `OPEN`) and whether the udziały of the HOA add up to 1. The server SHALL decide both values from the same rules as the outcome of the question. The admin screen SHALL display the values it receives and SHALL NOT recompute the verdict or the warning from the counts.

#### Scenario: Verdict comes from the server

- **GIVEN** a closed voting with a question that has 51% of the udział voting `Za`
- **WHEN** an admin opens its results
- **THEN** the question carries the verdict `PASSED` and the screen shows it as `Przyjęta`

#### Scenario: Open question carries OPEN

- **GIVEN** an `ACTIVE` voting with a question that can still reach a majority
- **WHEN** an admin opens its results
- **THEN** the question carries the verdict `OPEN` and the screen shows it as `W toku`

#### Scenario: Shares that do not add up

- **GIVEN** the udziały of the HOA sum to 0.98
- **WHEN** an admin opens the results
- **THEN** the results carry that the udziały do not add up and the screen shows the warning
