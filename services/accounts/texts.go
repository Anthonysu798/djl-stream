package accounts

import (
	"fmt"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/mailer"
)

// facts are what the emails can say. The username has only letters, digits and _.
type facts struct {
	username, site, code string
	// newAddress is masked.
	newAddress string
}

// email is what the server writes to somebody with an account, in every language that
// it has. The French uses the words of the site, see
// web/components/platform/info/legal/fr/index.ts, and has a space that does not break
// before a colon and within « ». Change all languages together.
type email map[mailer.Language]func(facts) mailer.Text

// to writes an email in the language of an account.
func (e email) to(account *models.Account, about facts) mailer.Text {
	about.username = account.Username
	languages := mailer.LanguagesFor(account.Language)
	texts := make([]mailer.Text, 0, len(languages))
	for _, language := range languages {
		texts = append(texts, e[language](about))
	}
	return mailer.Join(texts)
}

// verifyEmail has the code for the address of a new account.
var verifyEmail = email{
	mailer.English: func(f facts) mailer.Text {
		return mailer.Text{Subject: "Your code for " + f.site, Body: fmt.Sprintf(`Hello %s,

your code is %s

Enter it on %s to confirm this email address. It works for 15 minutes.

If you did not sign up, ignore this email.
`, f.username, f.code, f.site)}
	},
	mailer.French: func(f facts) mailer.Text {
		return mailer.Text{Subject: "Votre code pour " + f.site, Body: fmt.Sprintf(`Bonjour %s,

Votre code est %s

Saisissez-le sur %s pour confirmer cette adresse courriel. Il est valable 15 minutes.

Si cette inscription ne vient pas de vous, ignorez ce courriel.
`, f.username, f.code, f.site)}
	},
}

// changeEmail has the code for another address.
var changeEmail = email{
	mailer.English: func(f facts) mailer.Text {
		return mailer.Text{Subject: "Your code for " + f.site, Body: fmt.Sprintf(`Hello %s,

your code is %s

Enter it on %s to use this email address for your account. It works for 15 minutes.

If you did not ask for this, ignore this email.
`, f.username, f.code, f.site)}
	},
	mailer.French: func(f facts) mailer.Text {
		return mailer.Text{Subject: "Votre code pour " + f.site, Body: fmt.Sprintf(`Bonjour %s,

Votre code est %s

Saisissez-le sur %s pour utiliser cette adresse courriel avec votre compte. Il est valable 15 minutes.

Si cette demande ne vient pas de vous, ignorez ce courriel.
`, f.username, f.code, f.site)}
	},
}

// emailChanges goes to the address that is replaced.
var emailChanges = email{
	mailer.English: func(f facts) mailer.Text {
		return mailer.Text{Subject: "A new email address for your account on " + f.site, Body: fmt.Sprintf(`Hello %s,

somebody who knows your password asked to change the email address of your account to %s. It changes once that address is confirmed.

If this was not you, sign in and change your password now.
`, f.username, f.newAddress)}
	},
	mailer.French: func(f facts) mailer.Text {
		return mailer.Text{Subject: "Une nouvelle adresse courriel pour votre compte sur " + f.site, Body: fmt.Sprintf(`Bonjour %s,

Quelqu’un qui connaît votre mot de passe a demandé de remplacer l’adresse courriel de votre compte par %s. Le changement se fera une fois la nouvelle adresse confirmée.

Si ce n’était pas vous, connectez-vous et changez votre mot de passe immédiatement.
`, f.username, f.newAddress)}
	},
}

// passwordChanged goes out after every change of a password.
var passwordChanged = email{
	mailer.English: func(f facts) mailer.Text {
		return mailer.Text{Subject: "Your password on " + f.site + " has changed", Body: fmt.Sprintf(`Hello %s,

the password of your account on %s has changed, and every other browser was signed out.

If this was not you, choose a new password now with "Forgot your password?" on the sign-in page.
`, f.username, f.site)}
	},
	mailer.French: func(f facts) mailer.Text {
		return mailer.Text{Subject: "Votre mot de passe sur " + f.site + " a été changé", Body: fmt.Sprintf(`Bonjour %s,

Le mot de passe de votre compte sur %s a été changé, et tous les autres navigateurs ont été déconnectés.

Si ce n’était pas vous, choisissez immédiatement un nouveau mot de passe avec « Mot de passe oublié? » sur la page de connexion.
`, f.username, f.site)}
	},
}

// resetPassword has the code for a new password.
var resetPassword = email{
	mailer.English: func(f facts) mailer.Text {
		return mailer.Text{Subject: "Choose a new password for " + f.site, Body: fmt.Sprintf(`Hello %s,

your code is %s

Enter it on %s to choose a new password. It works for one hour, and only the newest one counts.

If you did not ask for this, ignore this email. Your password stays as it is.
`, f.username, f.code, f.site)}
	},
	mailer.French: func(f facts) mailer.Text {
		return mailer.Text{Subject: "Choisissez un nouveau mot de passe pour " + f.site, Body: fmt.Sprintf(`Bonjour %s,

Votre code est %s

Saisissez-le sur %s pour choisir un nouveau mot de passe. Il est valable une heure, et seul le plus récent compte.

Si cette demande ne vient pas de vous, ignorez ce courriel. Votre mot de passe reste le même.
`, f.username, f.code, f.site)}
	},
}
