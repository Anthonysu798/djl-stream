package transcoder

import (
	"fmt"
	"testing"
	"time"

	logtest "github.com/sirupsen/logrus/hooks/test"

	"github.com/Anthonysu798/djl-stream/config"
)

func TestBrokenVideoDoesNotFillTheLog(t *testing.T) {
	logged := logtest.NewGlobal()
	defer logged.Reset()
	transcoder := &Transcoder{cfg: &config.Config{}}
	complain := func(times int) {
		for i := range times {
			transcoder.handleTranscoderMessage(fmt.Sprint("error while decoding picture ", i))
		}
	}
	complain(5000)
	if got := len(logged.AllEntries()); got != maxLoggedPerPeriod+1 {
		t.Errorf("%d entries", got)
	}
	transcoder.logPeriod = transcoder.logPeriod.Add(-2 * time.Minute)
	complain(1)
	if got := len(logged.AllEntries()); got != maxLoggedPerPeriod+2 {
		t.Errorf("%d entries after a while", got)
	}
}
