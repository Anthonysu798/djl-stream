package stream

import (
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/storage"
	"github.com/Anthonysu798/djl-stream/utils"
)

// refusalMemory is how long a refused broadcast is worth mentioning when nobody
// tries again.
const refusalMemory = 10 * time.Minute

var refusalCodes = map[rtmp.RefusalReason]models.ServerWarningCode{
	rtmp.RefusedStreamKey: models.WarningRefusedStreamKey,
	rtmp.RefusedVideo:     models.WarningRefusedVideo,
}

// GetWarnings returns what currently keeps a broadcast from going live.
func (s *Service) GetWarnings() []models.ServerWarning {
	var warnings []models.ServerWarning

	if !utils.HasUsableFfmpeg(s.configRepository.GetFfMpegPath()) {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningFfmpegMissing})
	}
	if err := storage.CheckSettings(s.configRepository); err != nil {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningStorageSettings})
	}
	if refusal := s.rtmp.LastRefusal(); refusal != nil && time.Since(refusal.Time) < refusalMemory {
		warnings = append(warnings, models.ServerWarning{
			Code:    refusalCodes[refusal.Reason],
			Address: refusal.Address,
			Time:    &refusal.Time,
		})
	}
	if s.rtmp.IsIgnoring() {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningStreamHeld})
	}
	return warnings
}

// AllowAgain lets a stream that End took offline come back. Broadcasting
// software that is still sending is disconnected, so that it connects again.
func (s *Service) AllowAgain() {
	s.rtmp.Release()
}
