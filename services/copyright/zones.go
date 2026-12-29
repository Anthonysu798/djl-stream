package copyright

import (
	_ "embed" // For the names of the time zones.
	"strings"
	"sync"
)

// timeZoneList has the names of the time zones of IANA, one in a line, as they are in
// lib/time/zoneinfo.zip of Go. time.LoadLocation alone also takes other files of the
// system, and paths that only lead to a zone.
//
//go:embed time_zones.txt
var timeZoneList string

var timeZones = sync.OnceValue(func() map[string]struct{} {
	names := map[string]struct{}{}
	for _, name := range strings.Fields(timeZoneList) {
		names[name] = struct{}{}
	}
	return names
})

func isTimeZone(name string) bool {
	_, found := timeZones()[name]
	return found
}
