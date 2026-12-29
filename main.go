package main

import (
	"context"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/auth/credentials"
	fediverseauth "github.com/Anthonysu798/djl-stream/auth/fediverse"
	indieauthlib "github.com/Anthonysu798/djl-stream/auth/indieauth"
	"github.com/Anthonysu798/djl-stream/logging"
	"github.com/Anthonysu798/djl-stream/persistence/authrepository"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/copyrightrepository"
	"github.com/Anthonysu798/djl-stream/persistence/federatedserversrepository"
	"github.com/Anthonysu798/djl-stream/persistence/notificationsrepository"
	"github.com/Anthonysu798/djl-stream/persistence/safetyrepository"
	"github.com/Anthonysu798/djl-stream/persistence/siteclockrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/persistence/webhookrepository"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/metrics"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/announcementrepository"
	"github.com/Anthonysu798/djl-stream/persistence/broadcastrepository"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/persistence/levelrepository"
	"github.com/Anthonysu798/djl-stream/pluginhost"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/activitypub"
	"github.com/Anthonysu798/djl-stream/services/activitypub/apmodels"
	apcrypto "github.com/Anthonysu798/djl-stream/services/activitypub/crypto"
	"github.com/Anthonysu798/djl-stream/services/activitypub/persistence/followersrepository"
	apresolvers "github.com/Anthonysu798/djl-stream/services/activitypub/resolvers"
	"github.com/Anthonysu798/djl-stream/services/announcements"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/services/broadcasts"
	"github.com/Anthonysu798/djl-stream/services/cache"
	"github.com/Anthonysu798/djl-stream/services/channels"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/cleanup"
	"github.com/Anthonysu798/djl-stream/services/copyright"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/dispatcher"
	"github.com/Anthonysu798/djl-stream/services/levels"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/services/media"
	"github.com/Anthonysu798/djl-stream/services/privatestream"
	"github.com/Anthonysu798/djl-stream/services/recordings"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/safety"
	"github.com/Anthonysu798/djl-stream/services/stalefeaturedcheckservice"
	"github.com/Anthonysu798/djl-stream/services/stream"
	"github.com/Anthonysu798/djl-stream/services/webhooks"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/handlers"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/admin"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/auth/fediverse"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/auth/indieauth"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/moderation"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/platform"
	"github.com/Anthonysu798/djl-stream/webserver/router"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
	"github.com/Anthonysu798/djl-stream/yp"
)

var (
	dbFile                         = flag.String("database", "", "Path to the database file.")
	logDirectory                   = flag.String("logdir", "", "Directory where logs will be written to")
	backupDirectory                = flag.String("backupdir", "", "Directory where backups will be written to")
	enableDebugOptions             = flag.Bool("enableDebugFeatures", false, "Enable additional debugging options.")
	enableVerboseLogging           = flag.Bool("enableVerboseLogging", false, "Enable additional logging.")
	restoreDatabaseFile            = flag.String("restoreDatabase", "", "Restore a DJL Stream database backup")
	newAdminPassword               = flag.String("adminpassword", "", "Set your admin password")
	newStreamKey                   = flag.String("streamkey", "", "Set a temporary stream key for this session")
	webServerPortOverride          = flag.String("webserverport", "", "Force the web server to listen on a specific port")
	webServerIPOverride            = flag.String("webserverip", "", "Force web server to listen on this IP address")
	rtmpPortOverride               = flag.Int("rtmpport", 0, "Set listen port for the RTMP server")
	followerValidationIntervalSecs = flag.Int("followervalidationinterval", 0, "Set follower validation interval in seconds")
)

// The limits of a shutdown add up to less than the 10 seconds that Docker
// waits before it kills a container.
const (
	shutdownLimit     = 9 * time.Second
	endBroadcastLimit = 4 * time.Second
	finishLimit       = 2 * time.Second
)

// nolint:cyclop
func main() {
	flag.Parse()

	// Construct the runtime config and overlay CLI flag values onto the
	// defaults. The resulting *Config is threaded into every consumer
	// that needs runtime configuration values.
	cfg := config.NewDefault()

	if *logDirectory != "" {
		cfg.LogDirectory = *logDirectory
	}

	if *backupDirectory != "" {
		cfg.BackupDirectory = *backupDirectory
	}

	// Create the data directory if needed
	if !utils.DoesFileExists("data") {
		if err := os.Mkdir("./data", 0o700); err != nil {
			log.Fatalln("Cannot create data directory", err)
		}
	}

	// Migrate old (pre 0.1.0) emoji to new location if they exist.
	utils.MigrateCustomEmojiLocations()

	// Otherwise save the default emoji to the data directory.
	if err := datastore.SetupEmojiDirectory(); err != nil {
		log.Fatalln("Cannot set up emoji directory", err)
	}

	// Recreate the temp dir
	if utils.DoesFileExists(cfg.TempDir) {
		err := os.RemoveAll(cfg.TempDir)
		if err != nil {
			log.Fatalln("Unable to remove temp dir! Check permissions.", cfg.TempDir, err)
		}
	}
	if err := os.Mkdir(cfg.TempDir, 0o700); err != nil {
		log.Fatalln("Unable to create temp dir!", err)
	}

	configureLogging(cfg.LogDirectory, *enableDebugOptions, *enableVerboseLogging)
	log.Infoln(config.GetReleaseString())

	if *dbFile != "" {
		cfg.DatabaseFilePath = *dbFile
	} else {
		cfg.DatabaseFilePath = config.ResolveDatabaseFilePath(cfg.DatabaseFilePath)
	}

	utils.PrivateFiles{
		DataDirectory: config.DataDirectory,
		Database:      cfg.DatabaseFilePath,
		Backups:       cfg.BackupDirectory,
		BackupNames:   config.BackupNames(),
	}.Protect()

	// Allows a user to restore a specific database backup
	if *restoreDatabaseFile != "" {
		if err := utils.Restore(*restoreDatabaseFile, cfg.DatabaseFilePath); err != nil {
			log.Fatalln(err)
		}

		log.Println("Database has been restored. Restart DJL Stream.")
		log.Exit(0)
	}

	cfg.EnableDebugFeatures = *enableDebugOptions

	dataStore, err := datastore.SetupPersistence(cfg.DatabaseFilePath, cfg.BackupDirectory)
	if err != nil {
		log.Fatalln("failed to open database", err)
	}
	defer dataStore.DB.Close()

	shutdownCtx := notifyShutdown()

	// Composition root.
	//
	// Every service, handler, and repository is constructed here and
	// passed via explicit Deps structs to its consumers. main.go is the
	// only place that knows the concrete service implementations; no
	// other package reaches for a singleton via .Get() or a package-level
	// global. The order below reflects the dependency layering:
	//
	//   1. Repositories — wrap dataStore; depend on nothing else.
	//   2. ActivityPub helper builders — pure helpers built from repos.
	//   3. One-shot bootstrap — notificationsRepository.Setup() seeds
	//      the browser-push keys before any service starts.
	//   4. Leaf services that depend only on repositories — yp,
	//      middleware, indieauth, rtmp.
	//   5. Cycle-pair services — webhooks + chat + yp all need
	//      streamSvc.GetStatus, but stream needs them too. Each is
	//      constructed with a nil callback and rewired below via
	//      SetGetStatus once streamSvc exists.
	//   6. activitypub + stream — depend on the cycle-pair services.
	//   7. SetGetStatus fill-in — resolves the cycle.
	//   8. Late services — metrics + fediverseAuth, depend on stream
	//      and chat.
	//   9. HTTP handler set — admin, fediverse, indieauth, moderation,
	//      then the top-level *Handlers that wires everything for the
	//      router.
	//   10. router.Start — blocks; serves until shutdown. Then the
	//      broadcast and the services are stopped in order.
	//
	// New deps land here, not as package-level globals. Construction
	// cycles get the SetGetStatus pattern, not a fresh shim.

	// Stage 1: repositories.
	environment, err := configrepository.ReadEnvironment(os.Getenv)
	if err != nil {
		log.Errorln("The environment has invalid settings:", err)
	}
	configRepository := configrepository.New(dataStore, configrepository.WithEnvironment(environment))
	if configRepository.LacksMailPassword() {
		log.Errorln("No email can be sent. The mail server in the settings was used with the password from the environment, which is not set for it anymore. Set it again, or enter a password in the admin under Platform settings.")
	}
	authRepository := authrepository.New(dataStore)
	followersRepository := followersrepository.New(dataStore)
	webhookRepository := webhookrepository.New(dataStore)
	chatMessageRepository := chatmessagerepository.New(dataStore)
	userRepository := userrepository.New(dataStore)
	notificationsRepository := notificationsrepository.New(dataStore, configRepository)
	federatedServersRepository := federatedserversrepository.New(dataStore)

	accountRepository := accountrepository.New(dataStore)
	channelRepository := channelrepository.New(dataStore)
	broadcastRepository := broadcastrepository.New(dataStore)
	levelRepository := levelrepository.New(dataStore)
	safetyRepository := safetyrepository.New(dataStore)

	// Expose globals for helper code that still uses package-level
	// Get accessors (the featured-streams ActivityPub paths). Long term
	// these callers move to dependency injection.
	configrepository.SetGlobalInstance(configRepository)
	federatedserversrepository.SetGlobalInstance(federatedServersRepository)

	if err := credentials.CreateFirst(configRepository, *newAdminPassword, *newStreamKey, os.Stdout); err != nil {
		log.Fatalln("unable to create the first admin password and stream key:", err)
	}
	handleCommandLineFlags(cfg, configRepository)
	credentials.WarnAboutKnown(cfg, configRepository)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cacheContainer := cache.New()
	defer cacheContainer.Stop()

	// Stage 2: ActivityPub helper types (Signer → Builder → Resolver).
	// Signer is the seed; Builder depends on Signer for actor public-key
	// embedding; Resolver depends on both for signing outbound IRI
	// fetches.
	apSigner := apcrypto.New(apcrypto.Deps{ConfigRepository: configRepository})
	apBuilder := apmodels.New(apmodels.Deps{ConfigRepository: configRepository, Signer: apSigner})
	apResolver := apresolvers.New(apresolvers.Deps{ConfigRepository: configRepository, Builder: apBuilder, Signer: apSigner})

	// Stage 3: one-shot bootstrap. Seeds browser-push keys + default
	// notification config before any service that reads them starts.
	notificationsRepository.Setup()

	// Stage 4: leaf services. Each depends only on repositories + cfg.
	ypSvc := yp.New(yp.Deps{
		GetStatus:        nil, // stage 7
		ConfigRepository: configRepository,
	})

	mw := middleware.New(middleware.Deps{
		ConfigRepository: configRepository,
		AuthRepository:   authRepository,
		UserRepository:   userRepository,
	})
	privateStreamSvc := privatestream.New(privatestream.Deps{
		ConfigRepository: configRepository,
		HasAdminSession:  mw.HasAdminSession,
	})
	indieauthSvc := indieauthlib.New(indieauthlib.Deps{
		ConfigRepository: configRepository,
	})

	rtmpSvc := rtmp.New(rtmp.Deps{
		ConfigRepository: configRepository,
		Config:           cfg,
		IsProxy:          utils.IsRTMPProxy,
	})

	// The platform: accounts, their levels and their channels. The channels and
	// the broadcasts need each other, which stage 7 resolves.
	mailerSvc := mailer.New(mailer.Deps{ConfigRepository: configRepository})
	botguardSvc, err := botguard.New()
	if err != nil {
		log.Fatalln("failed to set up the protection against bots", err)
	}
	mediaSvc := media.New(media.Deps{Directory: filepath.Join(config.DataDirectory, "media")})
	safetySvc := safety.New(safety.Deps{
		Repository:       safetyRepository,
		Accounts:         accountRepository,
		ConfigRepository: configRepository,
		Mailer:           mailerSvc,
		HasProxy:         utils.HasNamedProxy,
	})
	if err := safetySvc.Start(ctx); err != nil {
		log.Fatalln("failed to start the safety service", err)
	}
	accountsSvc := accounts.New(accounts.Deps{
		Repository:       accountRepository,
		UserRepository:   userRepository,
		ConfigRepository: configRepository,
		Guard:            botguardSvc,
		Mailer:           mailerSvc,
		Media:            mediaSvc,
		Gate:             safetySvc,
	})
	announcementsSvc := announcements.New(announcements.Deps{
		Repository: announcementrepository.New(dataStore),
		Mailer:     mailerSvc,
		Site:       configRepository,
		SiteName:   func() string { return configrepository.PublicName(configRepository) },
	})
	copyrightSvc := copyright.New(copyright.Deps{
		Repository:       copyrightrepository.New(dataStore),
		Accounts:         accountsSvc,
		ConfigRepository: configRepository,
		Mailer:           mailerSvc,
		Guard:            botguardSvc,
		Alarm:            safetySvc,
	})
	if err := copyrightSvc.Start(ctx); err != nil {
		log.Fatalln("failed to start the copyright notices", err)
	}
	levelsSvc := levels.New(levels.Deps{Repository: levelRepository})
	channelsSvc := channels.New(channels.Deps{
		Repository:       channelRepository,
		Accounts:         accountsSvc,
		Levels:           levelsSvc,
		ConfigRepository: configRepository,
		Alarm:            safetySvc,
	})

	// Keeps streams as files. Started before the stream service, so that what a
	// crash cut off is repaired and not taken for a new recording.
	recordingsSvc := recordings.New(recordings.Deps{Settings: configRepository, Directory: config.RecordingsPath})
	recordingsSvc.Start()

	// Shared in-process event dispatcher. Constructed before its producers
	// and consumers so they all receive it via Deps (no post-construction
	// wiring): webhooks publishes events to it, chat runs inbound messages
	// through its filter chain, and the plugin host subscribes.
	eventDispatcher := dispatcher.New()

	// Stage 5: cycle-pair services. webhooks + chat both want
	// streamSvc.GetStatus, but streamSvc consumes them in turn. Build
	// them with a nil GetStatus and rewire in stage 7.
	webhooksSvc := webhooks.New(webhooks.Deps{
		GetStatus:         nil, // stage 7
		Followers:         followersRepository,
		ConfigRepository:  configRepository,
		WebhookRepository: webhookRepository,
		Events:            eventDispatcher,
	})

	chatSvc := chat.New(chat.Deps{
		GetStatus:             nil, // stage 7
		Webhooks:              webhooksSvc,
		Datastore:             dataStore,
		ConfigRepository:      configRepository,
		AuthRepository:        authRepository,
		ChatMessageRepository: chatMessageRepository,
		UserRepository:        userRepository,
		Events:                eventDispatcher,
		Rooms:                 channelsSvc,
		Activity:              levelsSvc,
	})

	// Stage 6: cycle-pair consumers. activitypub + stream sit on top of
	// the stage-5 services.
	apSvc := activitypub.New(activitypub.Deps{
		Datastore:           dataStore,
		Webhooks:            webhooksSvc,
		Chat:                chatSvc,
		ConfigRepository:    configRepository,
		FollowersRepository: followersRepository,
		Builder:             apBuilder,
		Signer:              apSigner,
		Resolver:            apResolver,
		Events:              eventDispatcher,
		Config:              cfg,
	})
	apSvc.Start()

	streamSvc := stream.New(stream.Deps{
		Rtmp:             rtmpSvc,
		Activitypub:      apSvc,
		Webhooks:         webhooksSvc,
		Chat:             chatSvc,
		YP:               ypSvc,
		Datastore:        dataStore,
		ConfigRepository: configRepository,
		Config:           cfg,
		Recorder:         recordingsSvc,
	})

	broadcastsSvc := broadcasts.New(broadcasts.Deps{
		Repository:       broadcastRepository,
		Channels:         channelsSvc,
		Activity:         levelsSvc,
		ConfigRepository: configRepository,
		Config:           cfg,
		Gate:             safetySvc,
	})

	// Stage 7: resolve the stream-status cycle. webhooks/chat/yp each
	// hold a func() Status that streamSvc now provides.
	webhooksSvc.SetGetStatus(streamSvc.GetStatus)
	chatSvc.SetGetStatus(streamSvc.GetStatus)
	accountsSvc.SetChat(chatSvc)
	if err := accountsSvc.Start(ctx); err != nil {
		log.Fatalln("failed to start the accounts", err)
	}
	if err := announcementsSvc.Start(ctx); err != nil {
		log.Fatalln("failed to start the announcements", err)
	}
	cleanupSvc := cleanup.New(cleanup.Deps{
		Accounts:   accountsSvc,
		Guests:     userRepository,
		Chat:       chatSvc,
		Deliveries: apSvc.Workerpool(),
		Clock:      siteclockrepository.New(dataStore),
	})
	cleanupSvc.Start(ctx)
	ypSvc.SetGetStatus(streamSvc.GetStatus)
	channelsSvc.SetLive(broadcastsSvc)
	rtmpSvc.SetChannels(broadcastsSvc)

	if err := streamSvc.Start(ctx); err != nil {
		log.Fatalln("failed to start the stream service", err)
	}
	if err := broadcastsSvc.Start(ctx); err != nil {
		log.Fatalln("failed to start the broadcasts of the channels", err)
	}

	// Background sweep that marks federated peer servers offline when
	// they stop sending stream-status pings, keeping the
	// featured-streams directory honest.
	stalefeaturedcheckservice.Start()
	defer stalefeaturedcheckservice.Stop()

	// Stage 8: late services. metrics polls stream + chat, fediverseAuth
	// owns OTP state for the chat-side handler.
	metricsSvc := metrics.New(metrics.Deps{
		Stream:                streamSvc,
		Recordings:            recordingsSvc,
		Chat:                  chatSvc,
		ConfigRepository:      configRepository,
		ChatMessageRepository: chatMessageRepository,
		UserRepository:        userRepository,
	})
	go metricsSvc.Start()

	// Plugin host. Optional infrastructure: a failure here disables plugins
	// but must not abort startup. Constructs the WASM plugin runtime, wires
	// its host functions to the services above, and exposes the
	// /plugins/<name>/* HTTP handler mounted by the router below.
	var pluginContentHandler http.Handler
	var pluginAdminHandler http.Handler
	pluginHostInstance, err := pluginhost.New(ctx, pluginhost.Deps{
		Datastore:               dataStore,
		Chat:                    chatSvc,
		Stream:                  streamSvc,
		Activitypub:             apSvc,
		Events:                  eventDispatcher,
		ConfigRepository:        configRepository,
		UserRepository:          userRepository,
		AuthRepository:          authRepository,
		NotificationsRepository: notificationsRepository,
		ChatMessageRepository:   chatMessageRepository,
		RequireAdminAuth:        mw.RequireAdminAuth,
		IsAdminRequest:          mw.IsAdminRequest,
	})
	if err != nil {
		log.Errorln("plugin host failed to start; plugins disabled:", err)
	} else {
		pluginContentHandler = pluginHostInstance.Handler()
		pluginAdminHandler = pluginHostInstance.AdminHandler()
		defer pluginHostInstance.Stop(ctx)
	}

	// A private stream and the login plugin's access policy can both disable
	// directory listing, so YP has to consult them before pinging or answering
	// /api/yp.
	ypSvc.SetDirectoryAvailable(func() bool {
		return !privateStreamSvc.Enabled() && (pluginHostInstance == nil || pluginHostInstance.DirectoryAvailable())
	})

	// Stage 9: HTTP handler set. *Handlers is the dispatcher the router
	// binds methods on; the sub-handlers (admin, fediverse, indieauth,
	// moderation) hold their own narrower deps.
	// Plugin host getters: nil when the plugin host is disabled (boot
	// off or failed). Wired into both the admin handler set (for the
	// appearance style-contributors report) and the viewer handler set.
	var pluginActions func() []models.ExternalAction
	var pluginCSSContent func() []byte
	var pluginJSContent func() []byte
	var pluginPageContent func(*http.Request) []byte
	var pluginTabs func(*http.Request) []models.PluginTab
	var pluginStyleContributors func() []models.PluginStyleInfo
	if pluginHostInstance != nil {
		pluginActions = pluginHostInstance.Actions
		pluginCSSContent = pluginHostInstance.StylesContent
		pluginJSContent = pluginHostInstance.ScriptsContent
		pluginPageContent = pluginHostInstance.PageContent
		pluginTabs = pluginHostInstance.Tabs
		pluginStyleContributors = pluginHostInstance.StyleContributors
	}

	adminHandlers := admin.New(admin.Deps{
		Stream:                  streamSvc,
		Recordings:              recordingsSvc,
		Activitypub:             apSvc,
		Webhooks:                webhooksSvc,
		Chat:                    chatSvc,
		Metrics:                 metricsSvc,
		ConfigRepository:        configRepository,
		AuthRepository:          authRepository,
		FollowersRepository:     followersRepository,
		WebhookRepository:       webhookRepository,
		ChatMessageRepository:   chatMessageRepository,
		UserRepository:          userRepository,
		Accounts:                accountsSvc,
		APBuilder:               apBuilder,
		APSigner:                apSigner,
		PrivateStream:           privateStreamSvc,
		Config:                  cfg,
		HasShortPassword:        mw.HasShortAdminPassword,
		PluginStyleContributors: pluginStyleContributors,
	})

	fediverseAuthSvc := fediverseauth.New()
	fediverseAuthSvc.Start()

	fediverseHandler := fediverse.New(fediverse.Deps{
		Activitypub:      apSvc,
		Chat:             chatSvc,
		FediverseAuth:    fediverseAuthSvc,
		ConfigRepository: configRepository,
		UserRepository:   userRepository,
	})

	indieauthHandler := indieauth.New(indieauth.Deps{
		Chat:           chatSvc,
		UserRepository: userRepository,
		IndieAuth:      indieauthSvc,
	})

	moderationHandler := moderation.New(moderation.Deps{
		Chat:                  chatSvc,
		ChatMessageRepository: chatMessageRepository,
		UserRepository:        userRepository,
	})

	platformHandler := platform.New(platform.Deps{
		Accounts:              accountsSvc,
		Channels:              channelsSvc,
		Broadcasts:            broadcastsSvc,
		Levels:                levelsSvc,
		Guard:                 botguardSvc,
		Mailer:                mailerSvc,
		Media:                 mediaSvc,
		Safety:                safetySvc,
		Announcements:         announcementsSvc,
		Copyright:             copyrightSvc,
		Chat:                  chatSvc,
		ChatMessageRepository: chatMessageRepository,
		BroadcastRepository:   broadcastRepository,
		Stream:                streamSvc,
		ConfigRepository:      configRepository,
		Config:                cfg,
	})

	h := handlers.NewHandlers(handlers.Deps{
		Cache:                   cacheContainer,
		Stream:                  streamSvc,
		Chat:                    chatSvc,
		Admin:                   adminHandlers,
		Activitypub:             apSvc,
		Fediverse:               fediverseHandler,
		IndieAuth:               indieauthHandler,
		Moderation:              moderationHandler,
		Middleware:              mw,
		YP:                      ypSvc,
		Metrics:                 metricsSvc,
		ConfigRepository:        configRepository,
		FollowersRepository:     followersRepository,
		ChatMessageRepository:   chatMessageRepository,
		UserRepository:          userRepository,
		NotificationsRepository: notificationsRepository,
		APBuilder:               apBuilder,
		PrivateStream:           privateStreamSvc,
		Platform:                platformHandler,
		Config:                  cfg,
		PluginActions:           pluginActions,
		PluginCSSContent:        pluginCSSContent,
		PluginJSContent:         pluginJSContent,
		PluginPageContent:       pluginPageContent,
		PluginTabs:              pluginTabs,
	})

	// Stage 10: serve. Blocks until shutdown.
	if err := router.Start(shutdownCtx, cfg, *enableVerboseLogging, h, mw, apSvc.Controllers(), pluginContentHandler, pluginAdminHandler, pluginhost.ViewerGate(pluginHostInstance, privateStreamSvc)); err != nil {
		log.Fatalln("failed to start/run the router", err)
	}

	// Requests have ended. End the broadcast, then deliver the webhooks it
	// caused and finish the recording. The deferred calls above stop the rest.
	finish(ctx, endBroadcastLimit, streamSvc.Stop, broadcastsSvc.Stop)

	finish(ctx, finishLimit, webhooksSvc.Stop, recordingsSvc.Stop, announcementsSvc.Stop, cleanupSvc.Stop)
}

// finish stops services at the same time, each within the limit.
func finish(ctx context.Context, limit time.Duration, stops ...func(context.Context)) {
	limited, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	var stopping sync.WaitGroup
	for _, stop := range stops {
		stopping.Go(func() { stop(limited) })
	}
	stopping.Wait()
}

// notifyShutdown returns a context that ends when the process is asked to stop.
// From then on a second signal, or running out of time, ends the process at once.
func notifyShutdown() context.Context {
	ctx, stopNotify := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, func() {
		stopNotify()
		log.Infoln("Shutting down.")
		time.AfterFunc(shutdownLimit, func() {
			log.Errorln("Shutting down took too long. Ending now.")
			os.Exit(1)
		})
	})
	return ctx
}

func handleCommandLineFlags(cfg *config.Config, configRepository configrepository.ConfigRepository) {
	if *newAdminPassword != "" {
		if err := configRepository.SetAdminPassword(*newAdminPassword); err != nil {
			log.Errorln("Error setting your admin password.", err)
			log.Exit(1)
		} else {
			log.Infoln("Admin password changed")
		}
	}

	if *newStreamKey != "" {
		log.Println("Temporary stream key is set for this session.")
		cfg.TemporaryStreamKey = *newStreamKey
	}

	// Set the web server port
	if *webServerPortOverride != "" {
		portNumber, err := strconv.Atoi(*webServerPortOverride)
		if err != nil {
			log.Warnln(err)
			return
		}

		log.Println("Saving new web server port number to", portNumber)
		if err := configRepository.SetHTTPPortNumber(float64(portNumber)); err != nil {
			log.Errorln(err)
		}
	}
	cfg.WebServerPort = configRepository.GetHTTPPortNumber()

	// Set the web server ip
	if *webServerIPOverride != "" {
		log.Println("Saving new web server listen IP address to", *webServerIPOverride)
		if err := configRepository.SetHTTPListenAddress(*webServerIPOverride); err != nil {
			log.Errorln(err)
		}
	}
	cfg.WebServerIP = configRepository.GetHTTPListenAddress()

	// Set the rtmp server port
	if *rtmpPortOverride > 0 {
		log.Println("Saving new RTMP server port number to", *rtmpPortOverride)
		if err := configRepository.SetRTMPPortNumber(float64(*rtmpPortOverride)); err != nil {
			log.Errorln(err)
		}
	}

	// Set the follower validation interval
	if *followerValidationIntervalSecs > 0 {
		cfg.FollowerValidationInterval = time.Duration(*followerValidationIntervalSecs) * time.Second
		log.Printf("Follower validation interval set to %v", cfg.FollowerValidationInterval)
	}
}

func configureLogging(logDirectory string, enableDebugFeatures bool, enableVerboseLogging bool) {
	logging.Setup(logDirectory, enableDebugFeatures, enableVerboseLogging)
	log.SetFormatter(&log.TextFormatter{
		FullTimestamp: true,
	})
}
