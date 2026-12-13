package admin

import "time"

// AssociationRecord is an association as read from the database, with the data dates its row shows.
type AssociationRecord struct {
	ID                    string
	Name                  string
	ApartmentsDataDate    *time.Time
	ChargesDataDate       *time.Time
	NotificationsDataDate *time.Time
}

// AssociationCount is the apartment count of one association, from a database group by association.
type AssociationCount struct {
	HoaID string
	Count int
}

// ApartmentOwner is the association that owns an apartment.
type ApartmentOwner struct {
	ID    string
	HoaID string
}

// ApartmentCount is a record count of one apartment, from a database group by apartment.
type ApartmentCount struct {
	ApartmentID string
	Count       int
}

// ApartmentChargeCount is the charge count of one apartment, with the newest "YYYYMM" period of that apartment.
type ApartmentChargeCount struct {
	ApartmentCount
	LastPeriod *string
}

// AssociationStatsSource holds the database groups read for the association rows. Per-apartment
// groups are attributed to their association through Apartments, because the database cannot
// group by a field of a related record.
type AssociationStatsSource struct {
	// Associations are ordered by the query; the rows keep this order.
	Associations       []AssociationRecord
	ApartmentCounts    []AssociationCount
	Apartments         []ApartmentOwner
	Charges            []ApartmentChargeCount
	Notifications      []ApartmentCount
	Payments           []ApartmentCount
	UtilitySettlements []ApartmentCount
	AnnualSettlements  []ApartmentCount
}

// sumByAssociation sums per-apartment counts into their association. Apartments without an owner are skipped.
func sumByAssociation(groups []ApartmentCount, owners map[string]string) map[string]int {
	totals := map[string]int{}
	for _, group := range groups {
		if associationID, owned := owners[group.ApartmentID]; owned {
			totals[associationID] += group.Count
		}
	}
	return totals
}

// newestPeriodByAssociation is the newest charge period across the apartments of each association.
func newestPeriodByAssociation(charges []ApartmentChargeCount, owners map[string]string) map[string]string {
	newest := map[string]string{}
	for _, charge := range charges {
		associationID, owned := owners[charge.ApartmentID]
		if !owned || charge.LastPeriod == nil {
			continue
		}
		// "YYYYMM" periods order like the months they name.
		if current, seen := newest[associationID]; !seen || *charge.LastPeriod > current {
			newest[associationID] = *charge.LastPeriod
		}
	}
	return newest
}

// BuildAssociationStatsRows builds one statistics row per association, in the order of source.Associations.
func BuildAssociationStatsRows(source AssociationStatsSource) []AssociationStatsDto {
	owners := make(map[string]string, len(source.Apartments))
	for _, apartment := range source.Apartments {
		owners[apartment.ID] = apartment.HoaID
	}
	apartments := make(map[string]int, len(source.ApartmentCounts))
	for _, group := range source.ApartmentCounts {
		apartments[group.HoaID] = group.Count
	}
	charges := make([]ApartmentCount, len(source.Charges))
	for index, charge := range source.Charges {
		charges[index] = charge.ApartmentCount
	}
	chargeTotals := sumByAssociation(charges, owners)
	notifications := sumByAssociation(source.Notifications, owners)
	payments := sumByAssociation(source.Payments, owners)
	utilitySettlements := sumByAssociation(source.UtilitySettlements, owners)
	annualSettlements := sumByAssociation(source.AnnualSettlements, owners)
	lastPeriods := newestPeriodByAssociation(source.Charges, owners)

	rows := make([]AssociationStatsDto, 0, len(source.Associations))
	for _, association := range source.Associations {
		var lastPeriod *string
		if period, found := lastPeriods[association.ID]; found {
			lastPeriod = &period
		}
		rows = append(rows, AssociationStatsDto{
			ID: association.ID, Name: association.Name,
			Apartments: apartments[association.ID], Charges: chargeTotals[association.ID],
			Notifications: notifications[association.ID], Payments: payments[association.ID],
			UtilitySettlements: utilitySettlements[association.ID], AnnualSettlements: annualSettlements[association.ID],
			LastChargePeriod:      PeriodToIsoMonth(lastPeriod),
			ApartmentsDataDate:    IsoOrNull(association.ApartmentsDataDate),
			ChargesDataDate:       IsoOrNull(association.ChargesDataDate),
			NotificationsDataDate: IsoOrNull(association.NotificationsDataDate),
		})
	}
	return rows
}
