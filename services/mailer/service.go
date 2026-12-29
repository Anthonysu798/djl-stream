// Package mailer sends the few emails of the platform over SMTP.
package mailer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
)

const (
	connectLimit = 10 * time.Second
	// sendLimit is for the whole conversation with the server.
	sendLimit = 30 * time.Second
	// maxSubjectPiece is how many bytes of a subject are encoded together. With the
	// name of the header they are 73 characters.
	maxSubjectPiece = 39
)

// Reasons for not sending an email.
var (
	// ErrNotConfigured is returned while no SMTP server is set.
	ErrNotConfigured = errors.New("this server can't send email")
	ErrAddress       = errors.New("this is not an email address")
	ErrNoEncryption  = errors.New("the SMTP server does not offer STARTTLS")
	// ErrPasswordUnprotected is returned instead of sending the password in a
	// way that others on the network can read.
	ErrPasswordUnprotected = errors.New("without encryption the password is only sent to this machine itself")
	// ErrMayHaveArrived is returned when the server got the whole email and then
	// never said whether it takes it.
	ErrMayHaveArrived = errors.New("the SMTP server did not confirm the email, which may have arrived")
)

// Deps are what the service needs.
type Deps struct {
	ConfigRepository configrepository.ConfigRepository
}

// Service sends email.
type Service struct {
	configRepository configrepository.ConfigRepository
	// tlsConfig is empty except in tests, which bring their own certificate.
	tlsConfig *tls.Config
}

// New returns a Service. It reads the settings each time it sends.
func New(deps Deps) *Service {
	return &Service{configRepository: deps.ConfigRepository, tlsConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
}

// Enabled reports whether an SMTP server is set.
func (s *Service) Enabled() bool {
	settings := s.configRepository.GetPlatformSettings().SMTP
	return settings.Host != "" && settings.From != ""
}

// Send sends a plain text email. The error can go into a log, as it does not say
// to whom.
func (s *Service) Send(to, subject, body string) error {
	if !s.Enabled() {
		return ErrNotConfigured
	}
	settings := s.configRepository.GetPlatformSettings().SMTP

	from, err := mail.ParseAddress(settings.From)
	if err != nil {
		return fmt.Errorf("the sender: %w", ErrAddress)
	}
	recipient, err := mail.ParseAddress(to)
	if err != nil || recipient.Address != to {
		return ErrAddress
	}
	message, err := compose(from, recipient, subject, body)
	if err != nil {
		return err
	}
	return withoutAddresses(s.deliver(settings, from.Address, recipient.Address, message), recipient.Address)
}

// compose returns the message as it goes over the wire. Everything that ends up
// in a header is encoded, so that a line break can't start another one.
func compose(from, to *mail.Address, subject, body string) ([]byte, error) {
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return nil, err
	}

	var message bytes.Buffer
	for _, header := range [][2]string{
		{"From", from.String()},
		{"To", to.String()},
		{"Subject", encodedSubject(withoutControls(subject))},
		{"Date", time.Now().Format(time.RFC1123Z)},
		{"Message-ID", fmt.Sprintf("<%s@%s>", hex.EncodeToString(id), domainOf(from.Address))},
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=utf-8"},
		{"Content-Transfer-Encoding", "quoted-printable"},
		// Keeps vacation notices from answering.
		{"Auto-Submitted", "auto-generated"},
	} {
		fmt.Fprintf(&message, "%s: %s\r\n", header[0], header[1])
	}
	message.WriteString("\r\n")

	text := quotedprintable.NewWriter(&message)
	if _, err := io.WriteString(text, strings.ReplaceAll(body, "\n", "\r\n")); err != nil {
		return nil, err
	}
	if err := text.Close(); err != nil {
		return nil, err
	}
	return message.Bytes(), nil
}

// encodedSubject returns a subject for the header. One that is not plain is encoded in
// pieces, each in a line of its own, because RFC 2047 allows 76 characters in a line.
// The encoder of the standard library puts them all into one. A plain one that looks
// encoded is encoded too, so that it is read as it was written.
func encodedSubject(subject string) string {
	isPlain := !strings.ContainsFunc(subject, func(r rune) bool { return r > '~' }) && !strings.Contains(subject, "=?")
	if isPlain {
		return subject
	}
	var pieces []string
	piece := ""
	for _, r := range strings.ToValidUTF8(subject, "\ufffd") {
		if len(piece)+utf8.RuneLen(r) > maxSubjectPiece {
			pieces = append(pieces, piece)
			piece = ""
		}
		piece += string(r)
	}
	pieces = append(pieces, piece)
	for i, piece := range pieces {
		pieces[i] = "=?utf-8?B?" + base64.StdEncoding.EncodeToString([]byte(piece)) + "?="
	}
	return strings.Join(pieces, "\r\n ")
}

func withoutControls(value string) string {
	return strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f {
			return ' '
		}
		return r
	}, value)
}

func domainOf(address string) string {
	return address[strings.LastIndex(address, "@")+1:]
}

// deliver has the conversation with the SMTP server.
func (s *Service) deliver(settings models.SMTPSettings, from, to string, message []byte) error {
	conn, err := s.connect(settings)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(sendLimit)); err != nil {
		return err
	}

	client, err := smtp.NewClient(conn, settings.Host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Hello(domainOf(from)); err != nil {
		return err
	}
	if settings.Security == models.SMTPSecurityStartTLS {
		if offered, _ := client.Extension("STARTTLS"); !offered {
			return ErrNoEncryption
		}
		if err := client.StartTLS(s.tlsFor(settings.Host)); err != nil {
			return err
		}
	}
	if err := signIn(client, settings); err != nil {
		return err
	}

	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	data, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := data.Write(message); err != nil {
		return err
	}
	if err := data.Close(); err != nil {
		var reply *textproto.Error
		if errors.As(err, &reply) {
			return err
		}
		return fmt.Errorf("%w: %w", ErrMayHaveArrived, err)
	}
	// The server has the message. How it says goodbye does not matter.
	_ = client.Quit()
	return nil
}

func (s *Service) connect(settings models.SMTPSettings) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), connectLimit)
	defer cancel()

	address := net.JoinHostPort(settings.Host, strconv.Itoa(settings.Port))
	if settings.Security == models.SMTPSecurityTLS {
		dialer := tls.Dialer{Config: s.tlsFor(settings.Host)}
		return dialer.DialContext(ctx, "tcp", address)
	}
	return (&net.Dialer{}).DialContext(ctx, "tcp", address)
}

func (s *Service) tlsFor(host string) *tls.Config {
	config := s.tlsConfig.Clone()
	config.ServerName = host
	return config
}

func signIn(client *smtp.Client, settings models.SMTPSettings) error {
	if settings.Username == "" {
		return nil
	}
	if _, encrypted := client.TLSConnectionState(); !encrypted && !isThisMachine(settings.Host) {
		return ErrPasswordUnprotected
	}
	return client.Auth(smtp.PlainAuth("", settings.Username, settings.Password, settings.Host))
}

func isThisMachine(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
