package voting

// Limits of a voting and of its confirmation links.
const (
	MaxApartmentOptions = 50
	MaxQuestions        = 20
	MaxTitleLength      = 200
	MaxDescriptionLen   = 5000
	MaxQuestionLength   = 1000

	ConfirmationTTLMinutes = 15
	// RateLimitMinutes is the window in which a user may have only one link.
	RateLimitMinutes = 5

	MaxNotificationRecipients = 500
)

// Paths of the voting pages.
const (
	PathAdmin   = "/admin/votings"
	PathTenant  = "/dashboard/votings"
	PathConfirm = "/dashboard/votings/confirm"
)
