// Package chat is the chat subsystem service: a websocket server that
// accepts client connections, broadcasts inbound messages, fans out
// system + action messages, and forwards chat events to webhooks.
// Construct via New(Deps) and call Start to launch the broadcast loop.
package chat

import (
	"errors"
	"net/http"
	"slices"
	"sort"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/authrepository"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/chat/wordfilter"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/dispatcher"
	"github.com/Anthonysu798/djl-stream/services/webhooks"
)

// Deps lists the explicit dependencies for the chat Service.
type Deps struct {
	GetStatus             func() models.Status
	Webhooks              *webhooks.Service
	Datastore             *datastore.Datastore
	ConfigRepository      configrepository.ConfigRepository
	AuthRepository        authrepository.AuthRepository
	ChatMessageRepository chatmessagerepository.ChatMessageRepository
	UserRepository        userrepository.UserRepository
	Events                *dispatcher.Dispatcher
	// Rooms and Activity are for the chats of the channels. The server's own
	// chat does without.
	Rooms            models.ChatRooms
	Activity         models.Activity
	RejectionTimeout time.Duration
}

// New constructs a chat Service. Call Start to launch the broadcast
// loop and register the Prometheus counter.
func New(deps Deps) *Service {
	s := newServer(deps.Webhooks)
	s.getStatus = deps.GetStatus
	s.datastore = deps.Datastore
	s.configRepository = deps.ConfigRepository
	s.authRepository = deps.AuthRepository
	s.chatMessageRepository = deps.ChatMessageRepository
	s.userRepository = deps.UserRepository
	s.events = deps.Events
	s.rooms = deps.Rooms
	s.activity = deps.Activity
	s.rejectionTimeout = deps.RejectionTimeout
	if s.rejectionTimeout == 0 {
		s.rejectionTimeout = defaultChatRejectionTimeout
	}
	return s
}

// SetGetStatus wires (or rewires) the stream-status callback. Exists
// because the composition root has a small cycle: chat needs
// stream.GetStatus; the stream service needs *chat.Service. main.go
// constructs chat first with a nil callback, then fills it in once
// streamSvc exists. Must be called before Start.
func (s *Service) SetGetStatus(fn func() models.Status) {
	s.getStatus = fn
}

// Start initializes persistence, launches the broadcast loop, and
// registers the Prometheus counter. Safe to call once.
func (s *Service) Start() error {
	s.setupPersistence()
	s.ReloadBlockedWords()

	go s.Run()

	log.Traceln("Chat server started with max connection count of", s.maxSocketConnectionLimit)

	s.chatMessagesSentCounter = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "total_chat_message_count",
		Help: "The number of chat messages incremented over time.",
		ConstLabels: map[string]string{
			"version": config.VersionNumber,
			"host":    s.configRepository.GetServerURL(),
		},
	})

	return nil
}

// ReloadBlockedWords reads the list of blocked words again after a change.
func (s *Service) ReloadBlockedWords() {
	s.blockedWords.Store(wordfilter.New(s.configRepository.GetChatBlockedWords()))
}

var errNoConnections = errors.New("no connections for user found")

// GetClientsForUser will return chat connections that are owned by a specific
// user, in the server's own chat and in those of all channels.
func (s *Service) GetClientsForUser(userID string) ([]*Client, error) {
	clients := append(s.OwnClientsForUser(userID), s.channels.clientsForUser(userID)...)
	if len(clients) == 0 {
		return nil, errNoConnections
	}
	return clients, nil
}

// ConnectedUsers returns the ids of the users who are connected to any chat now. A
// user with several connections is in it more than once.
func (s *Service) ConnectedUsers() []string {
	clients := slices.Concat(s.GetClients(), s.channels.everybody())
	users := make([]string, 0, len(clients))
	for _, client := range clients {
		// Guests in the chat of a channel are nobody.
		if client.User != nil {
			users = append(users, client.User.ID)
		}
	}
	return users
}

// OwnClientsForUser returns the connections of a user to the server's own chat.
func (s *Service) OwnClientsForUser(userID string) []*Client {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var clients []*Client
	for _, client := range s.clients {
		if client.User.ID == userID {
			clients = append(clients, client)
		}
	}
	return clients
}

// FindClientByID will return a single client of the server's own chat by ID.
func (s *Service) FindClientByID(clientID uint) (*Client, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	client, found := s.clients[clientID]
	return client, found
}

// GetClients will return all the clients connected to the server's own chat.
func (s *Service) GetClients() []*Client {
	if s == nil {
		return []*Client{}
	}

	s.mu.RLock()
	clients := make([]*Client, 0, len(s.clients))
	for _, client := range s.clients {
		clients = append(clients, client)
	}
	s.mu.RUnlock()

	sort.Slice(clients, func(i, j int) bool {
		return clients[i].ConnectedAt.Before(clients[j].ConnectedAt)
	})

	return clients
}

// SendSystemMessage sends a message string as a system message to all clients.
func (s *Service) SendSystemMessage(text string, ephemeral bool) error {
	message := events.SystemMessageEvent{
		MessageEvent: events.MessageEvent{
			Body: text,
		},
		ServerName: s.configRepository.GetServerName(),
	}
	message.SetDefaults()
	message.RenderBody()

	if err := s.BroadcastEvent(&message); err != nil {
		log.Errorln("error sending system message", err)
	}

	if !ephemeral {
		s.chatMessageRepository.SaveEvent(message.ID, nil, message.Body, message.GetMessageType(), nil, message.Timestamp, nil, nil, nil, nil)
	}

	return nil
}

// SendMessageAsBot broadcasts and persists a chat message authored by a bot
// user, running it through the same render/sanitize, broadcast, webhook, and
// persistence path as a message from a connected client.
//
// The user MUST have IsBot=true. This is deliberately the only chat-send API
// that accepts a user identity — there's no general "send as any user" path,
// so a plugin (the only thing that can reach this) cannot impersonate a real
// chatter. The plugin host's chatbot provisioner creates exactly one bot
// identity per plugin (with IsBot=true and DisplayName=plugin name) and
// passes it here when the plugin calls djl-stream.chat.send.
func (s *Service) SendMessageAsBot(user *models.User, text string) error {
	if user == nil {
		return errors.New("SendMessageAsBot requires a user")
	}
	if !user.IsBot {
		return errors.New("SendMessageAsBot: user must be a bot (IsBot=true) — impersonating a non-bot is not allowed")
	}

	event := events.UserMessageEvent{}
	event.Body = text
	event.SetDefaults() // generates ID + timestamp, renders and sanitizes the body
	// SetDefaults doesn't set Type (the websocket-inbound path picks it up
	// from the client JSON). We're synthesizing the event server-side, so set
	// it explicitly — without this the message is stored with an empty
	// eventType, and the web frontend can't categorize it and crashes when
	// rendering chat history.
	event.Type = events.MessageSent
	event.User = user

	if event.Empty() {
		return nil
	}

	if err := s.Broadcast(event.GetBroadcastPayload()); err != nil {
		return err
	}

	s.webhooks.SendChatEvent(&event)
	s.chatMessagesSentCounter.Inc()
	s.chatMessageRepository.SaveUserMessage(event)

	return nil
}

// SendFediverseAction sends a message indicating some Fediverse engagement took place.
func (s *Service) SendFediverseAction(eventType string, userAccountName string, image *string, body string, link string) error {
	message := events.FediverseEngagementEvent{
		Event: events.Event{
			Type: eventType,
		},
		MessageEvent: events.MessageEvent{
			Body: body,
		},
		UserAccountName: userAccountName,
		Image:           image,
		Link:            link,
		ServerName:      s.configRepository.GetServerName(),
	}

	message.SetDefaults()

	if err := s.BroadcastEvent(&message); err != nil {
		log.Errorln("error sending system message", err)
		return err
	}

	s.chatMessageRepository.SaveFederatedAction(message)

	return nil
}

// SendSystemAction sends a system action string as an action event to all clients.
func (s *Service) SendSystemAction(text string, ephemeral bool) error {
	message := events.ActionEvent{
		MessageEvent: events.MessageEvent{
			Body: text,
		},
	}

	message.SetDefaults()
	message.RenderBody()

	if err := s.BroadcastEvent(&message); err != nil {
		log.Errorln("error sending system chat action")
	}

	if !ephemeral {
		s.chatMessageRepository.SaveEvent(message.ID, nil, message.Body, message.GetMessageType(), nil, message.Timestamp, nil, nil, nil, nil)
	}

	return nil
}

// SendAllWelcomeMessage sends the chat welcome message to all connected clients.
func (s *Service) SendAllWelcomeMessage() {
	s.sendAllWelcomeMessage()
}

// SendSystemMessageToClient sends a single message to a single connected chat client.
func (s *Service) SendSystemMessageToClient(clientID uint, text string) {
	if client, foundClient := s.FindClientByID(clientID); foundClient {
		s.sendSystemMessageToClient(client, text)
	}
}

// BroadcastEvent sends all clients of the server's own chat the outbound object provided.
func (s *Service) BroadcastEvent(event events.OutboundEvent) error {
	return s.Broadcast(event.GetBroadcastPayload())
}

// HandleWebsocketConnection handles a single inbound websocket connection. The
// query names the channel whose chat it is for, and without one it is for the
// server's own chat.
func (s *Service) HandleWebsocketConnection(w http.ResponseWriter, r *http.Request) {
	if channelID := r.URL.Query().Get("channel"); channelID != models.MainChannelID {
		s.handleChannelConnection(w, r, channelID)
		return
	}
	s.HandleClientConnection(w, r)
}
