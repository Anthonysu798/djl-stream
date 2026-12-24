// Package metrics owns the DJL Stream metrics service: hardware, playback,
// chat and viewer metrics collection plus Prometheus exposition.
// Construct via New(Deps) and call Start to launch collection goroutines.
package metrics

import (
	"sync"
	"time"

	"github.com/nakabonne/tstorage"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/recordings"
	"github.com/Anthonysu798/djl-stream/services/stream"
)

// How often we poll for updates.
const (
	hardwareMetricsPollingInterval = 2 * time.Minute
	playbackMetricsPollingInterval = 2 * time.Minute
)

const (
	// How often we poll for updates.
	viewerMetricsPollingInterval = 2 * time.Minute
	activeChatClientCountKey     = "chat_client_count"
	activeViewerCountKey         = "viewer_count"
)

// CollectedMetrics stores different collected + timestamped values.
type CollectedMetrics struct {
	streamHealthOverview *models.StreamHealthOverview

	medianSegmentDownloadSeconds  []TimestampedValue `json:"-"`
	maximumSegmentDownloadSeconds []TimestampedValue `json:"-"`
	DiskUtilizations              []TimestampedValue `json:"disk"`

	errorCount      []TimestampedValue `json:"-"`
	lowestBitrate   []TimestampedValue `json:"-"`
	medianBitrate   []TimestampedValue `json:"-"`
	RAMUtilizations []TimestampedValue `json:"memory"`

	CPUUtilizations []TimestampedValue `json:"cpu"`
	highestBitrate  []TimestampedValue `json:"-"`

	minimumSegmentDownloadSeconds []TimestampedValue `json:"-"`

	minimumLatency []TimestampedValue `json:"-"`
	maximumLatency []TimestampedValue `json:"-"`
	medianLatency  []TimestampedValue `json:"-"`

	qualityVariantChanges []TimestampedValue `json:"-"`

	m sync.Mutex `json:"-"`
}

// Deps lists the explicit dependencies of the metrics Service.
type Deps struct {
	Stream                *stream.Service
	Recordings            *recordings.Service
	Chat                  *chat.Service
	ConfigRepository      configrepository.ConfigRepository
	ChatMessageRepository chatmessagerepository.ChatMessageRepository
	UserRepository        userrepository.UserRepository
}

// Service owns the per-instance metrics collection state: the collected
// time-series window, Prometheus gauges, the on-disk tstorage handle, and
// the windowed per-client maps. Construct via New(Deps); call Start to
// launch the collection goroutines.
type Service struct {
	stream                *stream.Service
	recordings            *recordings.Service
	chat                  *chat.Service
	configRepository      configrepository.ConfigRepository
	chatMessageRepository chatmessagerepository.ChatMessageRepository
	userRepository        userrepository.UserRepository

	// Metrics is the collected window of hardware/playback timestamped
	// values used by the admin health endpoints.
	metrics *CollectedMetrics

	// Prometheus collectors. Built by setupPrometheusCollectors() during
	// Start; do not access before Start.
	labels                  map[string]string
	activeViewerCount       prometheus.Gauge
	activeChatClientCount   prometheus.Gauge
	cpuUsage                prometheus.Gauge
	chatUserCount           prometheus.Gauge
	currentChatMessageCount prometheus.Gauge
	playbackErrorCount      prometheus.Gauge

	// On-disk time-series store used by GetViewersOverTime and
	// GetChatClientCountOverTime. Opened by startViewerCollectionMetrics.
	storage tstorage.Storage

	// Windowed per-client playback values consumed by the periodic
	// playback aggregation pass.
	windowedErrorCounts           map[string]float64
	windowedQualityVariantChanges map[string]float64
	windowedBandwidths            map[string]float64
	windowedLatencies             map[string]float64
	windowedDownloadDurations     map[string]float64

	// Clients that recently self-reported playback metrics; server-derived
	// observation is suppressed for them.
	selfReportingClients map[string]time.Time

	// Live per-client playback state powering the admin's per-client
	// view. Unlike the windowed maps above this is not cleared by the
	// aggregation pass; entries expire once a client stops reporting.
	clientPlayback map[string]*ClientPlaybackState

	// Which playback client a viewer's player identifies as, so requests
	// that player leaves without CMCD data are still measured against
	// the same client.
	viewerPlaybackClients map[string]string

	// wasInterrupted tells whether players have run out of video through no
	// fault of theirs or of this server.
	wasInterrupted func() bool

	// lastAlerts is when the log last had a warning about a resource.
	lastAlerts map[string]time.Time
}

// New constructs an idle metrics Service. Call Start to launch the
// collection goroutines and register the Prometheus collectors.
func New(deps Deps) *Service {
	return &Service{
		metrics:                       new(CollectedMetrics),
		lastAlerts:                    map[string]time.Time{},
		wasInterrupted:                deps.Stream.WasInterrupted,
		stream:                        deps.Stream,
		recordings:                    deps.Recordings,
		chat:                          deps.Chat,
		configRepository:              deps.ConfigRepository,
		chatMessageRepository:         deps.ChatMessageRepository,
		userRepository:                deps.UserRepository,
		windowedErrorCounts:           map[string]float64{},
		windowedQualityVariantChanges: map[string]float64{},
		windowedBandwidths:            map[string]float64{},
		windowedLatencies:             map[string]float64{},
		windowedDownloadDurations:     map[string]float64{},
		selfReportingClients:          map[string]time.Time{},
		clientPlayback:                map[string]*ClientPlaybackState{},
		viewerPlaybackClients:         map[string]string{},
	}
}

// Start will begin the metrics collection and alerting.
func (s *Service) Start() {
	host := s.configRepository.GetServerURL()
	if host == "" {
		host = "unknown"
	}
	s.labels = map[string]string{
		"version": config.VersionNumber,
		"host":    host,
	}

	s.setupPrometheusCollectors()

	go s.startViewerCollectionMetrics()

	go func() {
		for range time.Tick(hardwareMetricsPollingInterval) {
			s.handlePolling()
		}
	}()

	go func() {
		for range time.Tick(playbackMetricsPollingInterval) {
			s.handlePlaybackPolling()
		}
	}()
}

func (s *Service) handlePolling() {
	s.metrics.m.Lock()
	defer s.metrics.m.Unlock()

	// Collect hardware stats
	s.collectCPUUtilization()
	s.collectRAMUtilization()
	s.collectDiskUtilization()

	// Alerting
	s.handleAlerting()
}

// GetMetrics will return the collected metrics.
func (s *Service) GetMetrics() *CollectedMetrics {
	return s.metrics
}
