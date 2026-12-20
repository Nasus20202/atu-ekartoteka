package settlementtest

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// SampleOwner is the owner of the seeded sample settlements.
const SampleOwner = "Kowalska Anna"

// ErrSampleUnparsed is returned when a sample printout does not parse, which
// means the fixtures and the parser disagree.
var ErrSampleUnparsed = errors.New("sample settlement did not parse")

func meter(device, serial, label string, year int, values [3]string) string {
	return fmt.Sprintf("%s %s (%s) 30/04/%d %s 30/09/%d %s %s m3", device, serial, label, year, values[0], year, values[1], values[2])
}

// UtilitySample is the utility settlement of one year that
// e2e/utils/settlements/settlement-samples.ts seeds: fictional, and it adds up.
func UtilitySample(year int) (settlements.UtilityData, error) {
	y := strconv.Itoa(year)
	whole := "01/05/" + y + " 30/09/" + y
	record := ParsedUtilityRecord(UtilityPageOptions{
		Issued: "03/10/" + y,
		Owner:  SampleOwner,
		Period: [2]string{"01/05/" + y, "30/09/" + y},
		Services: []Service{
			{"Zaliczka CW", "Zaliczka", []string{
				"01/05/" + y + " 30/06/" + y + " 8,000000 30,00 240,00",
				"01/07/" + y + " 30/09/" + y + " 12,000000 32,00 384,00",
			}},
			{"Wyrównanie zaliczek CW", "Do zapłaty", []string{whole + " 14,200000 32,00 454,40"}},
			{"Zaliczka ZW", "Zaliczka", []string{whole + " 25,000000 12,00 300,00"}},
			{"Wyrównanie zaliczek ZW", "Do zapłaty", []string{whole + " 27,400000 12,00 328,80"}},
			{"Zaliczka CO (m3)", "Zaliczka", []string{whole + " 30,000000 6,00 180,00"}},
			{"Wyrównanie zaliczki CO", "Do zapłaty", []string{whole + " 5,500000 6,00 33,00"}},
		},
		Meters: []string{
			meter("CO 01", "1000101", "CO mieszkania", year, [3]string{"850,300", "855,800", "5,500"}),
			meter("CW 01", "1000102", "Ciepła woda", year, [3]string{"120,400", "134,600", "14,200"}),
			meter("ZW 01", "1000103", "Zimna woda", year, [3]string{"210,150", "237,550", "27,400"}),
		},
		Summaries: []string{
			"CW: 14,200000 - 20,000000 = -5,800000 -169,60",
			"ZW: 27,400000 - 25,000000 = 2,400000 28,80",
			"CO: 5,500000 - 30,000000 = -24,500000 -147,00",
		},
		Total: "Nadpłata [lokal]: 287,80",
	})
	if record == nil {
		return settlements.UtilityData{}, ErrSampleUnparsed
	}
	return settlements.UtilityDataOf(record, "media-"+y+".pdf"), nil
}

// AnnualSample is the annual settlement of one year that
// e2e/utils/settlements/settlement-samples.ts seeds.
func AnnualSample(year int) (settlements.AnnualData, error) {
	y := strconv.Itoa(year)
	period := [2]string{"01/01/" + y, "31/12/" + y}
	items := [][5]string{
		{"Wyrównanie zaliczek CW", "-1000,00", "3600,00", "0,1000", "36000,00"},
		{"Wyrównanie zaliczki CO (m3)", "-800,00", "2400,00", "0,0750", "32000,00"},
		{"Opłata za miejsce parkingowe", "-400,00", "300,00", "0,1000", "3000,00"},
		{"Utrzymanie dźwigu", "120,00", "120,00", "0,0500", "2400,00"},
	}
	results := []string{
		"Nadpłata [naliczenie]: 100,00 zł.",
		"Nadpłata [naliczenie]: 60,00 zł.",
		"Nadpłata [naliczenie]: 40,00 zł.",
		"Niedopłata [naliczenie]: 6,00 zł.",
	}
	pages := make([]FixturePage, len(items))
	for i, item := range items {
		pages[i] = AnnualItem(AnnualItemOptions{
			Basis: item[0], CommunityAmount: item[1], FlatBasis: item[2], Coefficient: item[3], CommunityBasis: item[4],
			Period: period, Result: results[i],
			Title: "ROZLICZENIE KOSZTÓW ZA ROK " + y + " - " + strings.ToUpper(item[0]),
		})
	}
	record := ParsedAnnualRecord(AnnualPageOptions{
		Issued:         "29/01/" + strconv.Itoa(year+1),
		Owner:          SampleOwner,
		Items:          pages,
		ApartmentTotal: "Nadpłata [lokal]: 194,00 zł.",
		OwnerTotal:     "Nadpłata [Klient]: 194,00 zł.",
	})
	if record == nil || len(record.Items) != len(items) {
		return settlements.AnnualData{}, ErrSampleUnparsed
	}
	return settlements.AnnualDataOf(record, "koszty-"+y+".pdf"), nil
}
