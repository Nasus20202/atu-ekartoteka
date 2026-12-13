package dataimport

// Tolerances of the file checks.
var (
	NalAmountTolerance     = MustDecimal("0.01")
	WplatyBalanceTolerance = MustDecimal("0.01")
	// Cross-file: sum of nal_czynsz per apartment/month vs wplaty monthly charge.
	// Rounding accumulates across multiple charge lines so allow up to 0.05 per month.
	CrossChargesTolerance = MustDecimal("0.05")
)

// SettlementDescriptionPrefix starts the charge lines settling prepaid
// advances; the exporter leaves them out of the monthly charges in wplaty.txt.
const SettlementDescriptionPrefix = "wyrównani"

// Appended to warnings about values loaded from the files that the app ignores.
const (
	MonthlyChargesIgnoredNote = "Pole naliczeń miesięcznych z wpłat jest pomijane — aplikacja używa sum naliczeń."
	ClosingBalanceIgnoredNote = "Saldo zamknięcia z pliku jest pomijane — aplikacja wylicza je z naliczeń."
)

// Batch sizes and concurrency of the import.
const (
	ImportCreateBatchSize = 500
	ImportHOAConcurrency  = 2
	// Apartment and period pairs per query when looking for charges the file dropped
	ImportPrunePairBatchSize = 200
)

// An import that removes at least ChargeRemovalMinCount charges from one HOA,
// and more than ChargeRemovalMaxShare of the charges of the apartments and
// periods in the file, waits for the admin's confirmation. The count keeps a
// few removals in a small HOA from asking.
const (
	ChargeRemovalMinCount = 10
	ChargeRemovalMaxShare = 0.2
)
