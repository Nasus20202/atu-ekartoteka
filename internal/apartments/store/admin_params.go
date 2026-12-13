package store

import "github.com/nasus20202/atu-ekartoteka/internal/apartments"

// Search modes of the admin list filter.
const (
	searchNone = iota
	searchPlain
	searchSlash
)

func likePattern(text string) *string {
	pattern := "%" + text + "%"
	return &pattern
}

func adminParams(filter AdminListFilter, limit, offset int64) ListAdminApartmentsParams {
	params := ListAdminApartmentsParams{
		HoaID: filter.HoaID, ActiveOnly: filter.ActiveOnly, AssignableTo: filter.AssignableTo,
		SortKey: filter.Sort, SortOrder: filter.Order,
		PageLimit: limit, PageOffset: offset,
	}
	search := filter.Search
	switch {
	case search.IsEmpty():
		params.SearchMode = searchNone
	case len(search.Any) > 0:
		params.SearchMode = searchPlain
		for _, match := range search.Any {
			applyPlain(&params, match)
		}
	default:
		params.SearchMode = searchSlash
		for _, match := range search.BuildingAnyOf {
			applySlashBuilding(&params, match)
		}
		if search.NumberContains != "" {
			params.HasSlashNumber = true
			params.PSlashNumber = "%" + search.NumberContains + "%"
		}
	}
	return params
}

func countParams(params ListAdminApartmentsParams) CountAdminApartmentsParams {
	return CountAdminApartmentsParams{
		HoaID: params.HoaID, ActiveOnly: params.ActiveOnly, AssignableTo: params.AssignableTo,
		SearchMode: params.SearchMode, PNumber: params.PNumber, POwner: params.POwner,
		PEmail: params.PEmail, PAddress: params.PAddress, PBuilding: params.PBuilding,
		PCity: params.PCity, PExtOwner: params.PExtOwner, PExtApt: params.PExtApt,
		HasAddrBuilding: params.HasAddrBuilding, PAddr2: params.PAddr2, PBuilding2: params.PBuilding2,
		HasSlashBuilding: params.HasSlashBuilding, PSlashBuilding: params.PSlashBuilding,
		HasSlashAddr: params.HasSlashAddr, PSlashAddress: params.PSlashAddress,
		PSlashBuilding2: params.PSlashBuilding2, HasSlashNumber: params.HasSlashNumber,
		PSlashNumber: params.PSlashNumber,
	}
}

func applyPlain(params *ListAdminApartmentsParams, match apartments.Match) {
	if len(match) == 2 {
		params.HasAddrBuilding = true
		params.PAddr2 = likePattern(match[0].Text)
		params.PBuilding2 = likePattern(match[1].Text)
		return
	}
	for _, contains := range match {
		switch contains.Field {
		case apartments.FieldNumber:
			params.PNumber = "%" + contains.Text + "%"
		case apartments.FieldOwner:
			params.POwner = likePattern(contains.Text)
		case apartments.FieldEmail:
			params.PEmail = likePattern(contains.Text)
		case apartments.FieldAddress:
			params.PAddress = likePattern(contains.Text)
		case apartments.FieldBuilding:
			params.PBuilding = likePattern(contains.Text)
		case apartments.FieldCity:
			params.PCity = likePattern(contains.Text)
		case apartments.FieldExternalOwnerID:
			params.PExtOwner = "%" + contains.Text + "%"
		case apartments.FieldExternalApartmentID:
			params.PExtApt = "%" + contains.Text + "%"
		}
	}
}

func applySlashBuilding(params *ListAdminApartmentsParams, match apartments.Match) {
	if len(match) == 2 {
		params.HasSlashAddr = true
		params.PSlashAddress = likePattern(match[0].Text)
		params.PSlashBuilding2 = likePattern(match[1].Text)
		return
	}
	for _, contains := range match {
		if contains.Field == apartments.FieldBuilding {
			params.HasSlashBuilding = true
			params.PSlashBuilding = likePattern(contains.Text)
		}
	}
}
