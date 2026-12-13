# cron-jobs Specification

## Purpose

Defines the scheduled background jobs the server runs in its own process (gocron v2) and guarantees that each scheduled run executes at most once, however many replicas of the application are running. Runs are claimed in the `CronRun` table through the primary database.

## Requirements

### Requirement: Scheduled Cleanup Jobs

The system SHALL register three cleanup jobs when the server starts, each running every hour on the hour: one deleting expired email verification codes that were not verified, one deleting expired or used password reset tokens, and one deleting expired vote confirmations.

#### Scenario: Jobs registered at startup

- **WHEN** the server starts
- **THEN** all three cleanup jobs are scheduled with the schedule `0 * * * *`

#### Scenario: Expired verification codes removed

- **GIVEN** an unverified email verification code past its expiry
- **WHEN** the verification cleanup runs
- **THEN** the code is deleted and verified or unexpired codes are kept

#### Scenario: Expired or used reset tokens removed

- **GIVEN** a password reset token that is expired or already used
- **WHEN** the password reset cleanup runs
- **THEN** the token is deleted and valid unused tokens are kept

#### Scenario: Expired vote confirmations removed

- **GIVEN** a pending vote confirmation past its expiry
- **WHEN** the vote confirmation cleanup runs
- **THEN** it is deleted and unexpired confirmations are kept

### Requirement: Cron Schedule Syntax

The system SHALL evaluate schedules in UTC and SHALL accept a five-field cron expression (minute, hour, day of month, month, day of week). It SHALL also accept a six-field expression with a leading seconds field.

#### Scenario: Five-field schedule

- **GIVEN** the schedule `0 2 * * *`
- **WHEN** the scheduler registers the task
- **THEN** the task runs every day at 02:00 UTC

#### Scenario: Six-field schedule with seconds

- **GIVEN** the schedule `30 0 2 * * *`
- **WHEN** the scheduler registers the task
- **THEN** the task runs every day at 02:00:30 UTC

### Requirement: Sunday Is Day Of Week Zero

The system SHALL read the day-of-week field as 0 to 6, with Sunday as 0, and SHALL reject a schedule that uses 7 for Sunday.

#### Scenario: Sunday is 0

- **GIVEN** the schedule `0 3 * * 0`
- **WHEN** the scheduler registers the task
- **THEN** the task runs on Sundays at 03:00 UTC

#### Scenario: Day of week 7 is rejected

- **GIVEN** a schedule whose day-of-week field is `7`
- **WHEN** the scheduler registers the task
- **THEN** the registration fails with an invalid cron schedule error and no task is scheduled

### Requirement: Each Scheduled Run Executes Once

The system SHALL execute each scheduled run of a job on at most one replica. A replica SHALL claim a run by inserting a claim row keyed by the job name and the scheduled time, and SHALL execute the job only if its own insert created the row.

#### Scenario: Several replicas, one execution

- **GIVEN** any number of replicas reach the same scheduled time of the same job
- **WHEN** they all try to claim the run at once
- **THEN** exactly one claims it and runs the job, and every other replica skips it

#### Scenario: Never run twice

- **GIVEN** a run that has been claimed
- **WHEN** another replica reaches that run later, even after the job has finished or the first replica has stopped
- **THEN** the claim is refused and the job is not run again

#### Scenario: Different jobs claim independently

- **GIVEN** two jobs scheduled for the same time
- **WHEN** replicas claim them
- **THEN** each job is claimed and run once

#### Scenario: Next scheduled time is a new run

- **GIVEN** a job that already ran for 10:00
- **WHEN** replicas reach 11:00
- **THEN** one replica claims and runs the 11:00 run

### Requirement: Claim Failure Skips the Run

The system SHALL NOT execute a job when claiming its run fails, and SHALL log the failure.

#### Scenario: Database unavailable while claiming

- **GIVEN** the claim insert fails with an error
- **WHEN** the scheduled time arrives
- **THEN** the job is not executed, the error is logged, and later runs still happen on schedule

### Requirement: Job Failure Does Not Retry

The system SHALL log a claimed job that returns an error or panics, SHALL NOT run it again for the same scheduled time, and SHALL run it again at its next scheduled time.

#### Scenario: Claimed job returns an error

- **GIVEN** a replica claimed a run and the job returns an error
- **WHEN** the error occurs
- **THEN** it is logged with the job name and duration, no replica retries that run, and the next scheduled time runs normally

### Requirement: Claim Records Are Pruned

The system SHALL delete run claims older than seven days after a replica has successfully claimed a run, so the table does not grow without bound. A claim younger than seven days SHALL be kept.

#### Scenario: Old records removed

- **GIVEN** run claims older than seven days
- **WHEN** a replica successfully claims a run
- **THEN** the older claims are deleted and recent ones are kept

### Requirement: Scheduler Shutdown

The system SHALL stop every job when the server shuts down and SHALL wait up to 10 seconds for runs in flight. A stopped scheduler SHALL NOT be started again; the scheduler is created once per process.

#### Scenario: Shutdown with a run in flight

- **GIVEN** a job run that is still executing
- **WHEN** the server shuts down
- **THEN** the scheduler waits up to 10 seconds for the run and then stops, and no new run starts

#### Scenario: Stopped scheduler is not restarted

- **GIVEN** a scheduler that has been stopped
- **WHEN** the process keeps running
- **THEN** no job is scheduled again, and jobs are scheduled again only by a new process
