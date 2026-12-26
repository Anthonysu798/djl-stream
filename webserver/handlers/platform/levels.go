package platform

import (
	"errors"
	"net/http"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/levels"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const codeAlreadyClaimed = "already_claimed"

// GetLevel answers GET /account/level.
func (h *Handler) GetLevel(w http.ResponseWriter, r *http.Request) {
	h.answerWithLevel(w, r, h.Levels.Details)
}

// ClaimDailyReward answers POST /account/level/claim.
func (h *Handler) ClaimDailyReward(w http.ResponseWriter, r *http.Request) {
	h.answerWithLevel(w, r, h.Levels.ClaimDaily)
}

func (h *Handler) answerWithLevel(w http.ResponseWriter, r *http.Request, get func(accountID string) (levels.Details, error)) {
	account := h.requireAccount(w, r)
	if account == nil {
		return
	}
	details, err := get(account.ID)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, toLevelDetails(details))
	case errors.Is(err, levels.ErrAlreadyClaimed):
		writeError(w, http.StatusConflict, codeAlreadyClaimed, "You have claimed the reward of today. Come back tomorrow.", "")
	default:
		writeInternalError(w, err)
	}
}

func toLevelDetails(details levels.Details) generated.LevelDetails {
	answer := generated.LevelDetails{
		Summary:       toLevelSummary(details.Summary),
		LongestStreak: details.LongestStreak,
		Today:         make([]generated.XpSource, 0, len(details.Today)),
		ClaimedDays:   details.ClaimedDays,
	}
	for _, earned := range details.Today {
		answer.Today = append(answer.Today, generated.XpSource{
			Source: generated.XpSourceSource(earned.Source),
			Xp:     earned.XP,
			Limit:  earned.Limit,
		})
	}
	if answer.ClaimedDays == nil {
		answer.ClaimedDays = []string{}
	}
	return answer
}

func toLevelSummary(summary models.LevelSummary) generated.LevelSummary {
	return generated.LevelSummary{
		Level:        summary.Level,
		Xp:           summary.XP,
		LevelStartXp: summary.LevelStartXP,
		NextLevelXp:  summary.NextLevelXP,
		StreakDays:   summary.StreakDays,
		CanClaim:     summary.CanClaim,
		NextReward:   summary.NextReward,
	}
}
