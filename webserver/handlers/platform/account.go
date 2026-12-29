package platform

import (
	"errors"
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// GetAccountSession answers GET /account/session.
func (h *Handler) GetAccountSession(w http.ResponseWriter, r *http.Request) {
	account, session := h.Accounts.Renew(w, r)
	if account == nil {
		writeJSON(w, http.StatusOK, generated.PlatformSession{})
		return
	}
	h.writeSession(w, http.StatusOK, account, session)
}

// GetProofChallenge answers GET /account/challenge.
func (h *Handler) GetProofChallenge(w http.ResponseWriter, r *http.Request) {
	if !h.Accounts.MayAsk(r) {
		writeAccountError(w, accounts.ErrTooManyAttempts)
		return
	}
	challenge, err := h.Guard.NewChallenge()
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, generated.ProofChallenge{
		Salt:      challenge.Salt,
		Challenge: challenge.Challenge,
		MaxNumber: challenge.MaxNumber,
		Signature: challenge.Signature,
	})
}

// GetUsernameAvailability answers GET /account/availability.
func (h *Handler) GetUsernameAvailability(w http.ResponseWriter, r *http.Request, params generated.GetUsernameAvailabilityParams) {
	if !h.Accounts.MayAsk(r) {
		writeAccountError(w, accounts.ErrTooManyAttempts)
		return
	}

	var answer struct {
		Available bool                                                     `json:"available"`
		Code      generated.GetUsernameAvailability200JSONResponseBodyCode `json:"code,omitempty"`
	}
	switch err := h.Accounts.CheckUsername(params.Username); {
	case err == nil:
		answer.Available = true
	case errors.Is(err, accounts.ErrUsernameInvalid):
		answer.Code = generated.Invalid
	case errors.Is(err, accounts.ErrUsernameReserved):
		answer.Code = generated.Reserved
	case errors.Is(err, accounts.ErrUsernameTaken):
		answer.Code = generated.Taken
	default:
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, answer)
}

// SignUp answers POST /account/signup.
func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	var request generated.SignUpJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	signedIn, err := h.Accounts.SignUp(r, accounts.SignUp{
		Username:    request.Username,
		Email:       request.Email,
		Password:    request.Password,
		Language:    valueOf(request.Language),
		AcceptTerms: request.AcceptTerms,
		Website:     valueOf(request.Website),
		Proof:       toSolution(request.Proof),
	})
	h.answerSignedIn(w, r, http.StatusCreated, signedIn, err)
}

// SignIn answers POST /account/signin.
func (h *Handler) SignIn(w http.ResponseWriter, r *http.Request) {
	var request generated.SignInJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	var proof *botguard.Solution
	if request.Proof != nil {
		solution := toSolution(*request.Proof)
		proof = &solution
	}
	signedIn, err := h.Accounts.SignIn(r, request.Login, request.Password, proof)
	h.answerSignedIn(w, r, http.StatusOK, signedIn, err)
}

// SignOut answers POST /account/signout.
func (h *Handler) SignOut(w http.ResponseWriter, r *http.Request) {
	h.Accounts.SignOut(w, r)
	writeDone(w)
}

// VerifyEmail answers POST /account/verify.
func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	account, session := h.requireSession(w, r)
	if account == nil {
		return
	}
	var request generated.VerifyEmailJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	account, err := h.Accounts.VerifyEmail(account, request.Code)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	// Nobody should have to wait to chat after this.
	h.Chat.PersonChanged(account.UserID)
	h.writeSession(w, http.StatusOK, account, session)
}

// ResendVerification answers POST /account/verify/resend.
func (h *Handler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	if account := h.requireAccount(w, r); account != nil {
		answerAccountDone(w, h.Accounts.ResendVerification(account))
	}
}

// ForgotPassword answers POST /account/password/forgot.
func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var request generated.ForgotPasswordJSONRequestBody
	if decode(w, r, &request) {
		answerAccountDone(w, h.Accounts.ForgotPassword(r, request.Email, toSolution(request.Proof)))
	}
}

// ResetPassword answers POST /account/password/reset.
func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var request generated.ResetPasswordJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	signedIn, err := h.Accounts.ResetPassword(r, request.Email, request.Code, request.Password)
	if err == nil {
		h.Chat.DisconnectUser(signedIn.Account.UserID)
	}
	h.answerSignedIn(w, r, http.StatusOK, signedIn, err)
}

// ChangePassword answers PUT /account/password.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	account := h.requireAccount(w, r)
	if account == nil {
		return
	}
	var request generated.ChangePasswordJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	signedIn, err := h.Accounts.ChangePassword(r, account, request.Current, request.Password)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	h.Chat.DisconnectUser(account.UserID)
	signedIn.SetCookies(w, r)
	writeDone(w)
}

// ChangeEmail answers PUT /account/email.
func (h *Handler) ChangeEmail(w http.ResponseWriter, r *http.Request) {
	account := h.requireAccount(w, r)
	if account == nil {
		return
	}
	var request generated.ChangeEmailJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	account, err := h.Accounts.ChangeEmail(r, account, request.Password, request.Email)
	h.answerAccount(w, account, err)
}

// UpdateProfile answers PUT /account/profile.
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	account := h.requireAccount(w, r)
	if account == nil {
		return
	}
	var request generated.UpdateProfileJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	links := make([]models.SocialHandle, 0, len(request.Links))
	for _, link := range request.Links {
		links = append(links, models.SocialHandle{Platform: link.Platform, URL: link.Url})
	}
	account, err := h.Accounts.UpdateProfile(account, request.Bio, links)
	h.answerAccount(w, account, err)
}

// UpdatePreferences answers PUT /account/preferences.
func (h *Handler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	account := h.requireAccount(w, r)
	if account == nil {
		return
	}
	var request generated.UpdatePreferencesJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	account, err := h.Accounts.UpdatePreferences(account, request.Language, (*string)(request.Theme))
	h.answerAccount(w, account, err)
}

// GetAccountSessions answers GET /account/sessions.
func (h *Handler) GetAccountSessions(w http.ResponseWriter, r *http.Request) {
	account, current := h.requireSession(w, r)
	if account == nil {
		return
	}
	sessions, err := h.Accounts.Sessions(account)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSessions(sessions, current))
}

func toSessions(sessions []models.AccountSession, current *models.AccountSession) []generated.AccountSession {
	answer := make([]generated.AccountSession, 0, len(sessions))
	for _, session := range sessions {
		answer = append(answer, generated.AccountSession{
			Id:         session.ID,
			Current:    session.ID == current.ID,
			CreatedAt:  session.CreatedAt,
			LastSeenAt: session.LastSeenAt,
			IpAddress:  session.IPAddress,
			UserAgent:  session.UserAgent,
		})
	}
	return answer
}

// EndOtherSessions answers DELETE /account/sessions.
func (h *Handler) EndOtherSessions(w http.ResponseWriter, r *http.Request) {
	account, current := h.requireSession(w, r)
	if account == nil {
		return
	}
	answerAccountDone(w, h.Accounts.EndOtherSessions(account, current))
}

// requireSession is requireAccount for a request that is about the sessions.
func (h *Handler) requireSession(w http.ResponseWriter, r *http.Request) (*models.Account, *models.AccountSession) {
	account, session := h.Accounts.Authenticate(r)
	if account == nil {
		writeError(w, http.StatusUnauthorized, codeSignedOut, "You have to sign in first.", "")
	}
	return account, session
}

// EndAccountSession answers DELETE /account/sessions/{sessionId}.
func (h *Handler) EndAccountSession(w http.ResponseWriter, r *http.Request, sessionId string) {
	if account := h.requireAccount(w, r); account != nil {
		answerAccountDone(w, h.Accounts.EndSession(account, sessionId))
	}
}

// DeleteAccount answers POST /account/delete.
func (h *Handler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	account := h.requireAccount(w, r)
	if account == nil {
		return
	}
	var request generated.DeleteAccountJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	channelID, err := h.Accounts.ChannelID(account.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if err := h.Accounts.Delete(r, account, request.Password); err != nil {
		writeAccountError(w, err)
		return
	}
	// Only now, as the software that sends the stream connects again at once,
	// and finds no channel anymore.
	h.leaveTheAir(channelID, account)
	h.Accounts.SignOut(w, r)
	writeDone(w)
}

// leaveTheAir ends the stream of an account and its connections to any chat.
func (h *Handler) leaveTheAir(channelID string, account *models.Account) {
	h.Broadcasts.End(channelID)
	h.Chat.DisconnectUser(account.UserID)
	h.Chat.RoomChanged(channelID)
}

// answerSignedIn answers with a new session, or with the reason for none.
func (h *Handler) answerSignedIn(w http.ResponseWriter, r *http.Request, status int, signedIn *accounts.SignedIn, err error) {
	if err != nil {
		writeAccountError(w, err)
		return
	}
	signedIn.SetCookies(w, r)
	h.writeSession(w, status, signedIn.Account, signedIn.Session)
}

// writeSession answers with what the interface has to know about the person who
// is signed in.
func (h *Handler) writeSession(w http.ResponseWriter, status int, account *models.Account, current *models.AccountSession) {
	answer := h.toAccount(account)
	session := generated.PlatformSession{Account: &answer}

	token, err := h.Accounts.ChatAccessToken(account, current)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	session.ChatAccessToken = &token

	if summary, err := h.Levels.Summary(account.ID); err != nil {
		log.Errorln("unable to read a level:", err)
	} else {
		level := toLevelSummary(summary)
		session.Level = &level
	}

	if channelID, err := h.Accounts.ChannelID(account.ID); err != nil {
		log.Errorln("unable to look up a channel:", err)
	} else {
		_, session.IsLive = h.Broadcasts.LiveChannel(channelID)
	}
	writeJSON(w, status, session)
}

// answerAccount answers with an account after a change, or with the reason for
// none.
func (h *Handler) answerAccount(w http.ResponseWriter, account *models.Account, err error) {
	if err != nil {
		writeAccountError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.toAccount(account))
}

func (h *Handler) toAccount(account *models.Account) generated.PlatformAccount {
	var pendingEmail *string
	if pending := h.Accounts.PendingEmail(account); pending != "" {
		pendingEmail = &pending
	}
	var confirmBy *time.Time
	if !h.Accounts.EmailVerified(account) {
		confirmBy = account.ConfirmBy
	}
	return generated.PlatformAccount{
		PendingEmail:  pendingEmail,
		ConfirmBy:     confirmBy,
		Id:            account.ID,
		Username:      account.Username,
		Email:         account.Email,
		EmailVerified: h.Accounts.EmailVerified(account),
		Bio:           account.Bio,
		Links:         toSocialLinks(account.Links),
		AvatarUrl:     mediaURL("avatars", account.Avatar),
		BannerUrl:     mediaURL("banners", account.Banner),
		Language:      account.Language,
		Theme:         account.Theme,
		CreatedAt:     account.CreatedAt,
	}
}

func answerAccountDone(w http.ResponseWriter, err error) {
	if err != nil {
		writeAccountError(w, err)
		return
	}
	writeDone(w)
}

// writeAccountError answers a request that the accounts refused.
func writeAccountError(w http.ResponseWriter, err error) {
	var problem *accounts.Problem
	if errors.As(err, &problem) {
		writeError(w, statusOf(problem), problem.Code, problem.Message, problem.Field)
		return
	}
	if errors.Is(err, models.ErrAccountNotFound) {
		writeError(w, http.StatusNotFound, codeNotFound, "There is no such account.", "")
		return
	}
	writeInternalError(w, err)
}

func statusOf(problem *accounts.Problem) int {
	switch problem.Code {
	case "wrong_password", "wrong_credentials":
		return http.StatusUnauthorized
	case "signups_closed", "blocked", "proof_required", "proof_invalid", "suspended", codeForbidden:
		return http.StatusForbidden
	case codeNotFound:
		return http.StatusNotFound
	case "username_taken", "email_taken":
		return http.StatusConflict
	case "too_large":
		return http.StatusRequestEntityTooLarge
	case codeTooMany:
		return http.StatusTooManyRequests
	}
	return http.StatusBadRequest
}

func toSolution(proof generated.ProofSolution) botguard.Solution {
	return botguard.Solution{Salt: proof.Salt, Challenge: proof.Challenge, Number: proof.Number, Signature: proof.Signature}
}

// valueOf reads what a request may leave out.
func valueOf(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}
