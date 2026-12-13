package dataimport

// ChargeRemovalShare is the part of the charges the file covers that the
// import would delete.
func ChargeRemovalShare(removal ChargeRemoval) float64 {
	total := removal.Removed + removal.Kept
	if total == 0 {
		return 0
	}
	return float64(removal.Removed) / float64(total)
}

// NeedsChargeRemovalConfirmation reports a large removal, which needs the
// admin's confirmation. A confirmation covers at most the number of charges
// the admin saw; pass 0 when there is none.
func NeedsChargeRemovalConfirmation(removal ChargeRemoval, confirmed int) bool {
	return removal.Removed >= ChargeRemovalMinCount &&
		ChargeRemovalShare(removal) > ChargeRemovalMaxShare &&
		removal.Removed > confirmed
}

// CreateEmptyStats returns zeroed stats.
func CreateEmptyStats() EntityStats { return EntityStats{} }
