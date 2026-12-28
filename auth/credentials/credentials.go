// Package credentials sets the admin password and stream key that a new server
// starts with.
package credentials

import (
	"crypto/rand"
	"fmt"
	"io"
	"strings"
	"sync"
	"unicode/utf8"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/utils"
)

// knownCredential was the first admin password and stream key of every server
// before they were made up for each one.
const knownCredential = "abc123"

// minPasswordLength also keeps knownCredential from being set again.
const minPasswordLength = 8

// ErrPasswordTooShort is why a password is refused. The admin shows it.
var ErrPasswordTooShort = fmt.Errorf("choose a password with at least %d characters", minPasswordLength)

// CheckPassword returns why somebody can't choose this admin password, or nil.
// -adminpassword takes any, for tests and development.
func CheckPassword(password string) error {
	if utf8.RuneCountInString(strings.TrimSpace(password)) < minPasswordLength {
		return ErrPasswordTooShort
	}
	return nil
}

const firstCredentials = `
------------------------------------------------------------
This is a new server. Save these now, they are shown once:

%s

You can change them in the admin, under Configure, Server.
------------------------------------------------------------

`

// CreateFirst gives a new server a stream key and, unless one was
// set with -adminpassword, an admin password. It does nothing for a server
// that has a password already.
//
// They are written to out and not to the log, which is kept in a file and
// shown in the admin. Only a hash of the password is stored.
func CreateFirst(configRepository configrepository.ConfigRepository, chosenPassword, temporaryStreamKey string, out io.Writer) error {
	if configRepository.GetAdminPassword() != "" {
		return nil
	}

	password, streamKey := rand.Text(), rand.Text()

	var lines []string
	if chosenPassword == "" {
		lines = append(lines, "  Admin password:  "+password+"   (sign in at /admin)")
	}
	if temporaryStreamKey == "" {
		lines = append(lines, "  Stream key:      "+streamKey)
	}
	// Shown before they are saved, so that a server never has a password that
	// nobody could see.
	if len(lines) > 0 {
		if _, err := fmt.Fprintf(out, firstCredentials, strings.Join(lines, "\n")); err != nil {
			return fmt.Errorf("unable to print them, set a password with -adminpassword: %w", err)
		}
	}

	comment := "Default stream key"
	if err := configRepository.SetStreamKeys([]models.StreamKey{{Key: &streamKey, Comment: &comment}}); err != nil {
		return err
	}
	if chosenPassword != "" {
		return nil
	}
	// Saved last, because having a password marks the server as set up.
	if err := configRepository.SetAdminPassword(password); err != nil {
		return err
	}
	log.Infoln("Made an admin password for this new server and printed it once. To set another one, start with -adminpassword.")
	return nil
}

// known remembers the answer for one password hash, because comparing is slow by
// design and the admin asks whenever it loads.
var known struct {
	sync.Mutex
	hash   string
	answer bool
}

// HasKnownPassword reports whether the admin password is still the one that
// every server started with.
func HasKnownPassword(configRepository configrepository.ConfigRepository) bool {
	hash := configRepository.GetAdminPassword()

	known.Lock()
	defer known.Unlock()
	if hash != known.hash {
		known.hash = hash
		known.answer = utils.CompareHash(hash, knownCredential) == nil
	}
	return known.answer
}

// WarnAboutKnown reminds the owner of an older server, at every
// start, that anyone can guess its first password or stream key.
func WarnAboutKnown(cfg *config.Config, configRepository configrepository.ConfigRepository) {
	if HasKnownPassword(configRepository) {
		log.Warnf("The admin password is still %q, which everyone knows. Change it in the admin under Configure, Server, or start once with -adminpassword.", knownCredential)
	}

	streamKeys := configRepository.GetStreamKeys()
	if cfg.TemporaryStreamKey != "" {
		streamKeys = []models.StreamKey{{Key: &cfg.TemporaryStreamKey}}
	}
	for _, streamKey := range streamKeys {
		if streamKey.Key != nil && *streamKey.Key == knownCredential {
			log.Warnf("The stream key %q is in use, which everyone knows. Replace it in the admin under Configure, Server, Stream keys.", knownCredential)
			return
		}
	}
}
