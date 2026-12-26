package mailer

import (
	"errors"
	"fmt"
	"net/textproto"
	"regexp"
	"strings"
)

// maxReasonLength is as much as is worth reading of what a server says.
const maxReasonLength = 300

// anyAddress is an email address in whatever a server says, in any notation.
var anyAddress = regexp.MustCompile(`[^\s<>()\[\]"',;:]+@[^\s<>()\[\]"',;:]+`)

// sendError is why an email was not sent, in words that don't give away to whom.
// SMTP servers like to repeat the address, and errors end up in logs.
type sendError struct {
	text string
	err  error
}

func (e *sendError) Error() string { return e.text }

func (e *sendError) Unwrap() error { return e.err }

// withoutAddresses returns err with a text that says nothing about recipient.
func withoutAddresses(err error, recipient string) error {
	if err == nil {
		return nil
	}
	text := err.Error()
	var reply *textproto.Error
	if errors.As(err, &reply) {
		text = fmt.Sprintf("the SMTP server answered %d: %s", reply.Code, reply.Msg)
	}

	text = anyAddress.ReplaceAllString(withoutControls(text), "(address)")
	// Some only name the mailbox.
	mailbox, _, _ := strings.Cut(recipient, "@")
	text = regexp.MustCompile(`(?i)(^|[^\pL\pN])`+regexp.QuoteMeta(mailbox)+`($|[^\pL\pN])`).ReplaceAllString(text, "$1(address)$2")
	if len(text) > maxReasonLength {
		text = strings.ToValidUTF8(text[:maxReasonLength], "") + "..."
	}
	return &sendError{text: text, err: err}
}
