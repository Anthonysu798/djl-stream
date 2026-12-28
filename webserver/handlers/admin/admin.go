package admin

import (
	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/metrics"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/authrepository"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/persistence/webhookrepository"
	"github.com/Anthonysu798/djl-stream/services/activitypub"
	"github.com/Anthonysu798/djl-stream/services/activitypub/apmodels"
	apcrypto "github.com/Anthonysu798/djl-stream/services/activitypub/crypto"
	"github.com/Anthonysu798/djl-stream/services/activitypub/persistence/followersrepository"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/privatestream"
	"github.com/Anthonysu798/djl-stream/services/recordings"
	"github.com/Anthonysu798/djl-stream/services/stream"
	"github.com/Anthonysu798/djl-stream/services/webhooks"
)

// Admin carries the dependencies of admin HTTP handlers that need
// injected services. Construct one in main() and pass it to the OpenAPI
// shim layer (webserver/handlers.NewHandlers) so the matching
// ServerInterface methods can delegate to it.
//
// Admin handlers without injected dependencies remain free functions in
// this package; they migrate to methods on *Admin as the services they
// need to consume move to services/<domain>/.
type Admin struct {
	hasShortPassword      func() bool
	stream                *stream.Service
	recordings            *recordings.Service
	activitypub           *activitypub.Service
	webhooks              *webhooks.Service
	chat                  *chat.Service
	metrics               *metrics.Service
	configRepository      configrepository.ConfigRepository
	authRepository        authrepository.AuthRepository
	followersRepository   followersrepository.FollowersRepository
	webhookRepository     webhookrepository.WebhookRepository
	chatMessageRepository chatmessagerepository.ChatMessageRepository
	userRepository        userrepository.UserRepository
	accounts              AccountFinder
	apBuilder             *apmodels.Builder
	apSigner              *apcrypto.Signer
	privateStream         *privatestream.Service
	cfg                   *config.Config

	// pluginStyleContributors, when non-nil, returns the per-plugin
	// page-styling report (which enabled plugins emit CSS and which
	// appearance tokens they set). Wired to the plugin host's
	// StyleContributors() method; nil when the plugin host is disabled.
	// GetServerConfig emits it as `styleContributors` so the admin
	// Appearance UI can flag plugin styling that combines with the
	// admin's own colors.
	pluginStyleContributors func() []models.PluginStyleInfo
}

// AccountFinder tells which chat users belong to an account.
type AccountFinder interface {
	// AccountByUserID returns models.ErrAccountNotFound for one that doesn't.
	AccountByUserID(userID string) (*models.Account, error)
	// OfUsers returns the accounts of some chat users, by the id of the user.
	OfUsers(userIDs []string) (map[string]models.UserAccount, error)
}

// Deps lists every service a *Admin consumes. New deps appear here as
// more admin handlers migrate.
type Deps struct {
	Stream                *stream.Service
	Recordings            *recordings.Service
	Activitypub           *activitypub.Service
	Webhooks              *webhooks.Service
	Chat                  *chat.Service
	Metrics               *metrics.Service
	ConfigRepository      configrepository.ConfigRepository
	AuthRepository        authrepository.AuthRepository
	FollowersRepository   followersrepository.FollowersRepository
	WebhookRepository     webhookrepository.WebhookRepository
	ChatMessageRepository chatmessagerepository.ChatMessageRepository
	UserRepository        userrepository.UserRepository
	Accounts              AccountFinder
	APBuilder             *apmodels.Builder
	APSigner              *apcrypto.Signer
	PrivateStream         *privatestream.Service
	Config                *config.Config
	// HasShortPassword reports whether the admin password is known to be shorter
	// than a new one has to be.
	HasShortPassword func() bool
	// PluginStyleContributors is an optional getter that returns the
	// per-plugin page-styling report. Wired by main.go to the plugin
	// host's StyleContributors() method; nil when the plugin host is
	// disabled.
	PluginStyleContributors func() []models.PluginStyleInfo
}

// New constructs the dependency-bearing admin handler set.
func New(deps Deps) *Admin {
	return &Admin{
		stream:                  deps.Stream,
		hasShortPassword:        deps.HasShortPassword,
		recordings:              deps.Recordings,
		activitypub:             deps.Activitypub,
		webhooks:                deps.Webhooks,
		chat:                    deps.Chat,
		metrics:                 deps.Metrics,
		configRepository:        deps.ConfigRepository,
		authRepository:          deps.AuthRepository,
		followersRepository:     deps.FollowersRepository,
		webhookRepository:       deps.WebhookRepository,
		chatMessageRepository:   deps.ChatMessageRepository,
		userRepository:          deps.UserRepository,
		accounts:                deps.Accounts,
		apBuilder:               deps.APBuilder,
		apSigner:                deps.APSigner,
		privateStream:           deps.PrivateStream,
		cfg:                     deps.Config,
		pluginStyleContributors: deps.PluginStyleContributors,
	}
}
