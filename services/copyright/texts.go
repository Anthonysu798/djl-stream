package copyright

import (
	"fmt"
	"time"

	"github.com/Anthonysu798/djl-stream/services/mailer"
)

// facts are what the letters say. Nothing in them is from the claimant, except for the
// name of a channel that is gone, which has only letters, digits and _.
type facts struct {
	username, site, channel, reference string
	// help is the address of the page for owners.
	help string
	// receivedAt has a time of day only if hasTime is set.
	receivedAt time.Time
	hasTime    bool
	// forwardedAt is nil when the notice was not forwarded.
	forwardedAt *time.Time
}

// words are the letters in one language.
type words struct {
	// below stands at the top when this language is not the first one.
	below               string
	toOwner, toClaimant func(facts) mailer.Text
	// notice and reason stand before what is the same in every language.
	notice, reason string
}

// texts has the letters in every language. The French uses the words of the site, see
// web/components/platform/info/legal/fr/index.ts, and has a space that does not break
// before a colon. A record is "un registre" here, the word of the act (s. 41.26), and
// "un dossier" where the site means everything that it keeps about an account. Change all
// languages together, and docs/legal/canada.md with them.
var texts = map[mailer.Language]words{
	mailer.English: {
		below:      "The English text is further down.",
		toOwner:    englishToOwner,
		toClaimant: englishToClaimant,
		notice:     "The notice, with a line in front of everything that the sender wrote:",
		reason:     "The reason:",
	},
	mailer.French: {
		below:      "Le texte français se trouve plus bas.",
		toOwner:    frenchToOwner,
		toClaimant: frenchToClaimant,
		notice:     "L’avis, avec un trait vertical devant chaque ligne écrite par l’expéditeur :",
		reason:     "La raison :",
	},
}

func englishToOwner(f facts) mailer.Text {
	return mailer.Text{
		Subject: fmt.Sprintf("Somebody says that your stream on %s used their work", f.site),
		Body: fmt.Sprintf(`Hello %s,

we got the copyright notice below on %s. It is about your channel %s

Canadian law makes us pass it on to you. It is a claim by the sender. We did not decide whether it is right, and we did not tell the sender who you are.

If you used the work without permission, please stop. If you think that the claim is wrong, you don't have to answer the sender. You can tell us why, and you can ask a lawyer. More about this: %s

We have to keep a record of whose channel this is for six months from the day we got the notice, or for a year if the sender goes to court.

Our reference: %s
`, f.username, englishTime(f), f.channel, f.help, f.reference),
	}
}

func frenchToOwner(f facts) mailer.Text {
	return mailer.Text{
		Subject: fmt.Sprintf("Quelqu’un affirme que son œuvre a été utilisée dans votre diffusion sur %s", f.site),
		Body: fmt.Sprintf(`Bonjour %s,

Le %s, nous avons reçu l’avis de prétendue violation du droit d’auteur reproduit ci-dessous. Il concerne votre chaîne %s

La loi canadienne nous oblige à vous le transmettre. Il s’agit d’une allégation de l’expéditeur. Nous n’avons pas déterminé si elle est fondée, et nous n’avons pas dit à l’expéditeur qui vous êtes.

Si vous avez utilisé l’œuvre sans permission, veuillez cesser de le faire. Si vous croyez que l’allégation n’est pas fondée, vous n’êtes pas obligé de répondre à l’expéditeur. Vous pouvez nous dire pourquoi, et vous pouvez consulter un avocat. Pour en savoir plus : %s

Nous devons conserver un registre indiquant à qui appartient cette chaîne, pendant six mois à compter du jour où nous avons reçu l’avis, ou pendant un an si l’expéditeur s’adresse au tribunal.

Notre référence : %s
`, f.username, frenchTime(f), f.channel, f.help, f.reference),
	}
}

func englishToClaimant(f facts) mailer.Text {
	became := "We could not forward it to the owner of the channel. The reason is at the end of this email, as we wrote it."
	if f.forwardedAt != nil {
		became = fmt.Sprintf(`We forwarded it to the owner of the channel on %s.

We keep a record of whose channel it was for six months from the day we got your notice. If you go to court about it, tell us within that time, and we keep the record for a year from that day. We only say who it is when a court orders it or the law asks for it.`, englishDay(*f.forwardedAt))
	}
	return mailer.Text{
		Subject: fmt.Sprintf("Your copyright notice %s to %s", f.reference, f.site),
		Body: fmt.Sprintf(`Hello,

on %s we got your notice %s about the channel %s

%s
`, englishTime(f), f.reference, f.channel, became),
	}
}

func frenchToClaimant(f facts) mailer.Text {
	became := "Nous n’avons pas pu le transmettre au propriétaire de la chaîne. La raison se trouve à la fin de ce courriel, telle que nous l’avons écrite."
	if f.forwardedAt != nil {
		became = fmt.Sprintf(`Nous l’avons transmis au propriétaire de la chaîne le %s.

Nous conservons un registre indiquant à qui appartenait la chaîne, pendant six mois à compter du jour où nous avons reçu votre avis. Si vous vous adressez au tribunal à ce sujet, dites-le-nous dans ce délai, et nous conserverons le registre pendant un an à compter de ce même jour. Nous ne révélons l’identité du propriétaire que si un tribunal l’ordonne ou si la loi l’exige.`, frenchDay(*f.forwardedAt))
	}
	return mailer.Text{
		Subject: fmt.Sprintf("Votre avis sur le droit d’auteur %s envoyé à %s", f.reference, f.site),
		Body: fmt.Sprintf(`Bonjour,

Le %s, nous avons reçu votre avis %s concernant la chaîne %s

%s
`, frenchTime(f), f.reference, f.channel, became),
	}
}

func englishDay(at time.Time) string { return at.UTC().Format("2 January 2006") }

func englishTime(f facts) string {
	if !f.hasTime {
		return englishDay(f.receivedAt)
	}
	return f.receivedAt.UTC().Format("2 January 2006, 15:04 UTC")
}

var frenchMonths = [...]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}

func frenchDay(at time.Time) string {
	year, month, day := at.UTC().Date()
	ordinal := ""
	if day == 1 {
		ordinal = "er"
	}
	return fmt.Sprintf("%d%s %s %d", day, ordinal, frenchMonths[month-1], year)
}

func frenchTime(f facts) string {
	if !f.hasTime {
		return frenchDay(f.receivedAt)
	}
	at := f.receivedAt.UTC()
	return fmt.Sprintf("%s à %d h %02d UTC", frenchDay(at), at.Hour(), at.Minute())
}
