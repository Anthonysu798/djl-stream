package stream

import (
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/storage"
)

// setupStorage picks an HLS storage backend based on the S3 config and
// wires it into the HLS handler. Called from Start() and whenever a broadcast
// goes live. On an error the storage in use stays as it is.
func (s *Service) setupStorage() error {
	s3Config := s.configRepository.GetS3Config()

	if s3Config.Enabled {
		return s.useStorage(storage.NewS3Storage(s.configRepository, s.location))
	}
	return s.useStorage(storage.NewLocalStorage(s.configRepository, s.location))
}

func (s *Service) useStorage(provider models.StorageProvider) error {
	if err := provider.Setup(); err != nil {
		return err
	}

	s.storage = provider
	s.handler.SetStorage(provider)

	return nil
}
