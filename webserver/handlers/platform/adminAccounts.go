package platform

import (
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const (
	accountsPerPage    = 50
	maxAccountsPerPage = 200

	mostLiveChannels = 1000
	maxSettingLength = 300

	// maxHiddenAtOnce is how many of the latest messages of somebody are taken off
	// the screens. Nobody has older ones open.
	maxHiddenAtOnce = 500

	fieldStreamServer   = "streamServerUrl"
	fieldContact        = "operator.contact"
	fieldPrivacyPerson  = "operator.privacyPerson"
	fieldPrivacyContact = "operator.privacyContact"
)

// GetPlatformSettings answers GET /admin/platform/settings.
func (h *Handler) GetPlatformSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, toPlatformSettings(h.ConfigRepository.GetPlatformSettings()))
}

// UpdatePlatformSettings answers PUT /admin/platform/settings.
func (h *Handler) UpdatePlatformSettings(w http.ResponseWriter, r *http.Request) {
	var request generated.UpdatePlatformSettingsJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	if field, message := invalidSetting(request); field != "" {
		writeError(w, http.StatusBadRequest, codeInvalid, message, field)
		return
	}

	before := h.ConfigRepository.GetPlatformSettings()
	settings := models.PlatformSettings{
		SignupsOpen:     request.SignupsOpen,
		MaxLiveChannels: request.MaxLiveChannels,
		StreamServerURL: request.StreamServerUrl,
		SMTP:            toSMTPSettings(request),
		Operator: models.PlatformOperator{
			Name:           strings.TrimSpace(request.Operator.Name),
			Address:        strings.TrimSpace(request.Operator.Address),
			Contact:        strings.TrimSpace(request.Operator.Contact),
			Law:            strings.TrimSpace(request.Operator.Law),
			PrivacyPerson:  strings.TrimSpace(request.Operator.PrivacyPerson),
			PrivacyContact: strings.TrimSpace(request.Operator.PrivacyContact),
		},
	}
	switch {
	case request.SmtpPassword != nil:
		settings.SMTP.Password = *request.SmtpPassword
	case request.SmtpHost == before.SMTP.Host:
		settings.SMTP.Password = before.SMTP.Password
	default:
		// It belongs to the server before. Whoever enters another one must not
		// get to see it there.
	}
	if err := h.ConfigRepository.SetPlatformSettings(settings); err != nil {
		writeInternalError(w, err)
		return
	}
	// Without a mail server of its own the site has the one of the environment.
	after := h.ConfigRepository.GetPlatformSettings()
	if changed := changedSettings(before, after); len(changed) > 0 {
		h.noteAction(r, models.ActionSettingsChanged, "", strings.Join(changed, ", "))
	}
	writeJSON(w, http.StatusOK, toPlatformSettings(after))
}

// toSMTPSettings leaves the password out, because it depends on the one before.
func toSMTPSettings(request generated.PlatformSettings) models.SMTPSettings {
	return models.SMTPSettings{
		Host:     request.SmtpHost,
		Port:     request.SmtpPort,
		Username: request.SmtpUsername,
		From:     request.SmtpFrom,
		Security: models.SMTPSecurity(request.SmtpSecurity),
	}
}

func toPlatformSettings(settings models.PlatformSettings) generated.PlatformSettings {
	return generated.PlatformSettings{
		SignupsOpen:     settings.SignupsOpen,
		MaxLiveChannels: settings.MaxLiveChannels,
		StreamServerUrl: settings.StreamServerURL,
		SmtpHost:        settings.SMTP.Host,
		SmtpPort:        settings.SMTP.Port,
		SmtpUsername:    settings.SMTP.Username,
		SmtpPasswordSet: settings.SMTP.Password != "",
		SmtpFrom:        settings.SMTP.From,
		SmtpSecurity:    generated.PlatformSettingsSmtpSecurity(settings.SMTP.Security),
		Operator:        toOperator(settings.Operator),
	}
}

func toOperator(operator models.PlatformOperator) generated.PlatformOperator {
	return generated.PlatformOperator{
		Name:           operator.Name,
		Address:        operator.Address,
		Contact:        operator.Contact,
		Law:            operator.Law,
		PrivacyPerson:  operator.PrivacyPerson,
		PrivacyContact: operator.PrivacyContact,
	}
}

// invalidSetting returns the first field that can't be saved, and why.
func invalidSetting(request generated.PlatformSettings) (field, message string) {
	for name, value := range map[string]string{
		fieldStreamServer:   request.StreamServerUrl,
		"smtpHost":          request.SmtpHost,
		"smtpUsername":      request.SmtpUsername,
		"smtpPassword":      valueOf(request.SmtpPassword),
		"smtpFrom":          request.SmtpFrom,
		"operator.name":     request.Operator.Name,
		"operator.address":  request.Operator.Address,
		fieldContact:        request.Operator.Contact,
		"operator.law":      request.Operator.Law,
		fieldPrivacyPerson:  request.Operator.PrivacyPerson,
		fieldPrivacyContact: request.Operator.PrivacyContact,
	} {
		if len(value) > maxSettingLength || strings.ContainsFunc(value, isControl) {
			return name, "This is too long, or has characters that don't belong there."
		}
	}
	if request.MaxLiveChannels < 0 || request.MaxLiveChannels > mostLiveChannels {
		return "maxLiveChannels", "Choose a number from 0 to 1000."
	}
	if request.StreamServerUrl != "" {
		address, err := url.Parse(request.StreamServerUrl)
		if err != nil || (address.Scheme != "rtmp" && address.Scheme != "rtmps") || address.Host == "" {
			return fieldStreamServer, "The address has to begin with rtmp:// or rtmps://."
		}
	}
	for field, contact := range map[string]string{
		fieldContact:        request.Operator.Contact,
		fieldPrivacyContact: request.Operator.PrivacyContact,
	} {
		if contact = strings.TrimSpace(contact); contact != "" && !isContact(contact) {
			return field, "Enter an email address or an address that begins with https://."
		}
	}
	if field, message := toSMTPSettings(request).Invalid(); field != "" {
		return "smtp" + field, message
	}
	return "", ""
}

// isContact reports whether the legal pages can link to a contact.
func isContact(contact string) bool {
	if page, err := url.Parse(contact); err == nil && page.Scheme == "https" && page.Host != "" {
		return true
	}
	address, err := mail.ParseAddress(contact)
	return err == nil && address.Address == contact
}

func isControl(r rune) bool {
	return r < ' ' || r == 0x7f
}

// SendTestEmail answers POST /admin/platform/settings/testemail.
func (h *Handler) SendTestEmail(w http.ResponseWriter, r *http.Request) {
	var request generated.SendTestEmailJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	err := h.Mailer.Send(strings.TrimSpace(request.To), "Test from DJL Stream", "This server can send email.\n")
	switch {
	case err == nil:
		writeDone(w)
	case errors.Is(err, mailer.ErrNotConfigured):
		writeError(w, http.StatusBadRequest, codeForbidden, "Enter an SMTP server and a sender first.", "")
	case errors.Is(err, mailer.ErrAddress):
		writeError(w, http.StatusBadRequest, "email_invalid", "This is not an email address.", "to")
	default:
		writeEmailFailed(w, err)
	}
}

// writeEmailFailed answers a test. The admin needs to know what the SMTP server
// said.
func writeEmailFailed(w http.ResponseWriter, err error) {
	writeError(w, http.StatusBadRequest, "email_failed", "The email could not be sent: "+err.Error(), "")
}

// GetPlatformAccounts answers GET /admin/platform/accounts.
func (h *Handler) GetPlatformAccounts(w http.ResponseWriter, r *http.Request, params generated.GetPlatformAccountsParams) {
	offset, limit := pageOf(params.Offset, params.Limit, accountsPerPage, maxAccountsPerPage)
	search := strings.TrimSpace(valueOf(params.Q))
	state := ""
	if params.State != nil {
		state = string(*params.State)
	}

	var listed []accountrepository.Listed
	var total int
	var err error
	switch {
	case params.Id != nil:
		listed, total, err = h.oneAccount(*params.Id)
	case state == "live":
		listed, total, err = h.liveAccounts(search, offset, limit)
	default:
		listed, total, err = h.Accounts.List(accountrepository.Filter{
			Search: search, OnlySuspended: state == "suspended", Offset: offset, Limit: limit,
		})
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}

	answer := generated.AdminAccountList{Total: total, Accounts: make([]generated.AdminAccount, 0, len(listed))}
	for i := range listed {
		answer.Accounts = append(answer.Accounts, h.toAdminAccount(&listed[i]))
	}
	writeJSON(w, http.StatusOK, answer)
}

// oneAccount is a list with one account, or an empty one when it is gone.
func (h *Handler) oneAccount(id string) ([]accountrepository.Listed, int, error) {
	channelID, err := h.Accounts.ChannelID(id)
	if errors.Is(err, models.ErrAccountNotFound) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	listed, err := h.Accounts.OfChannels([]string{channelID})
	return listed, len(listed), err
}

// liveAccounts is a page of the accounts that stream right now. There are never
// many, so they are searched here.
func (h *Handler) liveAccounts(search string, offset, limit int) ([]accountrepository.Listed, int, error) {
	live := h.Broadcasts.Live()
	channelIDs := make([]string, 0, len(live))
	for _, channel := range live {
		channelIDs = append(channelIDs, channel.ChannelID)
	}
	all, err := h.Accounts.OfChannels(channelIDs)
	if err != nil {
		return nil, 0, err
	}

	search = strings.ToLower(search)
	found := make([]accountrepository.Listed, 0, len(all))
	for _, listed := range all {
		if strings.Contains(strings.ToLower(listed.Account.Username+"\n"+listed.Account.Email), search) {
			found = append(found, listed)
		}
	}
	start := min(offset, len(found))
	return found[start:min(start+limit, len(found))], len(found), nil
}

func (h *Handler) toAdminAccount(listed *accountrepository.Listed) generated.AdminAccount {
	account := &listed.Account
	_, isLive := h.Broadcasts.LiveChannel(listed.ChannelID)
	avatar := mediaURL("avatars", account.Avatar)
	if account.SuspendedAt != nil {
		// It is not served while they are.
		avatar = nil
	}
	return generated.AdminAccount{
		Id:              account.ID,
		Username:        account.Username,
		Email:           account.Email,
		EmailVerified:   h.Accounts.EmailVerified(account),
		AvatarUrl:       avatar,
		CreatedAt:       account.CreatedAt,
		LastSeenAt:      listed.LastSeenAt,
		FollowerCount:   listed.FollowerCount,
		IsLive:          isLive,
		SuspendedAt:     account.SuspendedAt,
		SuspendedReason: account.SuspendedReason,
	}
}

// SuspendAccount answers POST /admin/platform/accounts/{accountId}/suspend.
func (h *Handler) SuspendAccount(w http.ResponseWriter, r *http.Request, accountId string) {
	var request generated.SuspendAccountJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	account, err := h.Accounts.AccountByID(accountId)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	channelID, err := h.Accounts.ChannelID(account.ID)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	if err := h.Accounts.Suspend(account, request.Reason); err != nil {
		writeAccountError(w, err)
		return
	}
	// Only now, as the software that sends the stream connects again at once.
	h.leaveTheAir(channelID, account)
	// The lists of messages leave them out from now on.
	ids, err := h.ChatMessageRepository.GetMessageIdsForUserID(account.UserID)
	if err == nil && len(ids) > 0 {
		err = h.Chat.HideFromScreens(ids[max(0, len(ids)-maxHiddenAtOnce):])
	}
	if err != nil {
		log.Errorln("unable to hide the messages of a suspended account:", err)
	}
	h.noteAction(r, models.ActionSuspended, account.Username, request.Reason)
	writeDone(w)
}

// DeletePlatformAccount answers DELETE /admin/platform/accounts/{accountId}. It
// is for people who ask for it but can't sign in, for example because they are
// suspended.
func (h *Handler) DeletePlatformAccount(w http.ResponseWriter, r *http.Request, accountId string) {
	account, err := h.Accounts.AccountByID(accountId)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	channelID, err := h.Accounts.ChannelID(account.ID)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	if err := h.Accounts.Remove(account); err != nil {
		writeAccountError(w, err)
		return
	}
	h.leaveTheAir(channelID, account)
	h.noteAction(r, models.ActionDeleted, account.Username, "")
	writeDone(w)
}

// RestoreAccount answers DELETE /admin/platform/accounts/{accountId}/suspend.
func (h *Handler) RestoreAccount(w http.ResponseWriter, r *http.Request, accountId string) {
	account, err := h.Accounts.AccountByID(accountId)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	if err := h.Accounts.Restore(account.ID); err != nil {
		writeAccountError(w, err)
		return
	}
	h.noteAction(r, models.ActionRestored, account.Username, "")
	writeDone(w)
}
