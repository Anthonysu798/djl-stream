package handlers

import (
	"net/http"

	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// The API of the platform. The handlers are in the platform package.

func (s *ServerInterfaceImpl) GetPlatformInfo(w http.ResponseWriter, r *http.Request) {
	s.h.platform.GetPlatformInfo(w, r)
}

func (s *ServerInterfaceImpl) GetAccountSession(w http.ResponseWriter, r *http.Request) {
	s.h.platform.GetAccountSession(w, r)
}

func (s *ServerInterfaceImpl) GetProofChallenge(w http.ResponseWriter, r *http.Request) {
	s.h.platform.GetProofChallenge(w, r)
}

func (s *ServerInterfaceImpl) GetUsernameAvailability(w http.ResponseWriter, r *http.Request, params generated.GetUsernameAvailabilityParams) {
	s.h.platform.GetUsernameAvailability(w, r, params)
}

func (s *ServerInterfaceImpl) SignUp(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.SignUp(w, r)
	}
}

func (s *ServerInterfaceImpl) SignIn(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.SignIn(w, r)
	}
}

func (s *ServerInterfaceImpl) SignOut(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.SignOut(w, r)
	}
}

func (s *ServerInterfaceImpl) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.VerifyEmail(w, r)
	}
}

func (s *ServerInterfaceImpl) ResendVerification(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.ResendVerification(w, r)
	}
}

func (s *ServerInterfaceImpl) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.ForgotPassword(w, r)
	}
}

func (s *ServerInterfaceImpl) ResetPassword(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.ResetPassword(w, r)
	}
}

func (s *ServerInterfaceImpl) ChangePassword(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.ChangePassword(w, r)
	}
}

func (s *ServerInterfaceImpl) ChangeEmail(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.ChangeEmail(w, r)
	}
}

func (s *ServerInterfaceImpl) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.UpdateProfile(w, r)
	}
}

func (s *ServerInterfaceImpl) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.UpdatePreferences(w, r)
	}
}

func (s *ServerInterfaceImpl) ExportAccount(w http.ResponseWriter, r *http.Request) {
	// A link on another site could otherwise use up how often somebody may ask.
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.ExportAccount(w, r)
	}
}

func (s *ServerInterfaceImpl) GetAccountSessions(w http.ResponseWriter, r *http.Request) {
	s.h.platform.GetAccountSessions(w, r)
}

func (s *ServerInterfaceImpl) EndOtherSessions(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.EndOtherSessions(w, r)
	}
}

func (s *ServerInterfaceImpl) EndAccountSession(w http.ResponseWriter, r *http.Request, sessionId string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.EndAccountSession(w, r, sessionId)
	}
}

func (s *ServerInterfaceImpl) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.DeleteAccount(w, r)
	}
}

func (s *ServerInterfaceImpl) GetFollowedChannels(w http.ResponseWriter, r *http.Request) {
	s.h.platform.GetFollowedChannels(w, r)
}

func (s *ServerInterfaceImpl) GetLevel(w http.ResponseWriter, r *http.Request) {
	s.h.platform.GetLevel(w, r)
}

func (s *ServerInterfaceImpl) ClaimDailyReward(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.ClaimDailyReward(w, r)
	}
}

func (s *ServerInterfaceImpl) GetChannels(w http.ResponseWriter, r *http.Request, params generated.GetChannelsParams) {
	s.h.platform.GetChannels(w, r, params)
}

func (s *ServerInterfaceImpl) SearchPlatform(w http.ResponseWriter, r *http.Request, params generated.SearchPlatformParams) {
	s.h.platform.SearchPlatform(w, r, params)
}

func (s *ServerInterfaceImpl) GetCategories(w http.ResponseWriter, r *http.Request) {
	s.h.platform.GetCategories(w, r)
}

func (s *ServerInterfaceImpl) GetChannel(w http.ResponseWriter, r *http.Request, handle string) {
	s.h.platform.GetChannel(w, r, handle)
}

func (s *ServerInterfaceImpl) GetChannelChat(w http.ResponseWriter, r *http.Request, handle string) {
	s.h.platform.GetChannelChat(w, r, handle)
}

func (s *ServerInterfaceImpl) FollowChannel(w http.ResponseWriter, r *http.Request, handle string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.FollowChannel(w, r, handle)
	}
}

func (s *ServerInterfaceImpl) UnfollowChannel(w http.ResponseWriter, r *http.Request, handle string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.UnfollowChannel(w, r, handle)
	}
}

func (s *ServerInterfaceImpl) WatchChannel(w http.ResponseWriter, r *http.Request, handle string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.WatchChannel(w, r, handle)
	}
}

func (s *ServerInterfaceImpl) ReportChannel(w http.ResponseWriter, r *http.Request, handle string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.ReportChannel(w, r, handle)
	}
}

func (s *ServerInterfaceImpl) GetChannelChatSettings(w http.ResponseWriter, r *http.Request, handle string) {
	s.h.platform.GetChannelChatSettings(w, r, handle)
}

func (s *ServerInterfaceImpl) UpdateChannelChatSettings(w http.ResponseWriter, r *http.Request, handle string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.UpdateChannelChatSettings(w, r, handle)
	}
}

func (s *ServerInterfaceImpl) HideChannelMessages(w http.ResponseWriter, r *http.Request, handle string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.HideChannelMessages(w, r, handle)
	}
}

func (s *ServerInterfaceImpl) GetChannelBans(w http.ResponseWriter, r *http.Request, handle string, params generated.GetChannelBansParams) {
	s.h.platform.GetChannelBans(w, r, handle, params)
}

func (s *ServerInterfaceImpl) BanFromChannel(w http.ResponseWriter, r *http.Request, handle string, username string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.BanFromChannel(w, r, handle, username)
	}
}

func (s *ServerInterfaceImpl) UnbanFromChannel(w http.ResponseWriter, r *http.Request, handle string, username string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.UnbanFromChannel(w, r, handle, username)
	}
}

func (s *ServerInterfaceImpl) GetChannelModerators(w http.ResponseWriter, r *http.Request, handle string) {
	s.h.platform.GetChannelModerators(w, r, handle)
}

func (s *ServerInterfaceImpl) AddChannelModerator(w http.ResponseWriter, r *http.Request, handle string, username string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.AddChannelModerator(w, r, handle, username)
	}
}

func (s *ServerInterfaceImpl) RemoveChannelModerator(w http.ResponseWriter, r *http.Request, handle string, username string) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.RemoveChannelModerator(w, r, handle, username)
	}
}

func (s *ServerInterfaceImpl) GetCreatorChannel(w http.ResponseWriter, r *http.Request) {
	s.h.platform.GetCreatorChannel(w, r)
}

func (s *ServerInterfaceImpl) UpdateCreatorChannel(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.UpdateCreatorChannel(w, r)
	}
}

func (s *ServerInterfaceImpl) GetCreatorStreamKey(w http.ResponseWriter, r *http.Request) {
	s.h.platform.GetCreatorStreamKey(w, r)
}

func (s *ServerInterfaceImpl) ResetCreatorStreamKey(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.ResetCreatorStreamKey(w, r)
	}
}

func (s *ServerInterfaceImpl) GetCreatorStatus(w http.ResponseWriter, r *http.Request) {
	s.h.platform.GetCreatorStatus(w, r)
}

func (s *ServerInterfaceImpl) EndCreatorStream(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.EndCreatorStream(w, r)
	}
}

func (s *ServerInterfaceImpl) GetCreatorStats(w http.ResponseWriter, r *http.Request, params generated.GetCreatorStatsParams) {
	s.h.platform.GetCreatorStats(w, r, params)
}

func (s *ServerInterfaceImpl) GetCreatorFollowers(w http.ResponseWriter, r *http.Request, params generated.GetCreatorFollowersParams) {
	s.h.platform.GetCreatorFollowers(w, r, params)
}

func (s *ServerInterfaceImpl) GetPlatformSettings(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.GetPlatformSettings(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) UpdatePlatformSettings(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.UpdatePlatformSettings(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) SendTestEmail(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.SendTestEmail(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) GetPlatformAccounts(w http.ResponseWriter, r *http.Request, params generated.GetPlatformAccountsParams) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.GetPlatformAccounts(w, r, params)
	})(w, r)
}

func (s *ServerInterfaceImpl) SuspendAccount(w http.ResponseWriter, r *http.Request, accountId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.SuspendAccount(w, r, accountId)
	})(w, r)
}

func (s *ServerInterfaceImpl) DeletePlatformAccount(w http.ResponseWriter, r *http.Request, accountId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.DeletePlatformAccount(w, r, accountId)
	})(w, r)
}

func (s *ServerInterfaceImpl) RestoreAccount(w http.ResponseWriter, r *http.Request, accountId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.RestoreAccount(w, r, accountId)
	})(w, r)
}

func (s *ServerInterfaceImpl) GetPlatformReports(w http.ResponseWriter, r *http.Request, params generated.GetPlatformReportsParams) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.GetPlatformReports(w, r, params)
	})(w, r)
}

func (s *ServerInterfaceImpl) ResolvePlatformReport(w http.ResponseWriter, r *http.Request, reportId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.ResolvePlatformReport(w, r, reportId)
	})(w, r)
}

func (s *ServerInterfaceImpl) GetSiteNotice(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.GetSiteNotice(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) UpdateSiteNotice(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.UpdateSiteNotice(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) GetAnnouncements(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.GetAnnouncements(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) StartAnnouncement(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.StartAnnouncement(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) TestAnnouncement(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.TestAnnouncement(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) StopAnnouncement(w http.ResponseWriter, r *http.Request, announcementId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.StopAnnouncement(w, r, announcementId)
	})(w, r)
}

func (s *ServerInterfaceImpl) ResumeAnnouncement(w http.ResponseWriter, r *http.Request, announcementId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.ResumeAnnouncement(w, r, announcementId)
	})(w, r)
}

func (s *ServerInterfaceImpl) EndPlatformStream(w http.ResponseWriter, r *http.Request, accountId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.EndPlatformStream(w, r, accountId)
	})(w, r)
}

func (s *ServerInterfaceImpl) ClearPlatformProfile(w http.ResponseWriter, r *http.Request, accountId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.ClearPlatformProfile(w, r, accountId)
	})(w, r)
}

func (s *ServerInterfaceImpl) KeepAccountRecord(w http.ResponseWriter, r *http.Request, accountId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.KeepAccountRecord(w, r, accountId)
	})(w, r)
}

func (s *ServerInterfaceImpl) GetAccountRecords(w http.ResponseWriter, r *http.Request, params generated.GetAccountRecordsParams) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.GetAccountRecords(w, r, params)
	})(w, r)
}

func (s *ServerInterfaceImpl) ExtendAccountRecord(w http.ResponseWriter, r *http.Request, recordId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.ExtendAccountRecord(w, r, recordId)
	})(w, r)
}

func (s *ServerInterfaceImpl) DeleteAccountRecord(w http.ResponseWriter, r *http.Request, recordId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.DeleteAccountRecord(w, r, recordId)
	})(w, r)
}

func (s *ServerInterfaceImpl) DownloadAccountRecord(w http.ResponseWriter, r *http.Request, recordId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.DownloadAccountRecord(w, r, recordId)
	})(w, r)
}

func (s *ServerInterfaceImpl) GetAdminActions(w http.ResponseWriter, r *http.Request, params generated.GetAdminActionsParams) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.GetAdminActions(w, r, params)
	})(w, r)
}

func (s *ServerInterfaceImpl) GetBlockedSources(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.GetBlockedSources(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) BlockSource(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.BlockSource(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) UnblockSource(w http.ResponseWriter, r *http.Request, sourceId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.UnblockSource(w, r, sourceId)
	})(w, r)
}

func (s *ServerInterfaceImpl) CountPlatformReports(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.CountPlatformReports(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) SavePlatformCategory(w http.ResponseWriter, r *http.Request, slug string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.SavePlatformCategory(w, r, slug)
	})(w, r)
}

func (s *ServerInterfaceImpl) DeletePlatformCategory(w http.ResponseWriter, r *http.Request, slug string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.DeletePlatformCategory(w, r, slug)
	})(w, r)
}

func (s *ServerInterfaceImpl) SetAvatar(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.SetAvatar(w, r)
	}
}

func (s *ServerInterfaceImpl) RemoveAvatar(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.RemoveAvatar(w, r)
	}
}

func (s *ServerInterfaceImpl) SetBanner(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.SetBanner(w, r)
	}
}

func (s *ServerInterfaceImpl) RemoveBanner(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.RemoveBanner(w, r)
	}
}

func (s *ServerInterfaceImpl) SendCopyrightNotice(w http.ResponseWriter, r *http.Request) {
	if s.h.platform.FromThisSite(w, r) {
		s.h.platform.SendCopyrightNotice(w, r)
	}
}

func (s *ServerInterfaceImpl) GetCopyrightNotices(w http.ResponseWriter, r *http.Request, params generated.GetCopyrightNoticesParams) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.GetCopyrightNotices(w, r, params)
	})(w, r)
}

func (s *ServerInterfaceImpl) CountCopyrightNotices(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.CountCopyrightNotices(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) EnterCopyrightNotice(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.EnterCopyrightNotice(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) MarkCopyrightNoticesAsSpam(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.MarkCopyrightNoticesAsSpam(w, r)
	})(w, r)
}

func (s *ServerInterfaceImpl) GetCopyrightNotice(w http.ResponseWriter, r *http.Request, noticeId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.GetCopyrightNotice(w, r, noticeId)
	})(w, r)
}

func (s *ServerInterfaceImpl) ForwardCopyrightNotice(w http.ResponseWriter, r *http.Request, noticeId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.ForwardCopyrightNotice(w, r, noticeId)
	})(w, r)
}

func (s *ServerInterfaceImpl) RefuseCopyrightNotice(w http.ResponseWriter, r *http.Request, noticeId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.RefuseCopyrightNotice(w, r, noticeId)
	})(w, r)
}

func (s *ServerInterfaceImpl) TellCopyrightClaimant(w http.ResponseWriter, r *http.Request, noticeId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.TellCopyrightClaimant(w, r, noticeId)
	})(w, r)
}

func (s *ServerInterfaceImpl) KeepCopyrightNoticeForCourt(w http.ResponseWriter, r *http.Request, noticeId string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.platform.KeepCopyrightNoticeForCourt(w, r, noticeId)
	})(w, r)
}
