package parse

import (
	"slices"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// annualItemBuilder collects the rows of one cost item, from its title to its
// result. Every part is printed once; nil means not read yet.
type annualItemBuilder struct {
	page             int
	title            string
	basisDescription *string
	periodFrom       *string
	periodTo         *string
	communityAmount  *decimal.Decimal
	flatBasis        *decimal.Decimal
	communityBasis   *decimal.Decimal
	coefficient      *decimal.Decimal
}

func setOnce[T any](field **T, value T) bool {
	if *field != nil {
		return false
	}
	*field = &value
	return true
}

// add takes one row; false when it is not the next recognised part.
func (b *annualItemBuilder) add(text string) bool {
	if found := annualCommunityAmount.FindStringSubmatch(text); found != nil {
		return setOnce(&b.communityAmount, parseNumber(found[1]))
	}
	if found := annualPeriod.FindStringSubmatch(text); found != nil {
		from, okFrom := parsePrintedDate(found[1])
		to, okTo := parsePrintedDate(found[2])
		if !okFrom || !okTo {
			return false
		}
		return setOnce(&b.periodFrom, from) && setOnce(&b.periodTo, to)
	}
	if found := annualBasis.FindStringSubmatch(text); found != nil {
		if b.coefficient == nil {
			return setOnce(&b.flatBasis, parseNumber(found[1]))
		}
		return setOnce(&b.communityBasis, parseNumber(found[1]))
	}
	if found := annualCoefficient.FindStringSubmatch(text); found != nil {
		return setOnce(&b.coefficient, parseNumber(found[1]))
	}
	if found := annualBasisDescription.FindStringSubmatch(text); found != nil {
		return setOnce(&b.basisDescription, found[1])
	}
	return false
}

// finish returns the item closed by its result row, or nil when parts are
// missing. Every part is present; a printed zero counts as present, as a
// Decimal object was truthy.
func (b *annualItemBuilder) finish(label, value string) *settlements.AnnualItem {
	if b.communityAmount == nil || b.periodFrom == nil || b.periodTo == nil || b.flatBasis == nil ||
		b.coefficient == nil || b.communityBasis == nil || b.basisDescription == nil || *b.basisDescription == "" {
		return nil
	}
	return &settlements.AnnualItem{
		Page:             b.page,
		Title:            b.title,
		BasisDescription: *b.basisDescription,
		PeriodFrom:       *b.periodFrom,
		PeriodTo:         *b.periodTo,
		CommunityAmount:  *b.communityAmount,
		FlatBasis:        *b.flatBasis,
		CommunityBasis:   *b.communityBasis,
		Coefficient:      *b.coefficient,
		Amount:           signedResult(label, value),
	}
}

// annualBlockHeader is what a block takes from the page header and the
// apartment row.
type annualBlockHeader struct {
	address        settlements.ApartmentAddress
	apartmentLabel string
	printedOwner   string
	issuedOn       string
}

// annualBlockBuilder collects the items of one apartment, up to the
// apartment total.
type annualBlockBuilder struct {
	header annualBlockHeader
	items  []settlements.AnnualItem
	item   *annualItemBuilder
}

// add takes one row; false when it is not a recognised part of the block.
func (b *annualBlockBuilder) add(text string, page int) bool {
	if title := annualTitle.FindStringSubmatch(text); title != nil && title[1] != "" {
		if b.item != nil {
			return false
		}
		b.item = &annualItemBuilder{title: title[1], page: page}
		return true
	}
	if annualHeading.MatchString(text) {
		return b.item == nil
	}
	if result := annualItemResult.FindStringSubmatch(text); result != nil {
		var item *settlements.AnnualItem
		if b.item != nil {
			item = b.item.finish(result[1], result[2])
		}
		if item != nil {
			b.items = append(b.items, *item)
		}
		b.item = nil
		return item != nil
	}
	return b.item != nil && b.item.add(text)
}

// finish returns the block closed by its total row, or nil when parts are
// missing.
func (b *annualBlockBuilder) finish(label, value string, page int) *settlements.ParsedAnnualRecord {
	if b.item != nil || len(b.items) == 0 {
		return nil
	}
	total := signedResult(label, value)
	froms, tos := make([]string, len(b.items)), make([]string, len(b.items))
	sum := decimal.Zero
	for i, item := range b.items {
		froms[i], tos[i] = item.PeriodFrom, item.PeriodTo
		sum = sum.Add(item.Amount)
	}
	slices.SortStableFunc(froms, strings.Compare)
	slices.SortStableFunc(tos, strings.Compare)
	return &settlements.ParsedAnnualRecord{
		Address:         b.header.address,
		ApartmentLabel:  b.header.apartmentLabel,
		PrintedOwner:    b.header.printedOwner,
		PeriodFrom:      froms[0],
		PeriodTo:        tos[len(tos)-1],
		IssuedOn:        b.header.issuedOn,
		TotalAmount:     total,
		Items:           b.items,
		ApartmentTotals: []settlements.AnnualApartmentTotal{{Page: page, Total: total, ItemSum: sum}},
	}
}
