package safety

import (
	"fmt"
	"net/mail"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
)

// alarmPause is the time between two emails about urgent reports.
const alarmPause = 10 * time.Minute

// UrgentReport tells the operator by email that there is a report that can't wait.
// There is one email in 10 minutes at most: what comes in between is announced
// together at the end of that time. Nobody waits for it.
func (s *Service) UrgentReport() {
	if s.alarmTo() == "" {
		return
	}
	a := &s.alarm
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopped || a.next != nil {
		return
	}
	wait := time.Duration(0)
	if !a.last.IsZero() {
		wait = max(0, a.pause-s.now().Sub(a.last))
	}
	a.next = time.AfterFunc(wait, s.sendAlarm)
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
	s.alarm.mu.Lock()
	s.alarm.last = s.now()
	s.alarm.next = nil
	s.alarm.mu.Unlock()

	to := s.alarmTo()
	if to == "" {
		return
	}
	where := "Open the admin of your site and choose Reports."
	if server := strings.TrimSuffix(s.configRepository.GetServerURL(), "/"); server != "" {
		where = "Open " + server + "/admin/platform/reports/"
	}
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
