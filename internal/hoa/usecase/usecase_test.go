package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

type fakeHoas struct {
	notices []hoa.HomeownersAssociation
	renamed *hoa.HomeownersAssociation
}

func (f fakeHoas) List(context.Context, string) ([]hoa.ListItemSource, error) { return nil, nil }
func (f fakeHoas) Notices(context.Context) ([]hoa.HomeownersAssociation, error) {
	return f.notices, nil
}
func (f fakeHoas) Rename(_ context.Context, _ string, _ string) (*hoa.HomeownersAssociation, error) {
	if f.renamed == nil {
		return nil, nil
	}
	return f.renamed, nil
}

func TestRename(t *testing.T) {
	t.Parallel()
	s := &Service{Hoas: fakeHoas{renamed: &hoa.HomeownersAssociation{ID: "h1", Name: "New"}}}
	result := s.Rename(context.Background(), "h1", "New")
	assert.True(t, result.OK, "rename = %+v", result)
	assert.Equal(t, "h1", result.Data.ID, "rename = %+v", result)
	assert.Equal(t, "New", result.Data.Name, "rename = %+v", result)
	for _, tc := range []struct{ id, name string }{{"", "New"}, {"h1", ""}, {"", ""}} {
		result := s.Rename(context.Background(), tc.id, tc.name)
		assert.False(t, result.OK, "rename %+v = %+v, want invalid", tc, result)
		assert.Equal(t, sharedusecase.CodeInvalid, result.Code, "rename %+v = %+v, want invalid", tc, result)
		assert.Equal(t, missingFieldsMessage, result.Message, "rename %+v = %+v, want invalid", tc, result)
	}
	missing := &Service{Hoas: fakeHoas{}}
	result = missing.Rename(context.Background(), "gone", "New")
	assert.False(t, result.OK, "missing rename = %+v, want failed", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "missing rename = %+v, want failed", result)
	assert.Equal(t, renameFailedMessage, result.Message, "missing rename = %+v, want failed", result)
}

func TestNotices(t *testing.T) {
	t.Parallel()
	header := "Head"
	s := &Service{Hoas: fakeHoas{notices: []hoa.HomeownersAssociation{
		{ID: "h1", ExternalID: "e1", Name: "One", Header: &header},
	}}}
	result := s.Notices(context.Background())
	assert.True(t, result.OK, "notices = %+v", result)
	assert.Equal(t, 1, len(result.Data), "notices = %+v", result)
	assert.NotNil(t, result.Data[0].Header, "notices = %+v", result)
	assert.Equal(t, "Head", *result.Data[0].Header, "notices = %+v", result)
	assert.Nil(t, result.Data[0].Footer, "notices = %+v", result)
}

type listHoas struct {
	items []hoa.ListItemSource
	err   error
}

func (f listHoas) List(context.Context, string) ([]hoa.ListItemSource, error) { return f.items, f.err }
func (f listHoas) Notices(context.Context) ([]hoa.HomeownersAssociation, error) {
	return nil, nil
}
func (f listHoas) Rename(context.Context, string, string) (*hoa.HomeownersAssociation, error) {
	return nil, nil
}

func TestList(t *testing.T) {
	t.Parallel()
	when := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	s := &Service{Hoas: listHoas{items: []hoa.ListItemSource{
		{ID: "h1", ExternalID: "EXT", Name: "Wspólnota", ApartmentCount: 3, CreatedAt: when, UpdatedAt: when},
	}}}
	list, err := s.List(context.Background(), "wsp")
	require.NoError(t, err, "list = %+v %v", list, err)
	require.Equal(t, 1, len(list), "list = %+v %v", list, err)
	require.Equal(t, "h1", list[0].ID, "list = %+v %v", list, err)
	require.Equal(t, 3, list[0].ApartmentCount, "list = %+v %v", list, err)
	require.Equal(t, "Wspólnota", list[0].Name, "list = %+v %v", list, err)

	broken := &Service{Hoas: listHoas{err: errors.New("store down")}}
	list, err = broken.List(context.Background(), "")
	assert.NotNil(t, err, "broken list = %+v %v", list, err)
	assert.Nil(t, list, "broken list = %+v %v", list, err)

	empty := &Service{Hoas: listHoas{}}
	list, err = empty.List(context.Background(), "")
	assert.NoError(t, err, "empty list = %+v %v", list, err)
	assert.Equal(t, 0, len(list), "empty list = %+v %v", list, err)
}
