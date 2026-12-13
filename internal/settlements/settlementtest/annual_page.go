package settlementtest

// AnnualItemOptions override the default annual item; empty fields keep the
// defaults.
type AnnualItemOptions struct {
	Title           string
	CommunityAmount string
	Period          [2]string
	FlatBasis       string
	Coefficient     string
	CommunityBasis  string
	Basis           string
	Result          string
}

// AnnualItem is an item whose amount follows from the formula.
func AnnualItem(o AnnualItemOptions) FixturePage {
	period := o.Period
	if period[0] == "" {
		period = [2]string{"01/01/2025", "31/12/2025"}
	}
	return FixturePage{
		RX("Rozliczenie kwoty proporcjonalnie", FixtureRecipientX),
		R("Tytułem: " + or(o.Title, "ROZLICZENIE KOSZTÓW CW ZA ROK 2025 - CIEPŁA WODA")),
		{Text: "* wartość dodatnia = niedopłata,", X: 408, Size: LegendSize},
		R("Kwota do rozliczenia:* " + or(o.CommunityAmount, "-800,00") + " zł."),
		R("Za okres od: " + period[0] + " do:" + period[1]),
		RX(or(o.FlatBasis, "1000,00"), 303),
		R("Współczynnik dla lokalu: " + or(o.Coefficient, "0,0400")),
		RX(or(o.CommunityBasis, "25000,00"), 303),
		R("Współczynnik ustalony wg: " + or(o.Basis, "Wyrównanie zaliczek CW")),
		R(or(o.Result, "Nadpłata [naliczenie]: 32,00 zł.")),
	}
}

// AnnualHeader is the page header of one owner.
func AnnualHeader(issued, owner string) FixturePage {
	return FixturePage{
		RX("Gdańsk , dn. "+or(issued, "29/01/2026"), 400),
		RX("Wspólnota Mieszkaniowa Testowa", 30),
		RX(or(owner, "Kowalska Anna"), FixtureRecipientX),
		RX("ul. Lipowa 5 / 01 , Gdańsk", FixtureRecipientX),
	}
}

// AnnualPageOptions override the default annual page; empty fields and a nil
// Items keep the defaults.
type AnnualPageOptions struct {
	Issued         string
	Owner          string
	Apartment      string
	Items          []FixturePage
	ApartmentTotal string
	OwnerTotal     string
}

// AnnualPage is a page of a fictional annual settlement of one owner, without
// a title.
func AnnualPage(o AnnualPageOptions) FixturePage {
	items := o.Items
	if items == nil {
		items = []FixturePage{AnnualItem(AnnualItemOptions{})}
	}
	page := append(AnnualHeader(o.Issued, o.Owner), R("Lokal: "+or(o.Apartment, "Lipowa 5 / 1")))
	for _, item := range items {
		page = append(page, item...)
	}
	return append(page,
		R(or(o.ApartmentTotal, "Nadpłata [lokal]: 32,00 zł.")),
		R(or(o.OwnerTotal, "Nadpłata [Klient]: 32,00 zł.")),
		R("KWOTĘ Z ROZLICZENIA PROSZĘ ODJĄĆ OD OPŁAT."),
	)
}
