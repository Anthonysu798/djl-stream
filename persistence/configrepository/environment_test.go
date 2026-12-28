package configrepository

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

const mailSecret = "re_a secret"

func environmentOf(values map[string]string) (Environment, error) {
	return ReadEnvironment(func(name string) string { return values[name] })
}

func secretFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "smtp_password")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestEnvironmentIsRead(t *testing.T) {
	full := models.SMTPSettings{
		Host: "smtp.example.com", Port: 587, Username: "mailbox", Password: mailSecret,
		From: "DJL <hello@example.com>", Security: models.SMTPSecurityStartTLS,
	}
	with := func(change func(*models.SMTPSettings)) models.SMTPSettings {
		settings := full
		change(&settings)
		return settings
	}
	base := map[string]string{
		smtpHostEnv: full.Host, smtpUsernameEnv: full.Username, smtpPasswordEnv: mailSecret, smtpFromEnv: full.From,
	}

	for name, test := range map[string]struct {
		changes map[string]string
		want    models.SMTPSettings
	}{
		"defaults":              {nil, full},
		"port of TLS":           {map[string]string{smtpSecurityEnv: "TLS"}, with(func(s *models.SMTPSettings) { s.Port, s.Security = 465, models.SMTPSecurityTLS })},
		"security of port 465":  {map[string]string{smtpPortEnv: "465"}, with(func(s *models.SMTPSettings) { s.Port, s.Security = 465, models.SMTPSecurityTLS })},
		"both":                  {map[string]string{smtpPortEnv: " 2465 ", smtpSecurityEnv: "tls"}, with(func(s *models.SMTPSettings) { s.Port, s.Security = 2465, models.SMTPSecurityTLS })},
		"a password in a file":  {map[string]string{smtpPasswordEnv: "", smtpPasswordFileEnv: secretFile(t, mailSecret+"\n")}, full},
		"a server without auth": {map[string]string{smtpPasswordEnv: "", smtpUsernameEnv: ""}, with(func(s *models.SMTPSettings) { s.Username, s.Password = "", "" })},
		"nothing":               {map[string]string{smtpHostEnv: "", smtpUsernameEnv: "", smtpPasswordEnv: "", smtpFromEnv: ""}, models.SMTPSettings{}},
	} {
		values := map[string]string{}
		for key, value := range base {
			values[key] = value
		}
		for key, value := range test.changes {
			values[key] = value
		}
		if got, err := environmentOf(values); err != nil || got.SMTP != test.want {
			t.Errorf("%s: got %+v, %v", name, got.SMTP, err)
		}
	}
}

func TestInvalidEnvironmentIsReportedWithoutItsValues(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "not there")
	for name, test := range map[string]struct {
		changes  map[string]string
		reported string
	}{
		"a word as port":           {map[string]string{smtpPortEnv: mailSecret}, smtpPortEnv},
		"a port that is too large": {map[string]string{smtpPortEnv: "70000"}, smtpPortEnv},
		"unknown security":         {map[string]string{smtpSecurityEnv: mailSecret}, smtpSecurityEnv},
		"an address as host":       {map[string]string{smtpHostEnv: "https://smtp.example.com"}, smtpHostEnv},
		"a host with a port":       {map[string]string{smtpHostEnv: "smtp.example.com:587"}, smtpHostEnv},
		"no sender":                {map[string]string{smtpFromEnv: ""}, smtpFromEnv},
		"a bad sender":             {map[string]string{smtpFromEnv: mailSecret}, smtpFromEnv},
		"no host":                  {map[string]string{smtpHostEnv: ""}, smtpHostEnv},
		"no password":              {map[string]string{smtpPasswordEnv: ""}, smtpPasswordEnv},
		"no username":              {map[string]string{smtpUsernameEnv: ""}, smtpUsernameEnv},
		"a line break":             {map[string]string{smtpPasswordEnv: mailSecret + "\r\nx"}, smtpPasswordEnv},
		"a password twice":         {map[string]string{smtpPasswordFileEnv: secretFile(t, mailSecret)}, smtpPasswordFileEnv},
		"a missing file":           {map[string]string{smtpPasswordEnv: "", smtpPasswordFileEnv: missing}, smtpPasswordFileEnv},
		"an empty file":            {map[string]string{smtpPasswordEnv: "", smtpPasswordFileEnv: secretFile(t, "\n")}, smtpPasswordFileEnv},
	} {
		values := map[string]string{
			smtpHostEnv: "smtp.example.com", smtpUsernameEnv: "mailbox", smtpPasswordEnv: mailSecret, smtpFromEnv: "hello@example.com",
			serverURLEnv: "https://live.example.com",
		}
		for key, value := range test.changes {
			values[key] = value
		}
		got, err := environmentOf(values)
		if err == nil || !strings.Contains(err.Error(), test.reported) {
			t.Errorf("%s: reported %v", name, err)
			continue
		}
		if strings.Contains(err.Error(), mailSecret) {
			t.Errorf("%s: the report has the value: %v", name, err)
		}
		// Half of the settings would only fail later. The address is another matter.
		if got.SMTP != (models.SMTPSettings{}) || got.ServerURL != "https://live.example.com" {
			t.Errorf("%s: kept %+v", name, got)
		}
	}
}

func TestServerURLOfTheEnvironment(t *testing.T) {
	for value, want := range map[string]string{
		"https://live.example.com":       "https://live.example.com",
		" https://live.example.com/ ":    "https://live.example.com",
		"http://localhost:8080":          "http://localhost:8080",
		"live.example.com":               "",
		"ftp://live.example.com":         "",
		"https://":                       "",
		"https://live.example.com/a":     "",
		"https://a:b@live.example.com":   "",
		"https://live.example.com/?a=b":  "",
		"https://192.168.1.4":            "",
		"https://live.example.com\nx: y": "",
	} {
		got, err := environmentOf(map[string]string{serverURLEnv: value})
		if got.ServerURL != want || (err == nil) != (want != "") {
			t.Errorf("%q: got %q, %v", value, got.ServerURL, err)
		}
	}
}

func newRepoWithEnvironment(t *testing.T, environment Environment) (repo ConfigRepository, restart func(Environment) ConfigRepository) {
	t.Helper()
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ds.DB.SetMaxOpenConns(1)
	restart = func(environment Environment) ConfigRepository { return New(ds, WithEnvironment(environment)) }
	return restart(environment), restart
}

func TestSavedSettingsCountBeforeTheEnvironment(t *testing.T) {
	environment := Environment{ServerURL: "https://live.example.com", SMTP: models.SMTPSettings{
		Host: "smtp.example.com", Port: 587, Username: "mailbox", Password: mailSecret,
		From: "hello@example.com", Security: models.SMTPSecurityStartTLS,
	}}
	repo, restart := newRepoWithEnvironment(t, environment)

	want := models.DefaultPlatformSettings()
	want.SMTP = environment.SMTP
	if got := repo.GetPlatformSettings(); got != want {
		t.Errorf("a new server has %+v", got)
	}
	if got := repo.GetServerURL(); got != environment.ServerURL {
		t.Errorf("a new server is at %q", got)
	}

	// Closing the site to sign-ups saves the whole form, and must not turn the
	// values of the environment into saved ones.
	want.SignupsOpen = false
	if err := repo.SetPlatformSettings(want); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetServerURL(environment.ServerURL); err != nil {
		t.Fatal(err)
	}
	changed := Environment{ServerURL: "https://new.example.com", SMTP: environment.SMTP}
	changed.SMTP.Password = "a new secret"
	repo = restart(changed)
	want.SMTP = changed.SMTP
	if got := repo.GetPlatformSettings(); got != want {
		t.Errorf("after another change there is %+v", got)
	}
	if got := repo.GetServerURL(); got != changed.ServerURL {
		t.Errorf("after another change it is at %q", got)
	}

	// Without the environment nothing of it is left, and the form can be saved.
	left := restart(Environment{})
	if got := left.GetPlatformSettings().SMTP; got != models.DefaultPlatformSettings().SMTP || left.GetServerURL() != "" {
		t.Errorf("without the environment there is %+v at %q", got, left.GetServerURL())
	}
	repo = restart(changed)

	own := want
	own.SMTP = models.SMTPSettings{Host: "mail.example.org", Port: 465, From: "a@example.org", Security: models.SMTPSecurityTLS}
	if err := repo.SetPlatformSettings(own); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetServerURL("https://own.example.com"); err != nil {
		t.Fatal(err)
	}
	if got := repo.GetPlatformSettings(); got != own {
		t.Errorf("the saved mail server does not count: %+v", got)
	}
	if got := repo.GetServerURL(); got != "https://own.example.com" {
		t.Errorf("the saved address does not count: %q", got)
	}

	// Emptying them again goes back to the environment.
	own.SMTP.Host = ""
	if err := repo.SetPlatformSettings(own); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetServerURL(""); err != nil {
		t.Fatal(err)
	}
	if got := repo.GetPlatformSettings(); got != want {
		t.Errorf("after emptying there is %+v", got)
	}
	if got := repo.GetServerURL(); got != changed.ServerURL {
		t.Errorf("after emptying it is at %q", got)
	}
}

func TestPasswordOfTheEnvironmentIsNeverSaved(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mail := models.SMTPSettings{
		Host: "smtp.example.com", Port: 587, Username: "mailbox", Password: mailSecret,
		From: "hello@example.com", Security: models.SMTPSecurityStartTLS,
	}
	repo := New(ds, WithEnvironment(Environment{SMTP: mail}))

	settings := repo.GetPlatformSettings()
	settings.SMTP.Port = 2587
	if err := repo.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}
	if got := repo.GetPlatformSettings(); got != settings {
		t.Errorf("after another port: %+v, want %+v", got, settings)
	}
	var stored []byte
	if err := ds.DB.QueryRow("SELECT value FROM datastore WHERE key = ?", platformSettingsKey).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(stored), mailSecret) {
		t.Error("the password of the environment is in the database")
	}

	mail.Password = "a new secret"
	if got := New(ds, WithEnvironment(Environment{SMTP: mail})).GetPlatformSettings().SMTP; got.Password != mail.Password || got.Port != 2587 {
		t.Errorf("after a new password in the environment: %+v", got)
	}

	if New(ds, WithEnvironment(Environment{SMTP: mail})).LacksMailPassword() {
		t.Error("the password is said to be missing")
	}
	if !New(ds).LacksMailPassword() {
		t.Error("nothing says that the password is missing without the environment")
	}

	// It belongs to one server and goes to no other.
	mail.Host = "smtp.example.org"
	if got := New(ds, WithEnvironment(Environment{SMTP: mail})).GetPlatformSettings().SMTP; got.Host != "smtp.example.com" || got.Password != "" {
		t.Errorf("with another server in the environment: %+v", got)
	}
}
