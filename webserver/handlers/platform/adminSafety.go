package platform

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/safety"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const (
	recordsPerPage = 25
	actionsPerPage = 50
	maxPerPage     = 200
)

// noteAction writes down what the operator did. target is a username, or what was
// blocked.
func (h *Handler) noteAction(r *http.Request, action models.AdminActionKind, target, note string) {
	h.Safety.Note(models.AdminAction{Action: action, Target: target, Note: note, IPAddress: utils.GetIPAddressFromRequest(r)})
}

// GetAdminActions answers GET /admin/platform/actions.
func (h *Handler) GetAdminActions(w http.ResponseWriter, _ *http.Request, params generated.GetAdminActionsParams) {
	offset, limit := pageOf(params.Offset, params.Limit, actionsPerPage, maxPerPage)
	actions, total, err := h.Safety.Actions(offset, limit)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	answer := generated.AdminActionList{Total: total, Actions: make([]generated.AdminAction, 0, len(actions))}
	for _, action := range actions {
		answer.Actions = append(answer.Actions, generated.AdminAction{
			Id:        action.ID,
			CreatedAt: action.CreatedAt,
			Action:    string(action.Action),
			Target:    action.Target,
			Note:      action.Note,
			IpAddress: action.IPAddress,
		})
	}
	writeJSON(w, http.StatusOK, answer)
}

// EndPlatformStream answers POST /admin/platform/accounts/{accountId}/stream/end.
// The software of the creator can't bring the stream back by itself, just as when
// they end it here.
func (h *Handler) EndPlatformStream(w http.ResponseWriter, r *http.Request, accountId string) {
	channel, err := h.Channels.ChannelByAccountID(accountId)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	if !h.Broadcasts.End(channel.ID) {
		writeError(w, http.StatusConflict, "not_live", "There is no stream to end.", "")
		return
	}
	h.noteAction(r, models.ActionStreamEnded, channel.Handle, "")
	writeDone(w)
}

// ClearPlatformProfile answers DELETE /admin/platform/accounts/{accountId}/profile.
func (h *Handler) ClearPlatformProfile(w http.ResponseWriter, r *http.Request, accountId string) {
	channel, err := h.Channels.ChannelByAccountID(accountId)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	account, err := h.Accounts.ClearProfile(accountId)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	h.Channels.ProfileCleared()
	// The rules of the chat and the name in the server's own chat were texts too.
	h.Chat.RoomChanged(channel.ID)
	if err := h.Chat.SendConnectedClientInfoToUser(account.UserID); err != nil {
		log.Debugln("nobody to tell about a cleared profile:", err)
	}
	h.forgetPage(channel)
	h.noteAction(r, models.ActionProfileCleared, channel.Handle, "")
	writeDone(w)
}

// KeepAccountRecord answers POST /admin/platform/accounts/{accountId}/records.
func (h *Handler) KeepAccountRecord(w http.ResponseWriter, r *http.Request, accountId string) {
	var request generated.KeepAccountRecordJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	record, err := h.Accounts.KeepRecord(accountId, models.RecordKind(request.Kind), request.Note)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	h.noteAction(r, models.ActionRecordMade, record.Username, record.Note)
	writeJSON(w, http.StatusOK, toRecord(record))
}

// GetAccountRecords answers GET /admin/platform/records.
func (h *Handler) GetAccountRecords(w http.ResponseWriter, _ *http.Request, params generated.GetAccountRecordsParams) {
	offset, limit := pageOf(params.Offset, params.Limit, recordsPerPage, maxPerPage)
	records, total, err := h.Accounts.Records(offset, limit)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	answer := generated.AccountRecordList{Total: total, Records: make([]generated.AccountRecord, 0, len(records))}
	for i := range records {
		answer.Records = append(answer.Records, toRecord(&records[i]))
	}
	writeJSON(w, http.StatusOK, answer)
}

// ExtendAccountRecord answers PUT /admin/platform/records/{recordId}.
func (h *Handler) ExtendAccountRecord(w http.ResponseWriter, r *http.Request, recordId string) {
	var request generated.ExtendAccountRecordJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	record, err := h.Accounts.ExtendRecord(recordId, request.KeepUntil)
	if err != nil {
		writeRecordError(w, err)
		return
	}
	// The interface turns it into a day, which depends on where the operator is.
	h.noteAction(r, models.ActionRecordExtended, record.Username, record.KeepUntil.Format(time.RFC3339))
	writeJSON(w, http.StatusOK, toRecord(record))
}

// DeleteAccountRecord answers DELETE /admin/platform/records/{recordId}.
func (h *Handler) DeleteAccountRecord(w http.ResponseWriter, r *http.Request, recordId string) {
	record, err := h.Accounts.DeleteRecord(recordId)
	if err != nil {
		writeRecordError(w, err)
		return
	}
	h.noteAction(r, models.ActionRecordDeleted, record.Username, "")
	writeDone(w)
}

// recordFile is what the operator downloads.
type recordFile struct {
	Record  generated.AccountRecord `json:"record"`
	Content json.RawMessage         `json:"content"`
}

// DownloadAccountRecord answers GET /admin/platform/records/{recordId}/download.
func (h *Handler) DownloadAccountRecord(w http.ResponseWriter, r *http.Request, recordId string) {
	record, content, err := h.Accounts.Record(recordId)
	if err != nil {
		writeRecordError(w, err)
		return
	}
	file, err := json.MarshalIndent(recordFile{Record: toRecord(record), Content: content}, "", "  ")
	if err != nil {
		writeInternalError(w, err)
		return
	}
	h.noteAction(r, models.ActionRecordDownloaded, record.Username, "")

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	// A username has nothing in it that a header could trip over.
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="record-%s-%s.json"`, record.Username, record.CreatedAt.UTC().Format(time.DateOnly)))
	if _, err := w.Write(file); err != nil {
		log.Debugln("unable to send a record:", err)
	}
}

func toRecord(record *models.AccountRecord) generated.AccountRecord {
	answer := generated.AccountRecord{
		Id:        record.ID,
		Username:  record.Username,
		Kind:      generated.AccountRecordKind(record.Kind),
		Cause:     generated.AccountRecordCause(record.Cause),
		Note:      record.Note,
		CreatedAt: record.CreatedAt.UTC(),
		KeepUntil: record.KeepUntil.UTC(),
	}
	if record.HasAccount {
		answer.AccountId = &record.AccountID
	}
	return answer
}

func writeRecordError(w http.ResponseWriter, err error) {
	if errors.Is(err, models.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, codeNotFound, "There is no such record.", "")
		return
	}
	writeAccountError(w, err)
}

// GetBlockedSources answers GET /admin/platform/blocked.
func (h *Handler) GetBlockedSources(w http.ResponseWriter, _ *http.Request) {
	sources, err := h.Safety.Blocked()
	if err != nil {
		writeInternalError(w, err)
		return
	}
	answer := make([]generated.BlockedSource, 0, len(sources))
	for i := range sources {
		answer = append(answer, toBlockedSource(&sources[i]))
	}
	writeJSON(w, http.StatusOK, answer)
}

// BlockSource answers POST /admin/platform/blocked.
func (h *Handler) BlockSource(w http.ResponseWriter, r *http.Request) {
	var request generated.BlockSourceJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	source, err := h.Safety.Block(request.Value, valueOf(request.Note))
	if err != nil {
		writeBlockError(w, err)
		return
	}
	h.noteAction(r, models.ActionBlocked, source.Value, source.Note)
	writeJSON(w, http.StatusOK, toBlockedSource(source))
}

// UnblockSource answers DELETE /admin/platform/blocked/{sourceId}.
func (h *Handler) UnblockSource(w http.ResponseWriter, r *http.Request, sourceId string) {
	value, err := h.Safety.Unblock(sourceId)
	if err != nil {
		writeBlockError(w, err)
		return
	}
	h.noteAction(r, models.ActionUnblocked, value, "")
	writeDone(w)
}

func toBlockedSource(source *models.BlockedSource) generated.BlockedSource {
	return generated.BlockedSource{
		Id:        source.ID,
		Kind:      generated.BlockedSourceKind(source.Kind),
		Value:     source.Value,
		Note:      source.Note,
		CreatedAt: source.CreatedAt.UTC(),
	}
}

func writeBlockError(w http.ResponseWriter, err error) {
	const field = "value"
	switch {
	case errors.Is(err, safety.ErrSource):
		writeError(w, http.StatusBadRequest, codeInvalid, "Enter a domain such as example.com, an address such as 203.0.113.7 or a range such as 203.0.113.0/24.", field)
	case errors.Is(err, safety.ErrSourceTooLarge):
		writeError(w, http.StatusBadRequest, codeInvalid, "This range is too large. A range can have up to a /8, or a /16 of IPv6.", field)
	case errors.Is(err, safety.ErrSourceIsProxy):
		writeError(w, http.StatusBadRequest, codeInvalid, "This is the address of your own proxy, or has it in it. Everybody who comes through the proxy could be kept out.", field)
	case errors.Is(err, safety.ErrTooManyBlocked):
		writeError(w, http.StatusBadRequest, codeInvalid, "The list is full. Remove something first.", "")
	case errors.Is(err, safety.ErrAlreadyBlocked):
		writeError(w, http.StatusConflict, "already_blocked", "This is on the list already.", field)
	case errors.Is(err, safety.ErrNotBlocked):
		writeError(w, http.StatusNotFound, codeNotFound, "This is not on the list anymore.", "")
	default:
		writeInternalError(w, err)
	}
}

// changedSettings names what is different between two versions of the settings, as
// the API calls it. It leaves out the values, one of which is a password.
func changedSettings(before, after models.PlatformSettings) []string {
	changed := []string{}
	for _, setting := range []struct {
		name      string
		isChanged bool
	}{
		{"signupsOpen", before.SignupsOpen != after.SignupsOpen},
		{"maxLiveChannels", before.MaxLiveChannels != after.MaxLiveChannels},
		{fieldStreamServer, before.StreamServerURL != after.StreamServerURL},
		{"smtpHost", before.SMTP.Host != after.SMTP.Host},
		{"smtpPort", before.SMTP.Port != after.SMTP.Port},
		{"smtpUsername", before.SMTP.Username != after.SMTP.Username},
		{"smtpPassword", before.SMTP.Password != after.SMTP.Password},
		{"smtpFrom", before.SMTP.From != after.SMTP.From},
		{"smtpSecurity", before.SMTP.Security != after.SMTP.Security},
		{"operator.name", before.Operator.Name != after.Operator.Name},
		{"operator.address", before.Operator.Address != after.Operator.Address},
		{fieldContact, before.Operator.Contact != after.Operator.Contact},
		{"operator.law", before.Operator.Law != after.Operator.Law},
		{fieldPrivacyPerson, before.Operator.PrivacyPerson != after.Operator.PrivacyPerson},
		{fieldPrivacyContact, before.Operator.PrivacyContact != after.Operator.PrivacyContact},
	} {
		if setting.isChanged {
			changed = append(changed, setting.name)
		}
	}
	return changed
}
