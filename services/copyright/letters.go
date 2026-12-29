package copyright

import (
	"fmt"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/mailer"
)

// Letter is an email, or what the operator sends without a mail server.
type Letter struct {
	// To is empty when no address is known.
	To      string
	Subject string
	Body    string
}

// write makes the text of a notice from the parts of the form. The labels are those
// of section 41.25(2) of the act.
func (s *Service) write(form Form, handle string, happenedAt time.Time) string {
	link := ""
	if form.WorkLink != "" {
		link = "\nLink to the work: " + form.WorkLink
	}
	return fmt.Sprintf(`Claimant: %s
Address:
%s
Email: %s

Work:
%s%s

Right of the claimant in the work:
%s

Channel: %s

What was done there without permission:
%s

Date and time: %s (%s, %s)

The claimant confirmed that this notice has no offer to settle, no demand for payment or personal data, and no link to any of these.`,
		form.Name, form.Address, form.Email, form.Work, link, form.Right, s.addressOf(handle), form.Claim,
		happenedAt.Format("2 January 2006, 15:04"), form.TimeZone, happenedAt.UTC().Format("15:04 UTC on 2 January"))
}

// addressOf returns the address of a channel, as well as the server knows its own.
func (s *Service) addressOf(handle string) string {
	return s.pageOf("/" + handle + "/")
}

func (s *Service) pageOf(path string) string {
	return strings.TrimSuffix(s.configRepository.GetServerURL(), "/") + path
}

func (s *Service) siteName() string {
	return configrepository.PublicName(s.configRepository)
}

// signature is who the letters are from.
func (s *Service) signature() string {
	operator := s.configRepository.GetPlatformSettings().Operator
	lines := []string{}
	for _, line := range []string{operator.Name, operator.Contact} {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return s.siteName()
	}
	return strings.Join(lines, "\n")
}

// factsOf returns what the letters say about a notice. The operator enters no more
// than the day when it came.
func (s *Service) factsOf(notice *models.CopyrightNotice) facts {
	about := facts{
		site: s.siteName(), channel: s.addressOf(notice.Channel), reference: notice.Reference, help: s.pageOf("/legal/copyright/#counter"),
		receivedAt: notice.ReceivedAt, hasTime: notice.Source == models.CopyrightNoticeByForm,
	}
	if notice.State == models.CopyrightNoticeForwarded {
		about.forwardedAt = notice.HandledAt
	}
	return about
}

// inAllLanguages writes a letter in every language, that of the reader first. A line at
// the top announces the others. It also returns the labels in every language for what
// comes after the letter only once.
func inAllLanguages(tag string, write func(words) mailer.Text, label func(words) string) (letter mailer.Text, labels string) {
	languages := mailer.AllLanguagesFor(tag)
	written, titles, below := make([]mailer.Text, len(languages)), make([]string, len(languages)), []string{}
	for i, language := range languages {
		in := texts[language]
		written[i], titles[i] = write(in), label(in)
		if i > 0 {
			below = append(below, in.below)
		}
	}
	letter = mailer.Join(written)
	letter.Body = strings.Join(below, "\n") + "\n\n" + letter.Body + "\n" + mailer.Rule + "\n\n"
	return letter, strings.Join(titles, "\n")
}

// ownerLetter has the notice once, below the text in all languages.
func (s *Service) ownerLetter(notice *models.CopyrightNotice, owner *Owner) *Letter {
	about := s.factsOf(notice)
	about.username = owner.Username
	letter, title := inAllLanguages(owner.language,
		func(in words) mailer.Text { return in.toOwner(about) },
		func(in words) string { return in.notice })
	return &Letter{
		To:      owner.email,
		Subject: letter.Subject,
		Body:    fmt.Sprintf("%s%s\n\n%s\n\n%s\n", letter.Body, s.signature(), title, quoted(notice.Content)),
	}
}

// claimantLetter never says who the owner of the channel is. It leaves out the name
// of the claimant, because anybody can write anything there next to the address of
// somebody else. Nobody knows the language of the claimant.
func (s *Service) claimantLetter(notice *models.CopyrightNotice) *Letter {
	about := s.factsOf(notice)
	letter, title := inAllLanguages("",
		func(in words) mailer.Text { return in.toClaimant(about) },
		func(in words) string { return in.reason })
	end := s.signature()
	if about.forwardedAt == nil {
		end = fmt.Sprintf("%s\n\n%s\n\n%s", title, notice.Reason, end)
	}
	return &Letter{To: notice.ClaimantEmail, Subject: letter.Subject, Body: letter.Body + end + "\n"}
}
