package mailer

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http/httptest"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// fakeServer is an SMTP server that takes one conversation.
type fakeServer struct {
	port int
	// offersTLS is whether it knows STARTTLS.
	offersTLS bool
	tlsConfig *tls.Config

	from, to, data string
	// refusal is the answer to a recipient, if there can't be one.
	refusal string
	// hangsUp is whether it is gone before it confirms an email.
	hangsUp bool
	// login is what came with AUTH PLAIN, and loginEncrypted how it came.
	login          string
	loginEncrypted bool
	done           chan struct{}
}

func startServer(t *testing.T, implicitTLS, offersTLS bool) (*fakeServer, *tls.Config) {
	t.Helper()
	// It has a certificate for 127.0.0.1.
	web := httptest.NewTLSServer(nil)
	web.Close()
	roots := x509.NewCertPool()
	roots.AddCert(web.Certificate())

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	s := &fakeServer{
		port:      listener.Addr().(*net.TCPAddr).Port,
		offersTLS: offersTLS,
		tlsConfig: &tls.Config{Certificates: web.TLS.Certificates},
		done:      make(chan struct{}),
	}
	go func() {
		defer close(s.done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		if implicitTLS {
			conn = tls.Server(conn, s.tlsConfig)
		}
		defer conn.Close()
		s.converse(conn, implicitTLS)
	}()
	return s, &tls.Config{RootCAs: roots}
}

func (s *fakeServer) converse(conn net.Conn, encrypted bool) {
	lines := bufio.NewReader(conn)
	say := func(line string) { _, _ = io.WriteString(conn, line+"\r\n") }
	say("220 ready")
	for {
		line, err := lines.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		switch command := strings.ToUpper(line); {
		case strings.HasPrefix(command, "EHLO"):
			say("250-hello")
			if s.offersTLS && !encrypted {
				say("250-STARTTLS")
			}
			say("250 AUTH PLAIN")
		case command == "STARTTLS":
			say("220 go on")
			conn = tls.Server(conn, s.tlsConfig)
			lines, encrypted = bufio.NewReader(conn), true
		case strings.HasPrefix(command, "AUTH PLAIN "):
			login, _ := base64.StdEncoding.DecodeString(line[len("AUTH PLAIN "):])
			s.login, s.loginEncrypted = string(login), encrypted
			say("235 welcome")
		case strings.HasPrefix(command, "MAIL FROM:"):
			s.from = line[len("MAIL FROM:"):]
			say("250 ok")
		case strings.HasPrefix(command, "RCPT TO:"):
			s.to = line[len("RCPT TO:"):]
			if s.refusal != "" {
				say(s.refusal)
				continue
			}
			say("250 ok")
		case command == "DATA":
			say("354 go on")
			var data strings.Builder
			for {
				line, err := lines.ReadString('\n')
				if err != nil || line == ".\r\n" {
					break
				}
				data.WriteString(line)
			}
			if s.hangsUp {
				return
			}
			s.data = data.String()
			say("250 ok")
		case command == "QUIT":
			say("221 bye")
			return
		default:
			say("500 what")
		}
	}
}

func newService(t *testing.T, settings models.SMTPSettings, tlsConfig *tls.Config) *Service {
	t.Helper()
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ds.DB.SetMaxOpenConns(1)
	repository := configrepository.New(ds)
	platform := models.DefaultPlatformSettings()
	platform.SMTP = settings
	if err := repository.SetPlatformSettings(platform); err != nil {
		t.Fatal(err)
	}
	s := New(Deps{ConfigRepository: repository})
	if tlsConfig != nil {
		s.tlsConfig = tlsConfig
	}
	return s
}

func settingsFor(port int, security models.SMTPSecurity) models.SMTPSettings {
	return models.SMTPSettings{
		Host: "127.0.0.1", Port: port, Username: "mailbox", Password: "a secret",
		From: "DJL Stream <hello@example.com>", Security: security,
	}
}

func TestSendArrivesAsWritten(t *testing.T) {
	for _, security := range []models.SMTPSecurity{models.SMTPSecurityStartTLS, models.SMTPSecurityTLS, models.SMTPSecurityNone} {
		t.Run(string(security), func(t *testing.T) {
			server, tlsConfig := startServer(t, security == models.SMTPSecurityTLS, security == models.SMTPSecurityStartTLS)
			s := newService(t, settingsFor(server.port, security), tlsConfig)

			body := "Hello.\n.\nA line that begins with a dot is one line of text.\n" + strings.Repeat("Größe ", 40) + "\n"
			if err := s.Send("dj@example.org", "Dein Code für 東京", body); err != nil {
				t.Fatal(err)
			}
			<-server.done

			if server.from != "<hello@example.com>" || server.to != "<dj@example.org>" {
				t.Errorf("from %s to %s", server.from, server.to)
			}
			if server.login != "\x00mailbox\x00a secret" || server.loginEncrypted != (security != models.SMTPSecurityNone) {
				t.Errorf("signed in with %q, encrypted %v", server.login, server.loginEncrypted)
			}

			message, err := mail.ReadMessage(strings.NewReader(strings.ReplaceAll(server.data, "\r\n..", "\r\n.")))
			if err != nil {
				t.Fatal(err)
			}
			subject, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
			if err != nil || subject != "Dein Code für 東京" {
				t.Errorf("subject %q, %v", subject, err)
			}
			for _, header := range []string{"Date", "Message-Id", "From", "To"} {
				if message.Header.Get(header) == "" {
					t.Errorf("there is no %s", header)
				}
			}
			text, err := io.ReadAll(quotedprintable.NewReader(message.Body))
			if err != nil || strings.ReplaceAll(string(text), "\r\n", "\n") != body {
				t.Errorf("body %q, %v", text, err)
			}
		})
	}
}

func TestNothingIsSentWithoutProtectionThatWasAskedFor(t *testing.T) {
	server, tlsConfig := startServer(t, false, false)
	s := newService(t, settingsFor(server.port, models.SMTPSecurityStartTLS), tlsConfig)
	if err := s.Send("dj@example.org", "Code", "123456"); !errors.Is(err, ErrNoEncryption) {
		t.Fatalf("a server without STARTTLS: %v", err)
	}
	<-server.done
	if server.login != "" || server.data != "" {
		t.Fatal("something was sent in the open")
	}

	// A certificate that nobody vouches for.
	server, _ = startServer(t, true, false)
	s = newService(t, settingsFor(server.port, models.SMTPSecurityTLS), nil)
	if err := s.Send("dj@example.org", "Code", "123456"); err == nil {
		t.Fatal("trusted a certificate from anybody")
	}
}

func TestPasswordIsNotSentInTheOpen(t *testing.T) {
	server, _ := startServer(t, false, false)
	settings := settingsFor(server.port, models.SMTPSecurityNone)
	// It is this machine too, but not by a name that says so.
	settings.Host = "127.0.0.2"
	if isThisMachine(settings.Host) {
		t.Fatal("the test needs another host")
	}
	conn, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(server.port)))
	if err != nil {
		t.Fatal(err)
	}
	client, err := smtp.NewClient(conn, settings.Host)
	if err != nil {
		t.Fatal(err)
	}
	if err := signIn(client, settings); !errors.Is(err, ErrPasswordUnprotected) {
		t.Fatalf("signed in without encryption: %v", err)
	}
	client.Close()
	<-server.done
	if server.login != "" {
		t.Fatal("the password went over the network")
	}
}

func TestHeadersCannotBeInjected(t *testing.T) {
	server, _ := startServer(t, false, false)
	s := newService(t, settingsFor(server.port, models.SMTPSecurityNone), nil)

	for _, to := range []string{"", "nobody", "a@example.org\r\nBcc: b@example.org", "a@example.org, b@example.org", "A <a@example.org>"} {
		if err := s.Send(to, "Code", "text"); !errors.Is(err, ErrAddress) {
			t.Errorf("sent to %q: %v", to, err)
		}
	}
	if err := s.Send("a@example.org", "Code\r\nBcc: b@example.org\r\n\r\nother text", "text"); err != nil {
		t.Fatal(err)
	}
	<-server.done
	message, err := mail.ReadMessage(strings.NewReader(server.data))
	if err != nil {
		t.Fatal(err)
	}
	if message.Header.Get("Bcc") != "" {
		t.Error("the subject added a recipient")
	}
	if text, _ := io.ReadAll(message.Body); strings.TrimSpace(string(text)) != "text" {
		t.Errorf("the subject changed the text to %q", text)
	}
}

func TestNotConfigured(t *testing.T) {
	s := newService(t, models.SMTPSettings{Port: 587}, nil)
	if s.Enabled() {
		t.Error("enabled without a server")
	}
	if err := s.Send("a@example.org", "Code", "text"); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("sent without a server: %v", err)
	}
}

func TestErrorsDoNotNameTheRecipient(t *testing.T) {
	const recipient = "alice.b@example.org"
	for _, refusal := range []string{
		"550 5.1.1 <alice.b@example.org>: Recipient address rejected: User unknown",
		"550 no mailbox ALICE.B here",
		"451 greylisted, see https://example.net/?r=alice.b@example.org\x07",
		"550 bounce+alice.b=example.org@example.net " + strings.Repeat("is not known ", 60),
	} {
		server, _ := startServer(t, false, false)
		server.refusal = refusal
		s := newService(t, settingsFor(server.port, models.SMTPSecurityNone), nil)
		err := s.Send(recipient, "Code", "123456")
		<-server.done
		if err == nil {
			t.Fatalf("sent in spite of %q", refusal)
		}
		text := strings.ToLower(err.Error())
		if !strings.Contains(text, "answered "+refusal[:3]) || strings.Contains(text, "alice") || strings.Contains(text, "\x07") || len(text) > maxReasonLength+3 {
			t.Errorf("%q became %q", refusal, text)
		}
		var reply *textproto.Error
		if !errors.As(err, &reply) {
			t.Errorf("the answer to %q is lost", refusal)
		}
	}
}

func TestAnEmailWithoutConfirmationMayHaveArrived(t *testing.T) {
	server, _ := startServer(t, false, false)
	server.hangsUp = true
	settings := settingsFor(server.port, models.SMTPSecurityNone)
	if err := newService(t, settings, nil).Send("dj@example.org", "Hello", "Text\n"); !errors.Is(err, ErrMayHaveArrived) {
		t.Errorf("without a confirmation: %v", err)
	}
	<-server.done

	server, _ = startServer(t, false, false)
	server.refusal = "452 too many today"
	settings.Port = server.port
	if err := newService(t, settings, nil).Send("dj@example.org", "Hello", "Text\n"); err == nil || errors.Is(err, ErrMayHaveArrived) {
		t.Errorf("after a refusal: %v", err)
	}
}
