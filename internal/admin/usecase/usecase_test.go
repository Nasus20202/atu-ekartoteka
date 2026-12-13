package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"

	"github.com/stretchr/testify/require"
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
	t.Parallel()
	summary := admin.DatabaseStatsDto{
		Hoa: admin.DataTypeStatsDto{Count: 2},
	}
	source := admin.AssociationStatsSource{
		Associations: []admin.AssociationRecord{{ID: "h1", Name: "One"}},
	}
	store := &fakeStats{summary: summary, source: source}
	s := &Service{Store: store}

	result := s.Stats(context.Background(), false)
	require.True(t, result.OK, "summary only = %+v", result)
	require.Equal(t, 2, result.Data.Hoa.Count, "summary only = %+v", result)
	require.Nil(t, result.Data.Associations, "summary only = %+v", result)
	assert.False(t, store.read, "associations must not be read without the parameter")

	result = s.Stats(context.Background(), true)
	assert.True(t, result.OK, "with associations = %+v", result.Data)
	assert.NotNil(t, result.Data.Associations, "with associations = %+v", result.Data)
	assert.Equal(t, 1, len(*result.Data.Associations), "with associations = %+v", result.Data)
	assert.Equal(t, "h1", (*result.Data.Associations)[0].ID, "with associations = %+v", result.Data)
	assert.True(t, store.read, "associations were not read")
}

type errStats struct{ err error }

func (f errStats) DashboardStats(context.Context) (admin.DatabaseStatsDto, error) {
	return admin.DatabaseStatsDto{}, f.err
}
func (f errStats) AssociationStatsSource(context.Context) (admin.AssociationStatsSource, error) {
	return admin.AssociationStatsSource{}, f.err
}

func TestStatsFailurePaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	boom := errors.New("store down")

	s := &Service{Store: errStats{err: boom}}
	result := s.Stats(ctx, false)
	assert.False(t, result.OK, "summary failure = %+v", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "summary failure = %+v", result)
	assert.Equal(t, failedMessage, result.Message, "summary failure = %+v", result)
	result = s.Stats(ctx, true)
	assert.False(t, result.OK, "summary failure with associations = %+v", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "summary failure with associations = %+v", result)

	brokenSource := &Service{Store: sourceErrStats{err: boom}}
	result = brokenSource.Stats(ctx, true)
	assert.False(t, result.OK, "association failure = %+v", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "association failure = %+v", result)
	result = brokenSource.Stats(ctx, false)
	assert.True(t, result.OK, "summary-only must not read associations: %+v", result)
}

type sourceErrStats struct{ err error }

func (f sourceErrStats) DashboardStats(context.Context) (admin.DatabaseStatsDto, error) {
	return admin.DatabaseStatsDto{}, nil
}
func (f sourceErrStats) AssociationStatsSource(context.Context) (admin.AssociationStatsSource, error) {
	return admin.AssociationStatsSource{}, f.err
}
