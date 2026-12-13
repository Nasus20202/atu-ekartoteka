package cron

import "go.uber.org/zap"

// Names and schedule of the cleanup jobs.
const (
	JobCleanupVerifications     = "cleanup-verifications"
	JobCleanupPasswordResets    = "cleanup-password-resets"
	JobCleanupVoteConfirmations = "cleanup-vote-confirmations"

	EveryHour = "0 * * * *"
)

// Jobs are the scheduled jobs of the application. Their owners (the auth and
// voting domains) provide the functions; a nil one is not scheduled.
type Jobs struct {
	// CleanupExpiredVerifications removes expired email verification codes.
	CleanupExpiredVerifications Task
	// CleanupExpiredPasswordResets removes expired password reset tokens.
	CleanupExpiredPasswordResets Task
	// CleanupExpiredVoteConfirmations removes pending vote ballots whose
	// emailed code expired.
	CleanupExpiredVoteConfirmations Task
}

// InitializeJobs schedules every job, each running every hour. It is called
// once when the server starts. The logger is the module cron:init.
func InitializeJobs(scheduler *Scheduler, jobs Jobs, logger *zap.Logger) error {
	hourly := []struct {
		name string
		task Task
	}{
		{JobCleanupVerifications, jobs.CleanupExpiredVerifications},
		{JobCleanupPasswordResets, jobs.CleanupExpiredPasswordResets},
		{JobCleanupVoteConfirmations, jobs.CleanupExpiredVoteConfirmations},
	}
	for _, job := range hourly {
		if job.task == nil {
			continue
		}
		if err := scheduler.ScheduleTask(job.name, EveryHour, job.task); err != nil {
			return err
		}
	}
	logger.Info("Cron jobs initialized")
	return nil
}

// StopJobs stops every job; call it when the application shuts down.
func StopJobs(scheduler *Scheduler, logger *zap.Logger) {
	scheduler.StopAll()
	logger.Info("Cron jobs stopped")
}
