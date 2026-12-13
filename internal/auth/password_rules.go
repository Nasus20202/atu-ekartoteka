package auth

import "strconv"

// MinPasswordLength is the shortest accepted password, in UTF-16 units.
const MinPasswordLength = 8

// PasswordTooShortMessage is shown for a password under the minimum.
var PasswordTooShortMessage = "Password must be at least " + strconv.Itoa(MinPasswordLength) + " characters long"
