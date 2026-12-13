package httpapi

import (
	"net/http"

	"github.com/nasus20202/atu-ekartoteka/internal/dashboard"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// Path parameters of the tenant charge and payment operations.
type apartmentPath struct {
	ApartmentID string `path:"apartmentId" description:"The apartment id; only the caller's own apartments answer." format:"cuid2" example:"cmiqi2top0006x0ko1234abcd"`
}

type paymentPath struct {
	ApartmentID string `path:"apartmentId" description:"The apartment id; only the caller's own apartments answer." format:"cuid2" example:"cmiqi2top0006x0ko1234abcd"`
	Year        int64  `path:"year" description:"The payment year." example:"2025"`
}

func registerSchemas(r *httpx.Router) {
	r.RegisterSchema(http.MethodGet, "/api/dashboard/context", httpx.RouteSchema{
		OperationID: "getDashboardContext", Summary: "Read the dashboard context",
		Description: "Requires a signed-in, approved account (pending or rejected accounts are refused). The caller's dashboard context: apartments, current period and display settings.",
		Response:    dashboard.ContextDto{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/dashboard/user", httpx.RouteSchema{
		OperationID: "getDashboardUser", Summary: "Read the dashboard user view",
		Description: "Requires a signed-in, approved account (pending or rejected accounts are refused). The caller's apartments with charge notifications and payments, derived and grouped for the dashboard.",
		Response:    dashboard.UserDto{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/dashboard/charge-totals", httpx.RouteSchema{
		OperationID: "getChargeTotals", Summary: "Read charge totals of the current and previous period",
		Description: "Requires a signed-in, approved account (pending or rejected accounts are refused). Totals of the caller's charges for the current and previous period, in złoty as decimal strings.",
		Response:    dashboard.ChargeTotalsDto{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/dashboard/monthly-charges", httpx.RouteSchema{
		OperationID: "getMonthlyCharges", Summary: "Read monthly charges for the chart",
		Description: "Requires a signed-in, approved account (pending or rejected accounts are refused). Monthly charge sums ending at the current month, amounts as decimal strings in złoty.",
		Response:    []dashboard.MonthlyChargesDto{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/charges/overview", httpx.RouteSchema{
		OperationID: "getChargesOverview", Summary: "Read the charges overview",
		Description: "Requires a signed-in session. The caller's apartments with a charge summary per apartment.",
		Response:    dashboard.ChargesOverviewDto{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/charges/apartments/:apartmentId", httpx.RouteSchema{
		OperationID: "getApartmentCharges", Summary: "Read charges of one apartment",
		Description: "Requires a signed-in session. Charges of one of the caller's apartments grouped by period; 404 when the apartment is not the caller's.",
		Response:    dashboard.ApartmentChargesDto{},
		Params:      apartmentPath{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/payments/overview", httpx.RouteSchema{
		OperationID: "getPaymentsOverview", Summary: "Read the payments overview",
		Description: "Requires a signed-in session. The caller's apartments with payment years and closing balances, amounts as decimal strings in złoty.",
		Response:    dashboard.PaymentsOverviewDto{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/payments/apartments/:apartmentId/:year", httpx.RouteSchema{
		OperationID: "getPaymentDetails", Summary: "Read one apartment's payments for a year",
		Description: "Requires a signed-in session. Monthly charges and payments with opening and closing balances for one of the caller's apartments and year; amounts as decimal strings in złoty. A year outside 1900-2100 or not a number is 404.",
		Response:    dashboard.PaymentDetailsDto{},
		Params:      paymentPath{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeNotFound, httpx.CodeFailed},
	})
}
