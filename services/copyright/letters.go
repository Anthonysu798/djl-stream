package copyright

import (
	"fmt"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
)

// wholeDay is how the letters write a day.
const wholeDay = "2 January 2006"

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

// receivedOn returns when a notice came. The operator enters no more than a day.
func receivedOn(notice *models.CopyrightNotice) string {
	if notice.Source == models.CopyrightNoticeByForm {
		return notice.ReceivedAt.UTC().Format("2 January 2006, 15:04 UTC")
	}
	return notice.ReceivedAt.UTC().Format(wholeDay)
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

// quoted marks every line, so that nothing in a notice can look like a word of the
// operator. Mail programs hide what is behind a ">".
func quoted(text string) string {
	return "| " + strings.ReplaceAll(lineBreaks.Replace(text), "\n", "\n| ")
}

func (s *Service) ownerLetter(notice *models.CopyrightNotice, owner *Owner) *Letter {
	site := s.siteName()
	return &Letter{
		To:      owner.email,
		Subject: fmt.Sprintf("Somebody says that your stream on %s used their work", site),
		Body: fmt.Sprintf(`Hello %s,

we got the notice below on %s. It is about your channel %s

Canadian law makes us pass it on to you. It is a claim by the sender. We did not decide whether it is right, and we did not tell the sender who you are.

If you used the work without permission, please stop. If you think that the claim is wrong, you don't have to answer the sender. You can tell us why, and you can ask a lawyer. More about this: %s

We have to keep a record of whose channel this is for six months from the day we got the notice, or for a year if the sender goes to court.

Our reference: %s

%s

The notice, with a line in front of everything that the sender wrote:

%s
`, owner.Username, receivedOn(notice), s.addressOf(notice.Channel), s.pageOf("/legal/copyright/#counter"), notice.Reference, s.signature(), quoted(notice.Content)),
	}
}

// claimantLetter never says who the owner of the channel is. It leaves out the name
// of the claimant, because anybody can write anything there next to the address of
// somebody else.
func (s *Service) claimantLetter(notice *models.CopyrightNotice) *Letter {
	became := fmt.Sprintf("We could not forward it to the owner of the channel. The reason:\n\n%s", notice.Reason)
	if notice.State == models.CopyrightNoticeForwarded {
		became = fmt.Sprintf(`We forwarded it to the owner of the channel on %s.

We keep a record of whose channel it was for six months from the day we got your notice. If you go to court about it, tell us within that time, and we keep the record for a year from that day. We only say who it is when a court orders it or the law asks for it.`, notice.HandledAt.UTC().Format(wholeDay))
	}
	return &Letter{
		To:      notice.ClaimantEmail,
		Subject: fmt.Sprintf("Your copyright notice %s to %s", notice.Reference, s.siteName()),
		Body: fmt.Sprintf(`Hello,

we got your notice %s about the channel %s on %s.

%s

%s
`, notice.Reference, s.addressOf(notice.Channel), receivedOn(notice), became, s.signature()),
	}
}
