package settlementtest

// Service is one service block of a utility page.
type Service struct {
	Name   string
	Column string
	Lines  []string
}

// UtilityPageOptions override the default utility page. Empty strings and nil
// slices keep the defaults; an empty non-nil slice prints none.
type UtilityPageOptions struct {
	Issued      string
	Owner       string
	OwnerSet    bool // print Owner even when it is empty
	ApartmentID string
	Services    []Service
	Meters      []string
	Period      [2]string
	Summaries   []string
	Total       string
}

// FixtureServices is the advance and the settlement of hot water.
var FixtureServices = []Service{
	{Name: "Zaliczka CW", Column: "Zaliczka", Lines: []string{"01/05/2022 30/09/2022 15,000000 32,00 480,00"}},
	{Name: "Wyrównanie zaliczek CW", Column: "Do zapłaty", Lines: []string{"01/05/2022 30/09/2022 10,300000 32,00 329,60"}},
}

func or(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// UtilityPage is a page of a fictional utility settlement that adds up.
func UtilityPage(o UtilityPageOptions) FixturePage {
	owner := o.Owner
	if !o.OwnerSet {
		owner = or(o.Owner, "Kowalska Anna")
	}
	services := o.Services
	if services == nil {
		services = FixtureServices
	}
	meters := o.Meters
	if meters == nil {
		meters = []string{"CW 01 7000001 (CW 1) 30/04/2022 105,500 30/09/2022 115,800 10,300 m3"}
	}
	period := o.Period
	if period[0] == "" {
		period = [2]string{"01/05/2022", "30/09/2022"}
	}
	summaries := o.Summaries
	if summaries == nil {
		summaries = []string{"CW: 10,300000 - 15,000000 = -4,700000 -150,40"}
	}

	page := FixturePage{
		RX("Gdańsk , dn. "+or(o.Issued, "03/10/2022"), 400),
		R("Wspólnota Mieszkaniowa Testowa"),
		RX("Rozliczenie zaliczek za media", 180),
		R("Klient: " + owner),
		R("Lokal: " + or(o.ApartmentID, "TST01-TST01-00000-00001M") + " Nazwa:Lipowa 5 / 1"),
	}
	for _, s := range services {
		page = append(page, R("Usługa:"+s.Name), R("Okres od Okres do Ilość Cena "+s.Column))
		for _, line := range s.Lines {
			page = append(page, R(line))
		}
	}
	page = append(page, R("URZĄDZENIE TYP DATA POCZ. STAN POCZ. DATA KOŃ. STAN KOŃ. ZUŻYCIE"))
	for _, m := range meters {
		page = append(page, R(m))
	}
	page = append(page, R(period[0]+" "+period[1]+" Zużycie Suma zaliczek Do rozliczenia Do zapłaty [zł] *"))
	for _, s := range summaries {
		page = append(page, R(s))
	}
	return append(page,
		R(or(o.Total, "Nadpłata [lokal]: 150,40")),
		R("UWAGA: kwotę nadpłaty prosimy odjąć od opłat."),
	)
}
