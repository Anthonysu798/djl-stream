package configrepository

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/Anthonysu798/djl-stream/models"
)

// The settings that can come from the environment.
const (
	serverURLEnv        = "DJL_STREAM_SERVER_URL"
	smtpHostEnv         = "DJL_STREAM_SMTP_HOST"
	smtpPortEnv         = "DJL_STREAM_SMTP_PORT"
	smtpUsernameEnv     = "DJL_STREAM_SMTP_USERNAME"
	smtpPasswordEnv     = "DJL_STREAM_SMTP_PASSWORD"      //nolint:gosec // G101: the name of a variable
	smtpPasswordFileEnv = "DJL_STREAM_SMTP_PASSWORD_FILE" //nolint:gosec // G101: the name of a variable
	smtpFromEnv         = "DJL_STREAM_SMTP_FROM"
	smtpSecurityEnv     = "DJL_STREAM_SMTP_SECURITY"
)

const (
	startTLSPort = 587
	tlsPort      = 465
)

// Environment has the settings that whoever starts the server can give it. Each
// counts as long as the admin has not saved another one.
type Environment struct {
	ServerURL string
	// SMTP is empty when no mail server is set.
	SMTP models.SMTPSettings
}

// Option changes a repository that New makes.
type Option func(*SqlConfigRepository)

// WithEnvironment has the repository use these settings while none are saved.
func WithEnvironment(environment Environment) Option {
	return func(r *SqlConfigRepository) { r.environment = environment }
}

// ReadEnvironment reads the settings with getenv. What is invalid is left out and
// is in the error, which names the variables but never repeats a value, since a
// secret can end up in the wrong one.
func ReadEnvironment(getenv func(string) string) (Environment, error) {
	serverURL, urlErr := readServerURL(getenv)
	mail, mailErr := readSMTP(getenv)
	if mailErr != nil {
		mailErr = fmt.Errorf("the mail server of the environment is not used: %w", mailErr)
	}
	return Environment{ServerURL: serverURL, SMTP: mail}, errors.Join(urlErr, mailErr)
}

func readServerURL(getenv func(string) string) (string, error) {
	value := strings.TrimRight(strings.TrimSpace(getenv(serverURLEnv)), "/")
	if value == "" {
		return "", nil
	}
	address, err := url.Parse(value)
	if err != nil || address.Hostname() == "" || (address.Scheme != "https" && address.Scheme != "http") ||
		value != address.Scheme+"://"+address.Host {
		return "", fmt.Errorf("%s is not used: it has to look like https://live.example.com", serverURLEnv)
	}
	if ip, err := netip.ParseAddr(address.Hostname()); err == nil && ip.IsPrivate() {
		return "", fmt.Errorf("%s is not used: a private address can't be reached by visitors", serverURLEnv)
	}
	return value, nil
}

func readSMTP(getenv func(string) string) (models.SMTPSettings, error) {
	var none models.SMTPSettings
	value := func(name string) string { return strings.TrimSpace(getenv(name)) }

	if value(smtpHostEnv) == "" {
		for _, name := range []string{smtpUsernameEnv, smtpPasswordEnv, smtpPasswordFileEnv, smtpFromEnv} {
			if value(name) != "" {
				return none, fmt.Errorf("%s is set, but %s is not", name, smtpHostEnv)
			}
		}
		return none, nil
	}

	password, err := readSMTPPassword(getenv)
	if err != nil {
		return none, err
	}
	settings := models.SMTPSettings{
		Host:     value(smtpHostEnv),
		Username: value(smtpUsernameEnv),
		Password: password,
		From:     value(smtpFromEnv),
		Security: models.SMTPSecurity(strings.ToLower(value(smtpSecurityEnv))),
	}
	if port := value(smtpPortEnv); port != "" {
		if settings.Port, err = strconv.Atoi(port); err != nil {
			return none, fmt.Errorf("%s is not a number", smtpPortEnv)
		}
	}
	addUsualSMTP(&settings, value(smtpPortEnv) != "")

	if (settings.Username == "") != (settings.Password == "") {
		return none, fmt.Errorf("%s and %s only work together", smtpUsernameEnv, smtpPasswordEnv)
	}
	if field, reason := settings.Invalid(); field != "" {
		return none, fmt.Errorf("%s: %s", smtpEnvOf[field], reason)
	}
	return settings, nil
}

// smtpEnvOf has the variable of each field that SMTPSettings.Invalid can name.
var smtpEnvOf = map[string]string{
	"Host":     smtpHostEnv,
	"Port":     smtpPortEnv,
	"Username": smtpUsernameEnv,
	"Password": smtpPasswordEnv,
	"From":     smtpFromEnv,
	"Security": smtpSecurityEnv,
}

// addUsualSMTP fills in the port that goes with the encryption, or the other way
// around.
func addUsualSMTP(settings *models.SMTPSettings, hasPort bool) {
	if settings.Security == "" {
		settings.Security = models.SMTPSecurityStartTLS
		if settings.Port == tlsPort {
			settings.Security = models.SMTPSecurityTLS
		}
	}
	if !hasPort {
		settings.Port = startTLSPort
		if settings.Security == models.SMTPSecurityTLS {
			settings.Port = tlsPort
		}
	}
}

// readSMTPPassword takes the password from its variable or from a file, as
// Docker and others hand out secrets.
func readSMTPPassword(getenv func(string) string) (string, error) {
	password, path := getenv(smtpPasswordEnv), getenv(smtpPasswordFileEnv)
	if path == "" {
		return password, nil
	}
	if password != "" {
		return "", fmt.Errorf("set %s or %s, not both", smtpPasswordEnv, smtpPasswordFileEnv)
	}
	content, err := os.ReadFile(path) //nolint:gosec // G304: whoever starts the server chooses the file
	if err != nil {
		var reason *os.PathError
		if errors.As(err, &reason) {
			err = reason.Err
		}
		return "", fmt.Errorf("the file of %s can't be read: %w", smtpPasswordFileEnv, err)
	}
	password = strings.TrimRight(string(content), "\r\n")
	if password == "" {
		return "", fmt.Errorf("the file of %s is empty", smtpPasswordFileEnv)
	}
	return password, nil
}
