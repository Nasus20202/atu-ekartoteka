package usecase

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

var errFakeWrite = errors.New("fake write failure")

// fakeDB is an in-memory implementation of every store interface. The
// querier arguments are ignored; fakeRunner provides the transaction
// snapshot semantics.
type fakeDB struct {
	hoas          []hoa.HomeownersAssociation
	apartments    []apartments.Apartment
	chargesList   []charges.Charge
	notifications []charges.Notification
	paymentsList  []payments.ImportedPayment

	failPaymentCreate bool
	seq               int
	prevErr           error
	sumsErr           error
	headerErr         error
	notifListErr      error
	notifCreateErr    error
	notifUpdateErr    error
	notifDeleteErr    error
	paymentListErr    error
	paymentUpdateErr  error
	hoasErr           error
	storedPaymentsErr error
	storedChargesErr  error
	apartmentsErr     error
	aptCreateErr      error
	aptUpdateErr      error
	aptDeactivateErr  error
	aptListCalls      int
	aptSecondListErr  bool
	chargesListErr    error
	chargesCreateErr  error
	chargesUpdateErr  error
	chargesDeleteErr  error
	upsertErr         error
	hoaDeleteErr      error
}

type fakeSnapshot struct {
	hoas          []hoa.HomeownersAssociation
	apartments    []apartments.Apartment
	chargesList   []charges.Charge
	notifications []charges.Notification
	paymentsList  []payments.ImportedPayment
	seq           int
}

func (f *fakeDB) snapshot() fakeSnapshot {
	return fakeSnapshot{
		hoas: slices.Clone(f.hoas), apartments: slices.Clone(f.apartments),
		chargesList: slices.Clone(f.chargesList), notifications: slices.Clone(f.notifications),
		paymentsList: slices.Clone(f.paymentsList), seq: f.seq,
	}
}

func (f *fakeDB) restore(snap fakeSnapshot) {
	f.hoas, f.apartments = snap.hoas, snap.apartments
	f.chargesList, f.notifications, f.paymentsList, f.seq = snap.chargesList, snap.notifications, snap.paymentsList, snap.seq
}

type fakeRunner struct{ db *fakeDB }

func (r fakeRunner) InTx(ctx context.Context, fn func(ctx context.Context, tx database.Querier) error, _ ...database.TxOption) error {
	snap := r.db.snapshot()
	if err := fn(ctx, nil); err != nil {
		r.db.restore(snap)
		return err
	}
	return nil
}

func newService(db *fakeDB) *Service {
	return &Service{
		Runner: fakeRunner{db}, Hoas: db, Apartments: db, Charges: db, Notifications: db, Payments: db,
		Logger: func(string) *zap.Logger { return zap.NewNop() },
	}
}

func (f *fakeDB) nextID(prefix string) string {
	f.seq++
	return prefix + "-" + string(rune('0'+f.seq%10)) + "-" + strings.Repeat("x", f.seq)
}

func (f *fakeDB) hoaByExternal(externalID string) (hoa.HomeownersAssociation, bool) {
	for _, row := range f.hoas {
		if row.ExternalID == externalID {
			return row, true
		}
	}
	return hoa.HomeownersAssociation{}, false
}

func (f *fakeDB) UpsertImportHoa(_ context.Context, _ database.Querier, externalID string, apartmentsAt, chargesAt, notificationsAt *time.Time) (hoa.HomeownersAssociation, error) {
	if f.upsertErr != nil {
		return hoa.HomeownersAssociation{}, f.upsertErr
	}
	if row, ok := f.hoaByExternal(externalID); ok {
		if apartmentsAt != nil {
			row.ApartmentsDataDate = apartmentsAt
		}
		if chargesAt != nil {
			row.ChargesDataDate = chargesAt
		}
		if notificationsAt != nil {
			row.NotificationsDataDate = notificationsAt
		}
		for i := range f.hoas {
			if f.hoas[i].ID == row.ID {
				f.hoas[i] = row
			}
		}
		return row, nil
	}
	row := hoa.HomeownersAssociation{
		ID: "hoa-db-" + externalID, ExternalID: externalID, Name: externalID,
		ApartmentsDataDate: apartmentsAt, ChargesDataDate: chargesAt, NotificationsDataDate: notificationsAt,
	}
	f.hoas = append(f.hoas, row)
	return row, nil
}

func (f *fakeDB) SetImportHeaderFooter(_ context.Context, _ database.Querier, hoaID string, header, footer *string) error {
	if f.headerErr != nil {
		return f.headerErr
	}
	for i := range f.hoas {
		if f.hoas[i].ID == hoaID {
			f.hoas[i].Header, f.hoas[i].Footer = header, footer
		}
	}
	return nil
}

func (f *fakeDB) ListAllHoas(context.Context) ([]hoa.HomeownersAssociation, error) {
	if f.hoasErr != nil {
		return nil, f.hoasErr
	}
	list := slices.Clone(f.hoas)
	sort.Slice(list, func(i, j int) bool { return list[i].ExternalID < list[j].ExternalID })
	return list, nil
}

func (f *fakeDB) ListImportApartments(_ context.Context, _ database.Querier, hoaID string) ([]apartments.Apartment, error) {
	if f.apartmentsErr != nil {
		return nil, f.apartmentsErr
	}
	f.aptListCalls++
	if f.aptSecondListErr && f.aptListCalls > 1 {
		return nil, errFakeWrite
	}
	list := []apartments.Apartment{}
	for _, apt := range f.apartments {
		if apt.HomeownersAssociationID == hoaID {
			list = append(list, apt)
		}
	}
	return list, nil
}

func (f *fakeDB) CreateImportApartments(_ context.Context, _ database.Querier, rows []apartments.Apartment) error {
	if f.aptCreateErr != nil {
		return f.aptCreateErr
	}
	for _, row := range rows {
		exists := slices.ContainsFunc(f.apartments, func(apt apartments.Apartment) bool {
			return apt.ExternalOwnerID == row.ExternalOwnerID && apt.ExternalApartmentID == row.ExternalApartmentID
		})
		if exists {
			continue
		}
		if row.ID == "" {
			row.ID = f.nextID("apt")
		}
		f.apartments = append(f.apartments, row)
	}
	return nil
}

func (f *fakeDB) UpdateImportApartment(_ context.Context, _ database.Querier, row apartments.Apartment) error {
	if f.aptUpdateErr != nil {
		return f.aptUpdateErr
	}
	for i := range f.apartments {
		if f.apartments[i].ID == row.ID {
			row.UserID = f.apartments[i].UserID
			f.apartments[i] = row
		}
	}
	return nil
}

func (f *fakeDB) DeactivateImportApartments(_ context.Context, _ database.Querier, ids []string) (int64, error) {
	if f.aptDeactivateErr != nil {
		return 0, f.aptDeactivateErr
	}
	var count int64
	for i := range f.apartments {
		if slices.Contains(ids, f.apartments[i].ID) && f.apartments[i].IsActive {
			f.apartments[i].IsActive = false
			count++
		}
	}
	return count, nil
}

func containsAll[T comparable](values []T, wanted T) bool { return slices.Contains(values, wanted) }

func (f *fakeDB) ListImportCharges(_ context.Context, _ database.Querier, apartmentIDs, periods []string, lineNos []int32) ([]charges.Charge, error) {
	if f.chargesListErr != nil {
		return nil, f.chargesListErr
	}
	list := []charges.Charge{}
	for _, charge := range f.chargesList {
		if containsAll(apartmentIDs, charge.ApartmentID) && containsAll(periods, charge.Period) &&
			containsAll(lineNos, int32(charge.ExternalLineNo)) {
			list = append(list, charge)
		}
	}
	return list, nil
}

func (f *fakeDB) CreateImportCharges(_ context.Context, _ database.Querier, rows []charges.Charge) error {
	if f.chargesCreateErr != nil {
		return f.chargesCreateErr
	}
	for _, row := range rows {
		exists := slices.ContainsFunc(f.chargesList, func(c charges.Charge) bool {
			return c.ApartmentID == row.ApartmentID && c.Period == row.Period && c.ExternalLineNo == row.ExternalLineNo
		})
		if exists {
			continue
		}
		if row.ID == "" {
			row.ID = f.nextID("chg")
		}
		f.chargesList = append(f.chargesList, row)
	}
	return nil
}

func (f *fakeDB) UpdateImportCharge(_ context.Context, _ database.Querier, row charges.Charge) error {
	if f.chargesUpdateErr != nil {
		return f.chargesUpdateErr
	}
	for i := range f.chargesList {
		if f.chargesList[i].ID == row.ID {
			f.chargesList[i] = row
		}
	}
	return nil
}

func (f *fakeDB) ListChargesForPairs(_ context.Context, _ database.Querier, apartmentIDs, periods []string) ([]charges.Charge, error) {
	if f.chargesListErr != nil {
		return nil, f.chargesListErr
	}
	list := []charges.Charge{}
	for _, charge := range f.chargesList {
		if containsAll(apartmentIDs, charge.ApartmentID) && containsAll(periods, charge.Period) {
			list = append(list, charge)
		}
	}
	return list, nil
}

func (f *fakeDB) DeleteChargesByIDs(_ context.Context, _ database.Querier, ids []string) (int64, error) {
	if f.chargesDeleteErr != nil {
		return 0, f.chargesDeleteErr
	}
	before := len(f.chargesList)
	f.chargesList = slices.DeleteFunc(f.chargesList, func(c charges.Charge) bool { return slices.Contains(ids, c.ID) })
	return int64(before - len(f.chargesList)), nil
}

func (f *fakeDB) hoaApartmentIDs(hoaID string) []string {
	ids := []string{}
	for _, apt := range f.apartments {
		if apt.HomeownersAssociationID == hoaID {
			ids = append(ids, apt.ID)
		}
	}
	return ids
}

func (f *fakeDB) DeleteHoaCharges(_ context.Context, _ database.Querier, hoaID string) (int64, error) {
	if f.hoaDeleteErr != nil {
		return 0, f.hoaDeleteErr
	}
	ids := f.hoaApartmentIDs(hoaID)
	before := len(f.chargesList)
	f.chargesList = slices.DeleteFunc(f.chargesList, func(c charges.Charge) bool { return slices.Contains(ids, c.ApartmentID) })
	return int64(before - len(f.chargesList)), nil
}

func (f *fakeDB) ListStoredChargesByHoa(_ context.Context, hoaID string) ([]charges.StoredCharge, error) {
	if f.storedChargesErr != nil {
		return nil, f.storedChargesErr
	}
	list := []charges.StoredCharge{}
	for _, charge := range f.chargesList {
		for _, apt := range f.apartments {
			if apt.ID == charge.ApartmentID && apt.HomeownersAssociationID == hoaID {
				list = append(list, charges.StoredCharge{Charge: charge, ExternalOwnerID: apt.ExternalOwnerID, ExternalApartmentID: apt.ExternalApartmentID})
			}
		}
	}
	return list, nil
}

func (f *fakeDB) monthlySums(apartmentIDs []string, fromPeriod string, toPeriod *string) payments.MonthlyChargeSums {
	sums := payments.MonthlyChargeSums{}
	for _, charge := range f.chargesList {
		if !containsAll(apartmentIDs, charge.ApartmentID) || charge.Period < fromPeriod {
			continue
		}
		if toPeriod != nil && charge.Period > *toPeriod {
			continue
		}
		if sums[charge.ApartmentID] == nil {
			sums[charge.ApartmentID] = payments.ChargeSumsByPeriod{}
		}
		sums[charge.ApartmentID][charge.Period] = sums[charge.ApartmentID][charge.Period].Add(charge.TotalAmount)
	}
	return sums
}

func (f *fakeDB) MonthlyChargeSumsOn(_ context.Context, _ database.Querier, apartmentIDs []string, fromPeriod string, toPeriod *string) (payments.MonthlyChargeSums, error) {
	if f.sumsErr != nil {
		return nil, f.sumsErr
	}
	return f.monthlySums(apartmentIDs, fromPeriod, toPeriod), nil
}

func (f *fakeDB) MonthlyChargeSums(_ context.Context, apartmentIDs []string, fromPeriod string, toPeriod *string) (payments.MonthlyChargeSums, error) {
	if f.sumsErr != nil {
		return nil, f.sumsErr
	}
	return f.monthlySums(apartmentIDs, fromPeriod, toPeriod), nil
}

func (f *fakeDB) ListImportNotifications(_ context.Context, _ database.Querier, hoaID string) ([]charges.Notification, error) {
	if f.notifListErr != nil {
		return nil, f.notifListErr
	}
	ids := f.hoaApartmentIDs(hoaID)
	list := []charges.Notification{}
	for _, n := range f.notifications {
		if slices.Contains(ids, n.ApartmentID) {
			list = append(list, n)
		}
	}
	return list, nil
}

func (f *fakeDB) CreateImportNotifications(_ context.Context, _ database.Querier, rows []charges.Notification) error {
	if f.notifCreateErr != nil {
		return f.notifCreateErr
	}
	for _, row := range rows {
		exists := slices.ContainsFunc(f.notifications, func(n charges.Notification) bool {
			return n.ApartmentID == row.ApartmentID && n.LineNo == row.LineNo
		})
		if exists {
			continue
		}
		if row.ID == "" {
			row.ID = f.nextID("ntf")
		}
		f.notifications = append(f.notifications, row)
	}
	return nil
}

func (f *fakeDB) UpdateImportNotification(_ context.Context, _ database.Querier, row charges.Notification) error {
	if f.notifUpdateErr != nil {
		return f.notifUpdateErr
	}
	for i := range f.notifications {
		if f.notifications[i].ID == row.ID {
			f.notifications[i] = row
		}
	}
	return nil
}

func (f *fakeDB) DeleteNotificationsByIDs(_ context.Context, _ database.Querier, ids []string) (int64, error) {
	if f.notifDeleteErr != nil {
		return 0, f.notifDeleteErr
	}
	before := len(f.notifications)
	f.notifications = slices.DeleteFunc(f.notifications, func(n charges.Notification) bool { return slices.Contains(ids, n.ID) })
	return int64(before - len(f.notifications)), nil
}

func (f *fakeDB) DeleteHoaNotifications(_ context.Context, _ database.Querier, hoaID string) (int64, error) {
	if f.hoaDeleteErr != nil {
		return 0, f.hoaDeleteErr
	}
	ids := f.hoaApartmentIDs(hoaID)
	before := len(f.notifications)
	f.notifications = slices.DeleteFunc(f.notifications, func(n charges.Notification) bool { return slices.Contains(ids, n.ApartmentID) })
	return int64(before - len(f.notifications)), nil
}

func (f *fakeDB) ListImportPayments(_ context.Context, _ database.Querier, apartmentIDs []string, years []int32) ([]payments.ImportedPayment, error) {
	if f.paymentListErr != nil {
		return nil, f.paymentListErr
	}
	list := []payments.ImportedPayment{}
	for _, payment := range f.paymentsList {
		if containsAll(apartmentIDs, payment.ApartmentID) && containsAll(years, int32(payment.Year)) {
			list = append(list, payment)
		}
	}
	return list, nil
}

func (f *fakeDB) CreateImportPayments(_ context.Context, _ database.Querier, rows []payments.ImportedPayment) error {
	if f.failPaymentCreate {
		return errFakeWrite
	}
	for _, row := range rows {
		exists := slices.ContainsFunc(f.paymentsList, func(p payments.ImportedPayment) bool {
			return p.ApartmentID == row.ApartmentID && p.Year == row.Year
		})
		if exists {
			continue
		}
		if row.ID == "" {
			row.ID = f.nextID("pay")
		}
		f.paymentsList = append(f.paymentsList, row)
	}
	return nil
}

func (f *fakeDB) UpdateImportPayment(_ context.Context, _ database.Querier, row payments.ImportedPayment) error {
	if f.paymentUpdateErr != nil {
		return f.paymentUpdateErr
	}
	for i := range f.paymentsList {
		if f.paymentsList[i].ID == row.ID {
			f.paymentsList[i] = row
		}
	}
	return nil
}

func (f *fakeDB) DeleteHoaPayments(_ context.Context, _ database.Querier, hoaID string) (int64, error) {
	if f.hoaDeleteErr != nil {
		return 0, f.hoaDeleteErr
	}
	ids := f.hoaApartmentIDs(hoaID)
	before := len(f.paymentsList)
	f.paymentsList = slices.DeleteFunc(f.paymentsList, func(p payments.ImportedPayment) bool { return slices.Contains(ids, p.ApartmentID) })
	return int64(before - len(f.paymentsList)), nil
}

func (f *fakeDB) ListPreviousYearPayments(_ context.Context, _ database.Querier, queries []payments.PreviousYearQuery) ([]payments.PreviousYearPayment, error) {
	if f.prevErr != nil {
		return nil, f.prevErr
	}
	list := []payments.PreviousYearPayment{}
	for _, payment := range f.paymentsList {
		for _, query := range queries {
			if payment.ApartmentID == query.ApartmentID && payment.Year == query.Year {
				list = append(list, payments.PreviousYearPayment{
					ApartmentID: payment.ApartmentID, Year: payment.Year, DateTo: payment.DateTo,
					OpeningBalance: payment.OpeningBalance, ClosingBalance: payment.LegacyClosingBalance,
					MonthlyPayments: payment.MonthlyPayments,
				})
			}
		}
	}
	return list, nil
}

func (f *fakeDB) ListStoredPaymentsByHoa(_ context.Context, hoaID string) ([]payments.StoredPayment, error) {
	if f.storedPaymentsErr != nil {
		return nil, f.storedPaymentsErr
	}
	list := []payments.StoredPayment{}
	for _, payment := range f.paymentsList {
		for _, apt := range f.apartments {
			if apt.ID == payment.ApartmentID && apt.HomeownersAssociationID == hoaID {
				list = append(list, payments.StoredPayment{
					ImportedPayment: payment, ExternalOwnerID: apt.ExternalOwnerID, ExternalApartmentID: apt.ExternalApartmentID,
				})
			}
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].ApartmentID != list[j].ApartmentID {
			return list[i].ApartmentID < list[j].ApartmentID
		}
		return list[i].Year < list[j].Year
	})
	return list, nil
}

func decOf(value string) decimal.Decimal { return decimal.RequireFromString(value) }

func strp(value string) *string { return &value }

func floatp(value float64) *float64 { return &value }
