package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
)

// PagesReader reads the text of every page of a PDF with its position.
type PagesReader interface {
	ReadPages(data []byte) ([]parse.Page, error)
}

// ImportStore is the store the settlement PDF import reads its checks from
// and writes its records to.
type ImportStore interface {
	CandidatesByExternalID(ctx context.Context, externalID string) ([]settlements.ApartmentCandidate, error)
	CandidatesByAddress(ctx context.Context, address settlements.ApartmentAddress) ([]settlements.ApartmentCandidate, error)
	ApartmentCharges(ctx context.Context, apartmentID string, periods []string) ([]settlements.ChargeRow, error)
	CommunityCharges(ctx context.Context, hoaID string, year int) ([]settlements.CommunityCharges, error)
	OverlappingPeriods(ctx context.Context, typ settlements.DocumentType, apartment settlements.ApartmentCandidate, period settlements.StoredPeriod, replaced []settlements.ReplacedPeriods) ([]settlements.StoredPeriod, error)
	MeterHistory(ctx context.Context, readings []settlements.MeterRow, apartment settlements.ApartmentCandidate, period settlements.StoredPeriod, replaced []settlements.ReplacedPeriods) ([]settlements.StoredReading, error)
	StoredUtilityContent(ctx context.Context, apartmentID string, period settlements.StoredPeriod) (*settlements.UtilityContent, error)
	StoredAnnualContent(ctx context.Context, apartmentID string, period settlements.StoredPeriod) (*settlements.AnnualContent, error)
	CountReplaced(ctx context.Context, scopes []settlements.ReplacedPeriods) (int, error)
	SaveFile(ctx context.Context, file settlementsstore.FileRecords, now time.Time) error
	ReplaceAll(ctx context.Context, scopes []settlements.ReplacedPeriods, files []settlementsstore.FileRecords, now time.Time) (utilityRemoved, annualRemoved int, err error)
}

const moduleSettlementImport = "settlements.import"

// Messages of the import endpoints (English; the SPA translates them).
const (
	previewFailedMessage = "Settlement preview failed"
	importFailedMessage  = "Settlement import failed"
)

// Findings that are not produced by the checks ported to the validate
// package; they stay Polish, as the findings inside a payload do.
const (
	saveFailedMessage   = "Nie udało się zapisać pliku. Ponów podgląd i spróbuj jeszcze raz."
	cleanAbortedMessage = "Czysty import przerwano z powodu błędów w innym pliku. Nic nie zostało usunięte ani zapisane."
	cleanSaveFailed     = "Czysty import się nie powiódł. Nic nie zostało usunięte ani zapisane."
)

func (s *Service) importFailed(ctx context.Context, message string, err error) {
	if s.Logger != nil {
		logging.FromContext(ctx, s.Logger(moduleSettlementImport)).Error(message, zap.Error(err))
	}
}
