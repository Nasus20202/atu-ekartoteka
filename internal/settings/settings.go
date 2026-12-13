// Package settings holds the registry of application settings and the parsing of their values.
package settings

// Limits and defaults of the settings.
const (
	DefaultTenantHistoryYearsBack = 2
	MinTenantHistoryYearsBack     = 0
	MaxTenantHistoryYearsBack     = 20

	PrivacyPolicyMaxLength = 50_000

	// AppSettingsRowID is the primary key of the only AppSettings row; the database rejects any other id.
	AppSettingsRowID = 1
)

// Keys of the settings, as the browser sends them.
const (
	KeyTenantHistoryYearsBack = "tenantHistoryYearsBack"
	KeyPrivacyPolicy          = "privacyPolicy"
)

// Result is a parsed value, or a failure with an optional Polish message.
type Result[T any] struct {
	Value   T
	OK      bool
	Message string
}

func success[T any](value T) Result[T] { return Result[T]{Value: value, OK: true} }

func failure[T any](message string) Result[T] { return Result[T]{Message: message} }
