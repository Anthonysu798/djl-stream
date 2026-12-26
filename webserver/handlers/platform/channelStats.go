package platform

import (
	"math"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const (
	oneDay = 24 * time.Hour

	// longestBroadcast is how long before the first day a stream can have
	// started and still be found to have gone on into it.
	longestBroadcast = 2 * oneDay

	maxStatsBroadcasts = 100
)

// channelStats are the numbers of a channel for some UTC days, today included.
type channelStats struct {
	start time.Time
	now   time.Time
	days  int
}

func newChannelStats(now time.Time, days int) channelStats {
	now = now.UTC()
	return channelStats{start: now.Truncate(oneDay).AddDate(0, 0, 1-days), now: now, days: days}
}

// average is the mean of numbers that held for different times.
type average struct {
	total   float64
	seconds float64
}

func (a *average) add(value int, held time.Duration) {
	a.total += float64(value) * held.Seconds()
	a.seconds += held.Seconds()
}

func (a *average) rounded() int {
	if a.seconds == 0 {
		return 0
	}
	return int(math.Round(a.total / a.seconds))
}

// summarize works out everything but the number of followers. A stream over
// midnight counts for each day as long as it was on.
func (s channelStats) summarize(broadcasts []models.Broadcast, newFollowers map[string]int) generated.CreatorStats {
	answer := generated.CreatorStats{
		Followers: make([]generated.DayCount, 0, s.days),
		Viewers:   make([]generated.DayCount, 0, s.days),
	}
	var overall average
	perDay := make([]average, s.days)
	shown := []models.Broadcast{}
	for _, broadcast := range broadcasts {
		end := s.now
		if broadcast.EndedAt != nil {
			end = *broadcast.EndedAt
		}
		if end.Before(s.start) {
			continue
		}
		shown = append(shown, broadcast)
		answer.PeakViewers = max(answer.PeakViewers, broadcast.PeakViewers)
		overall.add(broadcast.AverageViewers, overlap(broadcast.StartedAt, end, s.start, s.now))
		for i := range perDay {
			midnight := s.start.AddDate(0, 0, i)
			perDay[i].add(broadcast.AverageViewers, overlap(broadcast.StartedAt, end, midnight, midnight.Add(oneDay)))
		}
	}

	for i := range perDay {
		date := s.start.AddDate(0, 0, i).Format(time.DateOnly)
		answer.Followers = append(answer.Followers, generated.DayCount{Day: date, Count: newFollowers[date]})
		answer.Viewers = append(answer.Viewers, generated.DayCount{Day: date, Count: perDay[i].rounded()})
		answer.NewFollowers += newFollowers[date]
	}
	answer.MinutesLive = int(overall.seconds / time.Minute.Seconds())
	answer.AverageViewers = overall.rounded()
	answer.Broadcasts = toBroadcasts(shown[:min(len(shown), maxStatsBroadcasts)])
	return answer
}

// overlap returns how long two periods have in common.
func overlap(start, end, from, to time.Time) time.Duration {
	if start.Before(from) {
		start = from
	}
	if end.After(to) {
		end = to
	}
	return max(0, end.Sub(start))
}
