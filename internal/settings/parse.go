package settings

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nasus20202/atu-ekartoteka/internal/privacy"
)

// UnresolvedPlaceholdersMessage is the message of a policy with [[…]] fields left.
const UnresolvedPlaceholdersMessage = "Fill in or remove the fields marked with double square brackets [[…]]"

// PolicyTooLongMessage is the message of a policy over the limit.
var PolicyTooLongMessage = "The policy can have at most " + strconv.Itoa(PrivacyPolicyMaxLength) + " characters"

// ParseYearsBack accepts a whole number of years in the allowed range; value is a decoded JSON value.
func ParseYearsBack(value any) Result[int] {
	number, isNumber := value.(float64)
	if !isNumber || number != math.Trunc(number) || number < MinTenantHistoryYearsBack || number > MaxTenantHistoryYearsBack {
		return failure[int]("")
	}
	return success(int(number))
}

// ParsePrivacyPolicy trims the text; an empty text means "no policy" and is stored as nil.
func ParsePrivacyPolicy(value any) Result[*string] {
	raw, isString := value.(string)
	if !isString {
		return failure[*string]("")
	}
	text := strings.TrimSpace(raw)
	if text == "" {
		return success[*string](nil)
	}
	if utf8.RuneCountInString(text) > PrivacyPolicyMaxLength {
		return failure[*string](PolicyTooLongMessage)
	}
	if privacy.HasPlaceholder(text) {
		return failure[*string](UnresolvedPlaceholdersMessage)
	}
	return success(&text)
}
