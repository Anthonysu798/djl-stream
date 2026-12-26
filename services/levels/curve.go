package levels

import (
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/levelrepository"
)

// MaxLevel is the highest level.
const MaxLevel = 100

// startOf returns the experience at which a level starts.
func startOf(level int) int {
	return 50 * level * (level - 1)
}

// ForXP returns the level that somebody with this experience has.
func ForXP(xp int) int {
	level := 1
	for level < MaxLevel && startOf(level+1) <= xp {
		level++
	}
	return level
}

func summarize(level levelrepository.Level, now time.Time) models.LevelSummary {
	reached := ForXP(level.XP)
	streak := runningStreak(level, now)
	return models.LevelSummary{
		Level:        reached,
		XP:           level.XP,
		LevelStartXP: startOf(reached),
		NextLevelXP:  startOf(min(reached+1, MaxLevel)),
		StreakDays:   streak,
		CanClaim:     level.LastClaimDay < now.Format(dayFormat),
		// The streak includes today once it is claimed, so this is the reward
		// of today before that and of tomorrow after it.
		NextReward: dailyReward(streak + 1),
	}
}

// runningStreak returns the streak that a claim now would add a day to, or that
// today already belongs to.
func runningStreak(level levelrepository.Level, now time.Time) int {
	if level.LastClaimDay < now.AddDate(0, 0, -1).Format(dayFormat) {
		return 0
	}
	return level.StreakDays
}

// dailyReward returns the experience for claiming on the nth day in a row.
func dailyReward(streak int) int {
	return dailyXP + streakXP*min(streak, maxStreakBonus)
}

func firstDayShown(now time.Time) string {
	return now.AddDate(0, 0, 1-claimedDaysShown).Format(dayFormat)
}
