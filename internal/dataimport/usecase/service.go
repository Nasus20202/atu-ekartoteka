// Package usecase runs the legacy data import and the on-demand database
// validation: parse and validate the files, then write one HOA per
// transaction through the owning domains' stores.
package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
)

const moduleImport = "import.handler"

// importTransactionTimeout is the per-HOA transaction limit.
const importTransactionTimeout = 60 * time.Second

// Runner runs a function in one transaction on the primary.
type Runner interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx database.Querier) error, opts ...database.TxOption) error
}

// Hoas is the association store.
type Hoas interface {
	UpsertImportHoa(ctx context.Context, q database.Querier, externalID string, apartmentsAt, chargesAt, notificationsAt *time.Time) (hoa.HomeownersAssociation, error)
	SetImportHeaderFooter(ctx context.Context, q database.Querier, hoaID string, header, footer *string) error
	ListAllHoas(ctx context.Context) ([]hoa.HomeownersAssociation, error)
}

// Apartments is the apartment store.
type Apartments interface {
	ListImportApartments(ctx context.Context, q database.Querier, hoaID string) ([]apartments.Apartment, error)
	CreateImportApartments(ctx context.Context, q database.Querier, rows []apartments.Apartment) error
	UpdateImportApartment(ctx context.Context, q database.Querier, row apartments.Apartment) error
	DeactivateImportApartments(ctx context.Context, q database.Querier, ids []string) (int64, error)
}

// Charges is the charge store.
type Charges interface {
	ListImportCharges(ctx context.Context, q database.Querier, apartmentIDs, periods []string, lineNos []int32) ([]charges.Charge, error)
	CreateImportCharges(ctx context.Context, q database.Querier, rows []charges.Charge) error
	UpdateImportCharge(ctx context.Context, q database.Querier, row charges.Charge) error
	ListChargesForPairs(ctx context.Context, q database.Querier, apartmentIDs, periods []string) ([]charges.Charge, error)
	DeleteChargesByIDs(ctx context.Context, q database.Querier, ids []string) (int64, error)
	DeleteHoaCharges(ctx context.Context, q database.Querier, hoaID string) (int64, error)
	ListStoredChargesByHoa(ctx context.Context, hoaID string) ([]charges.StoredCharge, error)
	MonthlyChargeSumsOn(ctx context.Context, q database.Querier, apartmentIDs []string, fromPeriod string, toPeriod *string) (payments.MonthlyChargeSums, error)
	MonthlyChargeSums(ctx context.Context, apartmentIDs []string, fromPeriod string, toPeriod *string) (payments.MonthlyChargeSums, error)
}

// Notifications is the charge notification store.
type Notifications interface {
	ListImportNotifications(ctx context.Context, q database.Querier, hoaID string) ([]charges.Notification, error)
	CreateImportNotifications(ctx context.Context, q database.Querier, rows []charges.Notification) error
	UpdateImportNotification(ctx context.Context, q database.Querier, row charges.Notification) error
	DeleteNotificationsByIDs(ctx context.Context, q database.Querier, ids []string) (int64, error)
	DeleteHoaNotifications(ctx context.Context, q database.Querier, hoaID string) (int64, error)
}

// Payments is the payment store.
type Payments interface {
	ListImportPayments(ctx context.Context, q database.Querier, apartmentIDs []string, years []int32) ([]payments.ImportedPayment, error)
	CreateImportPayments(ctx context.Context, q database.Querier, rows []payments.ImportedPayment) error
	UpdateImportPayment(ctx context.Context, q database.Querier, row payments.ImportedPayment) error
	DeleteHoaPayments(ctx context.Context, q database.Querier, hoaID string) (int64, error)
	ListPreviousYearPayments(ctx context.Context, q database.Querier, queries []payments.PreviousYearQuery) ([]payments.PreviousYearPayment, error)
	ListStoredPaymentsByHoa(ctx context.Context, hoaID string) ([]payments.StoredPayment, error)
}

// Service runs the import and validation flows.
type Service struct {
	Runner Runner
	// Reads is the writer: database validation must see imports that just
	// ran, never a lagging replica.
	Reads         database.Querier
	Hoas          Hoas
	Apartments    Apartments
	Charges       Charges
	Notifications Notifications
	Payments      Payments
	// Metrics counts and times the runs; nil records nothing.
	Metrics *telemetry.ImportMetrics
	Logger  func(module string) *zap.Logger
}

func (s *Service) logger() *zap.Logger {
	if s.Logger != nil {
		return s.Logger(moduleImport)
	}
	return zap.NewNop()
}
