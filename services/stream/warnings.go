package stream

import (
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/storage"
	"github.com/Anthonysu798/djl-stream/utils"
)

// GetWarnings returns what currently keeps a broadcast from going live.
func (s *Service) GetWarnings() []models.ServerWarning {
	var warnings []models.ServerWarning

	if !utils.HasUsableFfmpeg(s.configRepository.GetFfMpegPath()) {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningFfmpegMissing})
	}
	if err := storage.CheckSettings(s.configRepository); err != nil {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningStorageSettings})
	}
	if s.rtmp.IsIgnoring() {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningStreamHeld})
	}
	return append(warnings, refusalWarning(models.WarningRefusedVideo, s.rtmp.RefusedVideo())...)
}

// GetStreamKeyWarning returns a warning when somebody used a wrong stream key.
// That can be the streamer or a stranger, so it is kept apart from warnings
// about this server. An attempt from the given address goes first.
func (s *Service) GetStreamKeyWarning(address string) []models.ServerWarning {
	return refusalWarning(models.WarningRefusedStreamKey, s.rtmp.RefusedStreamKey(address))
}

func refusalWarning(code models.ServerWarningCode, refusal *rtmp.Refusal) []models.ServerWarning {
	if refusal == nil {
		return nil
	}
	return []models.ServerWarning{{Code: code, Address: refusal.Address, Time: &refusal.Time}}
}

// AllowAgain lets a stream that End took offline come back. Broadcasting
// software that is still sending is disconnected, so that it connects again.
func (s *Service) AllowAgain() {
	s.rtmp.Release()
}
