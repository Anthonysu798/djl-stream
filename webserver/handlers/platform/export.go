package platform

import (
	"encoding/json"
	"mime"
	"net/http"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/announcementrepository"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/levelrepository"
	"github.com/Anthonysu798/djl-stream/services/channels"
	"github.com/Anthonysu798/djl-stream/services/plugins"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const aboutExport = "A copy of the data of this account. The operator's records and notes, who reported or banned somebody, and copyright notices about the channel are not in it: ask the operator for those. Passwords, tokens and the stream key are left out as well, because whoever has this file could use them. Times are in UTC."

// ExportAccount answers GET /account/export with a file.
func (h *Handler) ExportAccount(w http.ResponseWriter, r *http.Request) {
	account, session := h.requireSession(w, r)
	if account == nil {
		return
	}
	if err := h.Accounts.MayExport(account); err != nil {
		writeAccountError(w, err)
		return
	}
	export, err := h.export(r, account, session)
	if err != nil {
		writeInternalError(w, err)
		return
	}

	name := "djl-stream-" + account.Username + "-" + export.CreatedAt.Format(time.DateOnly) + ".json"
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	out := json.NewEncoder(w)
	// People open this in an editor.
	out.SetIndent("", "\t")
	out.SetEscapeHTML(false)
	if err := out.Encode(export); err != nil {
		log.Debugln("unable to answer a request:", err)
	}
}

func (h *Handler) export(r *http.Request, account *models.Account, session *models.AccountSession) (*generated.AccountExport, error) {
	channel, err := h.Channels.ChannelByAccountID(account.ID)
	if err != nil {
		return nil, err
	}
	stored, err := h.Channels.Export(channel)
	if err != nil {
		return nil, err
	}
	sessions, err := h.Accounts.Sessions(account)
	if err != nil {
		return nil, err
	}
	level, err := h.Levels.Details(account.ID)
	if err != nil {
		return nil, err
	}
	broadcasts, err := h.BroadcastRepository.Since(channel.ID, time.Time{})
	if err != nil {
		return nil, err
	}
	addresses, err := h.BroadcastRepository.Addresses(channel.ID)
	if err != nil {
		return nil, err
	}
	for i := range broadcasts {
		broadcasts[i].IPAddress = addresses[broadcasts[i].ID]
	}
	messages, err := h.ChatMessageRepository.GetWrittenBy(account.UserID)
	if err != nil {
		return nil, err
	}

	gains, err := h.Levels.Gains(account.ID)
	if err != nil {
		return nil, err
	}
	emails, err := h.Announcements.Deliveries(account.ID)
	if err != nil {
		return nil, err
	}

	site := h.siteAddress(r)
	person := h.toAccount(account)
	person.AvatarUrl = absolute(site, person.AvatarUrl)
	person.BannerUrl = absolute(site, person.BannerUrl)
	return &generated.AccountExport{
		About:             aboutExport,
		Site:              strings.TrimSpace(configrepository.PublicName(h.ConfigRepository) + " " + site),
		CreatedAt:         time.Now().UTC(),
		Account:           person,
		Sessions:          toSessions(sessions, session),
		Channel:           exportChannel(site, channel, stored, broadcasts),
		Following:         convert(stored.Following, toExportedLink),
		ModeratorOf:       convert(stored.ModeratorOf, toExportedLink),
		BannedFrom:        convert(stored.BannedFrom, toExportedLink),
		BansMadeElsewhere: convert(stored.BansMade, toExportedBan),
		Level:             toLevelDetails(level),
		Experience:        convert(gains, toExportedXP),
		Announcements:     convert(emails, toExportedEmail),
		Reports:           convert(stored.Reports, toExportedReport),
		Messages:          convert(messages, toExportedMessage),
	}, nil
}

func exportChannel(site string, channel *models.Channel, stored channels.Export, broadcasts []models.Broadcast) generated.ExportedChannel {
	return generated.ExportedChannel{
		Address:       site + "/" + channel.Handle,
		CreatedAt:     channel.CreatedAt,
		LastLiveAt:    channel.LastLiveAt,
		Details:       toCreatorChannel(channel),
		Chat:          toChatSettings(channel.Chat),
		FollowerCount: channel.Followers,
		Moderators:    convert(stored.Moderators, toExportedPerson),
		Bans:          convert(stored.Bans, toExportedPerson),
		Broadcasts:    convert(broadcasts, toExportedBroadcast),
	}
}

// siteAddress returns the address of this site without a slash at the end.
func (h *Handler) siteAddress(r *http.Request) string {
	if address := h.ConfigRepository.GetServerURL(); address != "" {
		return address
	}
	if plugins.RequestIsSecure(r) {
		return "https://" + r.Host
	}
	return "http://" + r.Host
}

func absolute(site string, path *string) *string {
	if path == nil {
		return nil
	}
	address := site + *path
	return &address
}

// convert never returns nil, which would be null in the file.
func convert[From, To any](list []From, each func(From) To) []To {
	converted := make([]To, 0, len(list))
	for _, item := range list {
		converted = append(converted, each(item))
	}
	return converted
}

func toExportedLink(link channelrepository.Link) generated.ExportedLink {
	return generated.ExportedLink{Channel: link.Channel, Since: link.Since, Until: link.Until, Reason: optional(link.Reason)}
}

func toExportedXP(gain levelrepository.Gain) generated.ExportedXp {
	return generated.ExportedXp{Day: gain.Day, Source: gain.Source, Channel: optional(gain.Channel), Xp: gain.XP}
}

func toExportedEmail(email announcementrepository.Delivery) generated.ExportedEmail {
	return generated.ExportedEmail{Subject: email.Subject, State: generated.ExportedEmailState(email.Outcome), At: email.At}
}

// optional leaves an empty text out of the file.
func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

func toExportedBan(ban channelrepository.BanMade) generated.ExportedBan {
	return generated.ExportedBan{Channel: ban.Channel, Username: ban.Username, Since: ban.Since, Until: ban.Until, Reason: ban.Reason}
}

func toExportedReport(report channelrepository.ReportSent) generated.ExportedReport {
	exported := generated.ExportedReport{Channel: report.Channel, Reason: report.Reason, Details: report.Details, CreatedAt: report.CreatedAt}
	if message := report.Message; message != nil {
		exported.Message = &generated.ExportedReportedMessage{Author: optional(report.Author), Html: optional(message.Body), SentAt: message.SentAt, Hidden: message.Hidden}
	}
	return exported
}

func toExportedPerson(person channelrepository.Person) generated.ExportedPerson {
	return generated.ExportedPerson{Username: person.Username, Since: person.Since, Until: person.Until, Reason: optional(person.Reason)}
}

func toExportedBroadcast(broadcast models.Broadcast) generated.ExportedBroadcast {
	exported := generated.ExportedBroadcast{
		Title:          broadcast.Title,
		StartedAt:      broadcast.StartedAt,
		EndedAt:        broadcast.EndedAt,
		PeakViewers:    broadcast.PeakViewers,
		AverageViewers: broadcast.AverageViewers,
		IpAddress:      optional(broadcast.IPAddress),
	}
	if broadcast.Category != nil {
		exported.Category = broadcast.Category.Name
	}
	return exported
}

func toExportedMessage(message chatmessagerepository.WrittenMessage) generated.ExportedMessage {
	return generated.ExportedMessage{Channel: message.Channel, Html: message.Body, SentAt: message.Timestamp.UTC(), Hidden: message.Hidden}
}
