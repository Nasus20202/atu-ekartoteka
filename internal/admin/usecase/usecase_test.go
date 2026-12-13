package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

type fakeStats struct {
	summary admin.DatabaseStatsDto
	source  admin.AssociationStatsSource
	read    bool
}

func (f *fakeStats) DashboardStats(context.Context) (admin.DatabaseStatsDto, error) {
	return f.summary, nil
}
func (f *fakeStats) AssociationStatsSource(context.Context) (admin.AssociationStatsSource, error) {
	f.read = true
	return f.source, nil
}

func TestStats(t *testing.T) {
	summary := admin.DatabaseStatsDto{
		Hoa: admin.DataTypeStatsDto{Count: 2},
	}
	source := admin.AssociationStatsSource{
		Associations: []admin.AssociationRecord{{ID: "h1", Name: "One"}},
	}
	store := &fakeStats{summary: summary, source: source}
	s := &Service{Store: store}

	result := s.Stats(context.Background(), false)
	if !result.OK || result.Data.Hoa.Count != 2 || result.Data.Associations != nil {
		t.Fatalf("summary only = %+v", result)
	}
	if store.read {
		t.Error("associations must not be read without the parameter")
	}

	result = s.Stats(context.Background(), true)
	if !result.OK || result.Data.Associations == nil || len(*result.Data.Associations) != 1 ||
		(*result.Data.Associations)[0].ID != "h1" {
		t.Errorf("with associations = %+v", result.Data)
	}
	if !store.read {
		t.Error("associations were not read")
	}
}

type errStats struct{ err error }

func (f errStats) DashboardStats(context.Context) (admin.DatabaseStatsDto, error) {
	return admin.DatabaseStatsDto{}, f.err
}
func (f errStats) AssociationStatsSource(context.Context) (admin.AssociationStatsSource, error) {
	return admin.AssociationStatsSource{}, f.err
}

func TestStatsFailurePaths(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("store down")

	s := &Service{Store: errStats{err: boom}}
	result := s.Stats(ctx, false)
	if result.OK || result.Code != sharedusecase.CodeFailed || result.Message != failedMessage {
		t.Errorf("summary failure = %+v", result)
	}
	result = s.Stats(ctx, true)
	if result.OK || result.Code != sharedusecase.CodeFailed {
		t.Errorf("summary failure with associations = %+v", result)
	}

	brokenSource := &Service{Store: sourceErrStats{err: boom}}
	if result := brokenSource.Stats(ctx, true); result.OK || result.Code != sharedusecase.CodeFailed {
		t.Errorf("association failure = %+v", result)
	}
	if result := brokenSource.Stats(ctx, false); !result.OK {
		t.Errorf("summary-only must not read associations: %+v", result)
	}
}

type sourceErrStats struct{ err error }

func (f sourceErrStats) DashboardStats(context.Context) (admin.DatabaseStatsDto, error) {
	return admin.DatabaseStatsDto{}, nil
}
func (f sourceErrStats) AssociationStatsSource(context.Context) (admin.AssociationStatsSource, error) {
	return admin.AssociationStatsSource{}, f.err
}
