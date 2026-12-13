package usecase

import (
	"context"
	cryptorand "crypto/rand"
	"sync"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

const (
	tempPasswordLength = 12
	// Activation emails sent at once, so a large batch does not wait for N
	// SMTP round trips.
	emailConcurrency  = 5
	tempPasswordChars = "ABCDEFGHJKMNPQRSTUVWXYZabcdefghjkmnpqrstuvwxyz23456789"
)

// BulkCreateSummary counts the accounts of one invitation batch.
type BulkCreateSummary struct {
	_           struct{} `description:"Counts of a bulk-create run: created, skipped, errored and e-mail-failed entries."`
	Created     int      `json:"created" description:"Number of records created by the import or action; a count, never negative." example:"3" required:"true"`
	Skipped     int      `json:"skipped" example:"3" required:"true" description:"How many requested accounts were skipped because the e-mail was already taken or invalid; a count, never negative."`
	Errors      int      `json:"errors" description:"Errors found while processing, in the order they occurred; empty when there were none." example:"3" required:"true"`
	EmailFailed int      `json:"emailFailed" description:"Number of invitation e-mails that could not be sent; a count, never negative." example:"3" required:"true"`
}

// BulkAssignSummary counts the apartments of one assignment batch.
type BulkAssignSummary struct {
	_        struct{} `description:"Counts of a bulk-assign run: assigned, skipped and error entries."`
	Assigned int      `json:"assigned" description:"Number of apartments assigned to an account by this action; a count, never negative." example:"3" required:"true"`
	Skipped  int      `json:"skipped" example:"3" required:"true" description:"How many requested assignments were skipped because they were not allowed; a count, never negative."`
	Errors   int      `json:"errors" description:"Errors found while processing, in the order they occurred; empty when there were none." example:"3" required:"true"`
}

type emailGroup struct {
	email        string
	owner        *string
	apartmentIDs []string
}

// groupByEmail groups unassigned apartments by their normalised email, in
// first-seen order.
func groupByEmail(list []apartments.UnassignedApartment) []emailGroup {
	groups := []emailGroup{}
	index := map[string]int{}
	for _, apartment := range list {
		email := auth.NormalizeEmail(*apartment.Email)
		if position, ok := index[email]; ok {
			groups[position].apartmentIDs = append(groups[position].apartmentIDs, apartment.ID)
			continue
		}
		index[email] = len(groups)
		groups = append(groups, emailGroup{email: email, owner: apartment.Owner, apartmentIDs: []string{apartment.ID}})
	}
	return groups
}

func generateTempPassword() (string, error) {
	bytes := make([]byte, tempPasswordLength)
	if _, err := cryptorand.Read(bytes); err != nil {
		return "", err
	}
	chars := make([]byte, len(bytes))
	for i, b := range bytes {
		chars[i] = tempPasswordChars[int(b)%len(tempPasswordChars)]
	}
	return string(chars), nil
}

type pendingActivation struct {
	group        emailGroup
	tempPassword string
}

// BulkCreate creates one approved account per unique email of the still
// unassigned apartments among the ids, assigns every listed apartment of the
// group to it and emails each new user a temporary password.
func (s *Service) BulkCreate(ctx context.Context, apartmentIDs []string) sharedusecase.Result[BulkCreateSummary] {
	logger := s.logger(moduleBulkUsers)
	apartmentsList, err := s.Apartments.ListUnassignedByIDs(ctx, apartmentIDs)
	if err != nil {
		logging.FromContext(ctx, logger).Error("Bulk create failed", zap.Error(err))
		return sharedusecase.Failed[BulkCreateSummary](BulkCreateFailedMessage)
	}
	var created, skipped, errorsCount int
	pending := []pendingActivation{}
	for _, group := range groupByEmail(apartmentsList) {
		existing, err := s.Users.FindByEmail(ctx, group.email)
		if err != nil {
			errorsCount++
			logging.FromContext(ctx, logger).Error("Failed to create user account", zap.Error(err), zap.Any("apartmentIds", group.apartmentIDs))
			continue
		}
		if existing != nil {
			skipped++
			logging.FromContext(ctx, logger).Info("Skipping existing user", zap.Any("apartmentIds", group.apartmentIDs))
			continue
		}
		tempPassword, err := generateTempPassword()
		if err != nil {
			errorsCount++
			logging.FromContext(ctx, logger).Error("Failed to create user account", zap.Error(err), zap.Any("apartmentIds", group.apartmentIDs))
			continue
		}
		hash, err := auth.HashPassword(tempPassword)
		if err == nil {
			_, err = s.Users.CreateWithApartments(ctx, userstore.NewAccount{
				Email: group.email, PasswordHash: &hash, Name: group.owner,
				Role: users.RoleTenant, Status: users.StatusApproved,
				EmailVerified: true, MustChangePassword: true,
				AuthMethod: users.AuthCredentials, Now: s.now(),
			}, group.apartmentIDs)
		}
		if err != nil {
			errorsCount++
			logging.FromContext(ctx, logger).Error("Failed to create user account", zap.Error(err), zap.Any("apartmentIds", group.apartmentIDs))
			continue
		}
		pending = append(pending, pendingActivation{group: group, tempPassword: tempPassword})
		created++
		logging.FromContext(ctx, logger).Info("Created user account", zap.Any("apartmentIds", group.apartmentIDs))
	}

	emailFailed := s.sendActivationEmails(ctx, pending)
	if s.Metrics != nil {
		s.Metrics.RecordInvites(ctx, telemetry.InviteCounts{
			Success: created - emailFailed, EmailFailed: emailFailed, Skipped: skipped, Failure: errorsCount,
		})
	}
	return sharedusecase.Ok(BulkCreateSummary{
		Created: created, Skipped: skipped, Errors: errorsCount, EmailFailed: emailFailed,
	})
}

// sendActivationEmails sends the invitations in chunks and returns how many
// were not delivered. The account exists either way; a failed email is
// reported, never thrown.
func (s *Service) sendActivationEmails(ctx context.Context, pending []pendingActivation) int {
	logger := s.logger(moduleBulkUsers)
	failed := 0
	for start := 0; start < len(pending); start += emailConcurrency {
		end := min(start+emailConcurrency, len(pending))
		var wg sync.WaitGroup
		var mu sync.Mutex
		for _, item := range pending[start:end] {
			wg.Add(1)
			go func(item pendingActivation) {
				defer wg.Done()
				result := s.Mail.SendAccountActivation(ctx, item.group.email, item.tempPassword, nameOrEmpty(item.group.owner))
				if result.OK {
					return
				}
				logging.FromContext(ctx, logger).Error("Failed to send activation email", zap.Any("apartmentIds", item.group.apartmentIDs), zap.String("reason", string(result.Reason)))
				mu.Lock()
				failed++
				mu.Unlock()
			}(item)
		}
		wg.Wait()
	}
	return failed
}

// BulkAssign assigns the still unassigned apartments among the ids to the
// existing accounts that own their email.
func (s *Service) BulkAssign(ctx context.Context, apartmentIDs []string) sharedusecase.Result[BulkAssignSummary] {
	logger := s.logger(moduleBulkUsers)
	apartmentsList, err := s.Apartments.ListUnassignedByIDs(ctx, apartmentIDs)
	if err != nil {
		logging.FromContext(ctx, logger).Error("Bulk assign failed", zap.Error(err))
		return sharedusecase.Failed[BulkAssignSummary](BulkAssignFailedMessage)
	}
	var assigned, skipped, errorsCount int
	for _, group := range groupByEmail(apartmentsList) {
		existing, err := s.Users.FindByEmail(ctx, group.email)
		if err != nil {
			errorsCount += len(group.apartmentIDs)
			logging.FromContext(ctx, logger).Error("Failed to assign existing user", zap.Error(err), zap.Any("apartmentIds", group.apartmentIDs))
			continue
		}
		if existing == nil {
			skipped += len(group.apartmentIDs)
			logging.FromContext(ctx, logger).Info("No existing user found, skipping", zap.Any("apartmentIds", group.apartmentIDs))
			continue
		}
		count, err := s.Apartments.AssignUnassigned(ctx, existing.ID, group.apartmentIDs, s.now())
		if err != nil {
			errorsCount += len(group.apartmentIDs)
			logging.FromContext(ctx, logger).Error("Failed to assign existing user", zap.Error(err), zap.Any("apartmentIds", group.apartmentIDs))
			continue
		}
		assigned += int(count)
		skipped += len(group.apartmentIDs) - int(count)
		logging.FromContext(ctx, logger).Info("Assigned existing user to apartments", zap.Any("apartmentIds", group.apartmentIDs))
	}

	if s.Metrics != nil {
		s.Metrics.RecordAssignments(ctx, telemetry.AssignmentCounts{
			Success: assigned, Skipped: skipped, Failure: errorsCount,
		})
	}
	return sharedusecase.Ok(BulkAssignSummary{Assigned: assigned, Skipped: skipped, Errors: errorsCount})
}
