package safety

import (
	"fmt"
	"net/mail"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
)

const (
	// alarmPause is the time between two emails about urgent reports.
	alarmPause = 10 * time.Minute
	// noticePause is the time between two emails about copyright notices, which
	// have to be handled soon but not at once.
	noticePause = time.Hour
)

// UrgentReport tells the operator by email that there is a report that can't wait.
// There is one email in 10 minutes at most: what comes in between is announced
// together at the end of that time. Nobody waits for it.
func (s *Service) UrgentReport() {
	s.ring(&s.alarm, s.sendAlarm)
}

// NewCopyrightNotice tells the operator by email that somebody sent a copyright
// notice, once an hour at most.
func (s *Service) NewCopyrightNotice() {
	s.ring(&s.notices, s.sendNoticeAlarm)
}

// ring sends an email now, or when the pause after the one before is over.
func (s *Service) ring(a *alarm, send func()) {
	if s.alarmTo() == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopped || a.next != nil {
		return
	}
	wait := time.Duration(0)
	if !a.last.IsZero() {
		wait = max(0, a.pause-s.now().Sub(a.last))
	}
	a.next = time.AfterFunc(wait, func() {
		a.mu.Lock()
		a.last = s.now()
		a.next = nil
		a.mu.Unlock()
		send()
	})
}

// alarmTo returns where the operator gets email, or nothing. The contact of the
// operator can also be a web page.
func (s *Service) alarmTo() string {
	if !s.mailer.Enabled() {
		return ""
	}
	contact := strings.TrimSpace(s.configRepository.GetPlatformSettings().Operator.Contact)
	if address, err := mail.ParseAddress(contact); err != nil || address.Address != contact {
		return ""
	}
	return contact
}

// sendAlarm says that there is something to see and not what: an email passes
// through many hands.
func (s *Service) sendAlarm() {
	to := s.alarmTo()
	if to == "" {
		return
	}
	where := s.adminPage("Reports", "/admin/platform/reports/")
	site := configrepository.PublicName(s.configRepository)
	err := s.mailer.Send(to, "An urgent report on "+site, fmt.Sprintf(`Hello,

somebody on %s reported a child in danger, or intimate images that are shared without consent. Please look at it now.

%s

While there are more of these reports, you get an email every 10 minutes at most.
`, site, where))
	if err != nil {
		log.Errorln("unable to send an email about an urgent report:", err)
	}
}

func (s *Service) sendNoticeAlarm() {
	to := s.alarmTo()
	if to == "" {
		return
	}
	site := configrepository.PublicName(s.configRepository)
	err := s.mailer.Send(to, "A copyright notice on "+site, fmt.Sprintf(`Hello,

somebody sent a copyright notice about a channel on %s. Please read it soon and forward it, or say why you can't: Canadian law asks for that as soon as it is possible.

%s

While there are more of these notices, you get an email every hour at most.
`, site, s.adminPage("Copyright notices", "/admin/platform/copyright/")))
	if err != nil {
		log.Errorln("unable to send an email about a copyright notice:", err)
	}
}

// adminPage says where the operator finds something.
func (s *Service) adminPage(name, path string) string {
	if server := strings.TrimSuffix(s.configRepository.GetServerURL(), "/"); server != "" {
		return "Open " + server + path
	}
	return "Open the admin of your site and choose " + name + "."
}
