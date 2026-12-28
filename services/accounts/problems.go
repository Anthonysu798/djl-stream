package accounts

const (
	codeInvalid = "invalid"

	fieldUsername = "username"
	fieldEmail    = "email"
)

// Problem is a refusal that the person who asked is told about.
type Problem struct {
	// Code is for the interface to translate.
	Code string
	// Field names what has to change in the request, if anything.
	Field   string
	Message string
}

func (p *Problem) Error() string { return p.Message }

// The reasons for refusing something.
var (
	ErrSignupsClosed    = &Problem{Code: "signups_closed", Message: "Nobody can sign up at the moment."}
	ErrBlocked          = &Problem{Code: "blocked", Message: "The operator does not allow this email address or this network."}
	ErrTermsRequired    = &Problem{Code: "terms_required", Field: "acceptTerms", Message: "You have to accept the terms."}
	ErrUsernameInvalid  = &Problem{Code: "username_invalid", Field: fieldUsername, Message: "A username has 3 to 25 letters, digits or underscores."}
	ErrUsernameReserved = &Problem{Code: "username_reserved", Field: fieldUsername, Message: "Nobody can have this username."}
	ErrUsernameTaken    = &Problem{Code: "username_taken", Field: fieldUsername, Message: "Somebody has this username."}
	ErrEmailInvalid     = &Problem{Code: "email_invalid", Field: fieldEmail, Message: "This is not an email address."}
	ErrEmailDisposable  = &Problem{Code: "email_disposable", Field: fieldEmail, Message: "Use an address that you will keep."}
	ErrEmailTaken       = &Problem{Code: "email_taken", Field: fieldEmail, Message: "There is an account with this email address."}
	ErrPasswordWeak     = &Problem{Code: "password_weak", Field: "password", Message: "Choose 8 to 72 characters that are hard to guess, and not your name or address."}
	ErrInvalid          = &Problem{Code: codeInvalid, Message: "The request is not valid."}
	ErrBioInvalid       = &Problem{Code: codeInvalid, Field: "bio", Message: "The text is too long."}
	ErrLinksInvalid     = &Problem{Code: codeInvalid, Field: "links", Message: "A link has to begin with https:// or http://, and there can be 8."}
	ErrLanguageInvalid  = &Problem{Code: codeInvalid, Field: "language", Message: "This is not a language."}
	ErrThemeInvalid     = &Problem{Code: codeInvalid, Field: "theme", Message: "There is no such theme."}
	ErrPictureInvalid   = &Problem{Code: codeInvalid, Field: "image", Message: "Use a PNG, JPEG or WebP picture of up to 4096 pixels."}
	ErrPictureTooLarge  = &Problem{Code: "too_large", Field: "image", Message: "A picture can have 200 KB."}

	ErrProofRequired    = &Problem{Code: "proof_required", Message: "Solve a challenge first."}
	ErrProofInvalid     = &Problem{Code: "proof_invalid", Message: "The solution of the challenge does not count. Get a new one."}
	ErrWrongCredentials = &Problem{Code: "wrong_credentials", Message: "The name or the password is wrong."}
	ErrWrongPassword    = &Problem{Code: "wrong_password", Field: "password", Message: "The password is wrong."}
	ErrCodeInvalid      = &Problem{Code: "code_invalid", Field: "code", Message: "The code is wrong, or it does not work anymore."}
	ErrCodeExpired      = &Problem{Code: "code_expired", Field: "code", Message: "The code does not work anymore. Get a new one."}
	ErrSuspended        = &Problem{Code: "suspended", Message: "This account is suspended."}
	ErrTooManyAttempts  = &Problem{Code: "too_many_attempts", Message: "Too many attempts. Wait a while and try again."}
	ErrNoEmail          = &Problem{Code: "forbidden", Message: "This server can't send email."}
	ErrSessionNotFound  = &Problem{Code: "not_found", Message: "This browser is not signed in anymore."}
)
