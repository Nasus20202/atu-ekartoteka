package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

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
	s := &Service{Hoas: fakeHoas{renamed: &hoa.HomeownersAssociation{ID: "h1", Name: "New"}}}
	result := s.Rename(context.Background(), "h1", "New")
	if !result.OK || result.Data.ID != "h1" || result.Data.Name != "New" {
		t.Errorf("rename = %+v", result)
	}
	for _, tc := range []struct{ id, name string }{{"", "New"}, {"h1", ""}, {"", ""}} {
		result := s.Rename(context.Background(), tc.id, tc.name)
		if result.OK || result.Code != sharedusecase.CodeInvalid || result.Message != missingFieldsMessage {
			t.Errorf("rename %+v = %+v, want invalid", tc, result)
		}
	}
	missing := &Service{Hoas: fakeHoas{}}
	result = missing.Rename(context.Background(), "gone", "New")
	if result.OK || result.Code != sharedusecase.CodeFailed || result.Message != renameFailedMessage {
		t.Errorf("missing rename = %+v, want failed", result)
	}
}

func TestNotices(t *testing.T) {
	header := "Head"
	s := &Service{Hoas: fakeHoas{notices: []hoa.HomeownersAssociation{
		{ID: "h1", ExternalID: "e1", Name: "One", Header: &header},
	}}}
	result := s.Notices(context.Background())
	if !result.OK || len(result.Data) != 1 || result.Data[0].Header == nil ||
		*result.Data[0].Header != "Head" || result.Data[0].Footer != nil {
		t.Errorf("notices = %+v", result)
	}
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
	when := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	s := &Service{Hoas: listHoas{items: []hoa.ListItemSource{
		{ID: "h1", ExternalID: "EXT", Name: "Wspólnota", ApartmentCount: 3, CreatedAt: when, UpdatedAt: when},
	}}}
	list, err := s.List(context.Background(), "wsp")
	if err != nil || len(list) != 1 || list[0].ID != "h1" || list[0].ApartmentCount != 3 || list[0].Name != "Wspólnota" {
		t.Fatalf("list = %+v %v", list, err)
	}

	broken := &Service{Hoas: listHoas{err: errors.New("store down")}}
	if list, err := broken.List(context.Background(), ""); err == nil || list != nil {
		t.Errorf("broken list = %+v %v", list, err)
	}

	empty := &Service{Hoas: listHoas{}}
	if list, err := empty.List(context.Background(), ""); err != nil || len(list) != 0 {
		t.Errorf("empty list = %+v %v", list, err)
	}
}
